package nex

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Take a snapshot before a visitor can overwrite the shared loopback mapping.
// A later probe authenticated by the NEX connection takes precedence.
func (c *Connection) beginLocalRoom() { c.snapshotRoomPort(true) }
func (c *Connection) snapshotRoomPort(reset bool) {
	if localACNHAddress() == "" {
		return
	}
	c.stationMu.Lock()
	defer c.stationMu.Unlock()
	if !reset && (!c.localRoomActive || c.localRoomPort != 0 || c.localRoomProbe != nil) {
		return
	}
	c.localRoomPort = 0
	c.localRoomProbe = nil
	c.localRoomActive = true
	file := natFilePath()
	st, err := os.Stat(file)
	if err != nil || time.Since(st.ModTime()) > 15*time.Second || st.Size() > 65536 {
		return
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) != 2 || f[0] != "127.0.0.1" {
			continue
		}
		if port, err := strconv.Atoi(f[1]); err == nil && port >= 1024 && port <= 65535 {
			c.localRoomPort = port
			fmt.Printf("[ACNH local] room owner=%d initial UDP=%d\n", c.PID, port)
		}
	}
}

func (c *Connection) rememberHostProbe(u *StationURL, addr string) {
	if u.Get("probeinit") != "0" || u.Get("address") != addr || u.Get("PID") != fmt.Sprint(c.PID) || u.Get("RVCID") != fmt.Sprint(c.ID) || u.GetInt("CID") == 0 {
		return
	}
	port := u.GetInt("port")
	if port < 1024 || port > 65535 {
		return
	}
	c.stationMu.Lock()
	defer c.stationMu.Unlock()
	if !c.localRoomActive {
		return
	}
	c.localRoomProbe = u.Copy()
	fmt.Printf("[ACNH local] owner=%d confirmed UDP=%d CID=%s\n", c.PID, port, u.Get("CID"))
}

func (c *Connection) localRoomURLs() []*StationURL {
	addr := localACNHAddress()
	if addr == "" {
		return nil
	}
	c.stationMu.RLock()
	defer c.stationMu.RUnlock()
	if !c.localRoomActive {
		return nil
	}
	var lan, pub *StationURL
	for _, u := range c.stationURLs {
		if u.Get("address") != "127.0.0.1" || u.Get("PID") != fmt.Sprint(c.PID) || u.Get("RVCID") != fmt.Sprint(c.ID) {
			continue
		}
		if uint8(u.GetInt("type"))&StationURLFlagPublic != 0 {
			pub = u.Copy()
		} else {
			lan = u.Copy()
		}
	}
	if lan == nil || pub == nil {
		return nil
	}
	port := c.localRoomPort
	if p := c.localRoomProbe; p != nil {
		port = p.GetInt("port")
		for _, key := range []string{"CID", "natf", "natm"} {
			if v := p.Get(key); v != "" {
				// Both candidates point to the same local UDP socket.
				pub.Set(key, v)
				lan.Set(key, v)
			}
		}
	}
	if port == 0 {
		return nil
	}
	for _, u := range []*StationURL{pub, lan} {
		u.Set("address", addr)
		u.SetInt("port", port)
	}
	pub.Set("Pa", addr)
	pub.SetInt("type", 11)
	lan.Remove("type")
	lan.Remove("Pa")
	fmt.Printf("[ACNH local] GetSessionURLs owner=%d UDP=%d confirmed=%t\n", c.PID, port, c.localRoomProbe != nil)
	return []*StationURL{pub, lan}
}

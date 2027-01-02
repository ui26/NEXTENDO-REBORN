package nex

import (
	"os"
	"testing"
)

func TestLocalACNHHostUDP(t *testing.T) {
	t.Setenv("NEXTENDO_LOCAL_RECOMP", "1")
	t.Setenv("ACNH_LOCAL_PEER_IP", "")
	t.Setenv("NEXTENDO_HOST", "127.0.0.1")
	host := ParseStationURL("prudp:/address=192.168.50.10;port=54722;CID=901880638;PID=10003;RVCID=2;natf=17;natm=1")
	reg := ParseStationURL("prudp:/address=127.0.0.1;port=3938;PID=10003;RVCID=2;type=11;Pa=127.0.0.1")
	for _, in := range [][]*StationURL{{host, reg}, {reg, host}} {
		out, status := natBridgeStations(in, true)
		if status != bridgeOK || out[0].Get("Pa") != "127.0.0.1" || out[0].Get("address") != "127.0.0.1" || out[0].GetInt("port") != 54722 || out[1].GetInt("port") != 54722 || out[1].GetInt("CID") != 901880638 || reg.GetInt("port") != 3938 {
			t.Fatal(status, out)
		}
	}
	reg.SetInt("PID", 99)
	if _, s := natBridgeStations([]*StationURL{host, reg}, true); s == bridgeOK {
		t.Fatal("mixed players")
	}
}

func TestLocalACNHProbes(t *testing.T) {
	for _, prefix := range []string{"", "address=127.0.0.1;"} {
		u := ParseStationURL("prudp:/" + prefix + "port=61550;CID=2294219380;PID=10001;RVCID=2;type=11")
		normalizeLocalProbe(u, "192.168.50.10")
		if u.Get("address") != "192.168.50.10" || u.GetInt("port") != 61550 || u.Get("CID") != "2294219380" {
			t.Fatal(u)
		}
	}
}

func TestLocalACNHStationRoles(t *testing.T) {
	addr := os.Getenv("ACNH_TEST_IPV4")
	if addr == "" {
		t.Skip("requires a local test interface")
	}
	t.Setenv("ACNH_LOCAL_PEER_IP", addr)
	t.Setenv("NEXTENDO_LOCAL_RECOMP", "1")
	t.Setenv("NEXTENDO_HOST", "127.0.0.1")
	host := ParseStationURL("prudp:/address=" + addr + ";port=55194;CID=2659883179;PID=10003;RVCID=1;natf=17;natm=1")
	reg := ParseStationURL("prudp:/address=127.0.0.1;port=8654;PID=10003;RVCID=1;type=11;Pa=127.0.0.1;natf=0;natm=0")
	urls, status := natBridgeStations([]*StationURL{host, reg}, true)
	if status != bridgeOK || len(urls) != 2 {
		t.Fatal(status)
	}
	pub, lan := ParseStationURL(urls[0].String()), ParseStationURL(urls[1].String())
	if pub.Get("CID") != "" || pub.Get("Pa") != addr || pub.GetInt("type") != 11 || pub.Get("natf") != "0" || pub.GetInt("port") != 55194 {
		t.Fatal(pub)
	}
	if lan.Get("CID") != "2659883179" || lan.Get("Pa") != "" || lan.Get("type") != "" || lan.GetInt("port") != 55194 || lan.Get("natf") != "17" {
		t.Fatal(lan)
	}
}
func TestLocalACNHRecompRoom(t *testing.T) {
	addr := os.Getenv("ACNH_TEST_IPV4")
	if addr == "" {
		t.Skip("requires local address")
	}
	t.Setenv("ACNH_LOCAL_PEER_IP", addr)
	t.Setenv("NEXTENDO_LOCAL_RECOMP", "1")
	t.Setenv("NEXTENDO_HOST", "127.0.0.1")
	f := t.TempDir() + "/nat"
	t.Setenv("NNCS_NAT_FILE", f)
	write := func(v string) {
		if err := os.WriteFile(f, []byte("127.0.0.1 "+v+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	c := &Connection{ID: 2, PID: 10001}
	c.SetStations([]*StationURL{ParseStationURL("prudp:/address=127.0.0.1;port=5;PID=10001;RVCID=2"), ParseStationURL("prudp:/address=127.0.0.1;port=9720;PID=10001;RVCID=2;type=11")})
	write("58445")
	c.beginLocalRoom()
	write("62065")
	check := func(port int, cid string) {
		t.Helper()
		u := c.localRoomURLs()
		if len(u) != 2 || u[0].Get("Pa") != addr || u[0].GetInt("port") != port || u[1].GetInt("port") != port || u[0].Get("CID") != cid || u[1].Get("CID") != cid || u[0].Get("natf") != u[1].Get("natf") || u[0].Get("natm") != u[1].Get("natm") {
			t.Fatal(u)
		}
	}
	check(58445, "")
	p := ParseStationURL("prudp:/port=58446;PID=10003;RVCID=2;CID=2555693460;probeinit=0")
	normalizeLocalProbe(p, addr)
	c.rememberHostProbe(p, addr)
	check(58445, "")
	p.Set("PID", "10001")
	c.rememberHostProbe(p, addr)
	check(58446, "2555693460")
	if c.Stations()[1].GetInt("port") != 9720 {
		t.Fatal("mutated registration")
	}
	write("0")
	c.beginLocalRoom()
	if c.localRoomURLs() != nil {
		t.Fatal("stale room")
	}
	write("54010")
	c.snapshotRoomPort(false)
	check(54010, "")
	write("62065")
	c.snapshotRoomPort(false)
	check(54010, "")
}

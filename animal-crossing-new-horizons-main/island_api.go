package main

import (
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	nex "github.com/NextendoNetwork/nextendo-nex"
	"github.com/vmihailenco/msgpack/v5"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Local ACNH HTTP API. Wire reference: RustendoNetwork/Backend crates/datastore/src/acnh.
var resourceName = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)

type islandCred struct {
	ID       uint64 `msgpack:"id"`
	Password string `msgpack:"password"`
}
type islandState struct {
	Lands         map[uint32]islandCred
	Users         map[uint64]islandCred
	Homes         map[uint64]uint64
	Notifications map[uint64]string
	Last          uint64
}
type islandSession struct {
	PID, UID uint64
	Until    int64
}
type islandAPI struct {
	sync.Mutex
	sessions map[string]islandSession
	identify func(string) (uint64, bool)
}

func islandPID(t string) (uint64, bool) {
	if nx, ok := nex.NexTokenFromLoginExtraData([]byte(t)); ok {
		return nextendoPIDFromToken(nx)
	}
	return nextendoPIDFromToken(t)
}
func islandRandom() string {
	var b [24]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}
func (a *islandAPI) serve(w http.ResponseWriter, r *http.Request) {
	status := 400
	defer func() { log.Printf("[ACNH HTTP] %s %.100q status=%d", r.Method, r.URL.EscapedPath(), status) }()
	fail := func(n int) { status = n; w.WriteHeader(n) }
	t, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || t == "" {
		fail(401)
		return
	}
	a.Lock()
	defer a.Unlock()
	now := time.Now().UnixMilli()
	const cache = "islands-sessions.json"
	if len(a.sessions) == 0 {
		if raw, err := os.ReadFile(cache); err == nil {
			var restored map[string]islandSession
			if json.Unmarshal(raw, &restored) != nil || restored == nil {
				fail(500)
				return
			}
			a.sessions = restored
		} else if !os.IsNotExist(err) {
			fail(500)
			return
		}
	}
	key := func(value string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(value))) }
	for k, v := range a.sessions {
		if v.Until <= now {
			delete(a.sessions, k)
		}
	}
	session := a.sessions[key(t)]
	pid := session.PID
	if pid == 0 {
		pid, ok = a.identify(t)
		if !ok || pid == 0 {
			fail(401)
			return
		}
	}
	file := fmt.Sprintf("islands-%d.json", pid)
	d := islandState{Lands: map[uint32]islandCred{}, Users: map[uint64]islandCred{}, Homes: map[uint64]uint64{}}
	b, e := os.ReadFile(file)
	if e == nil {
		if json.Unmarshal(b, &d) != nil || d.Users == nil || d.Lands == nil || d.Homes == nil {
			fail(500)
			return
		}
	} else if !os.IsNotExist(e) {
		fail(500)
		return
	}
	type M = map[string]any
	var body struct {
		Data     []byte  `msgpack:"data"`
		Token    *string `msgpack:"token"`
		ID       uint64  `msgpack:"id"`
		Password string  `msgpack:"password"`
		Name     string  `msgpack:"name"`
		App      uint32  `msgpack:"in_app_id"`
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/")
	if path == r.URL.Path {
		fail(404)
		return
	}
	var blob []byte
	if r.Method == "POST" || r.Method == "PUT" {
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
		if err != nil {
			fail(413)
			return
		}
		if r.Method == "PUT" && (strings.HasSuffix(path, "/profile") || strings.HasSuffix(path, "/icon")) {
			blob = data
		} else if len(data) > 0 && msgpack.Unmarshal(data, &body) != nil {
			fail(400)
			return
		}
	}
	fresh := func() islandCred {
		var buf [8]byte
		rand.Read(buf[:])
		return islandCred{(binary.BigEndian.Uint64(buf[:]) >> 1) | 1, islandRandom()}
	}
	var out any = M{}
	dirty := false
	switch r.Method + " " + path {
	case "POST lands":
		if body.Name == "" {
			fail(400)
			return
		}
		c, found := d.Lands[body.App]
		if !found {
			if len(d.Lands) >= 16 {
				fail(409)
				return
			}
			c = fresh()
			d.Lands[body.App] = c
		}
		d.Last = c.ID
		dirty = true
		out = c
	case "POST users":
		if body.Name == "" {
			fail(400)
			return
		}
		if len(d.Users) >= 64 {
			fail(409)
			return
		}
		c := fresh()
		d.Users[c.ID] = c
		d.Homes[c.ID] = d.Last
		dirty = true
		out = c
	case "POST auth_token":
		c, found := d.Users[body.ID]
		if !found || subtle.ConstantTimeCompare([]byte(c.Password), []byte(body.Password)) != 1 {
			fail(401)
			return
		}
		token := islandRandom()
		exp := now + (24 * time.Hour).Milliseconds()
		a.sessions[key(token)] = islandSession{pid, c.ID, exp}
		raw, err := json.Marshal(a.sessions)
		if err != nil || os.WriteFile(cache+".tmp", raw, 0600) != nil || os.Rename(cache+".tmp", cache) != nil {
			delete(a.sessions, key(token))
			fail(500)
			return
		}
		out = M{"token": token, "expire_at": exp}
	default:
		uid := session.UID
		if uid == 0 {
			fail(401)
			return
		}
		user := "users/" + strconv.FormatUint(uid, 10) + "/"
		route := r.Method + " " + path
		resource := strings.TrimPrefix(path, "web_service_resources/")
		if r.Method == "PUT" && resource != path {
			if !resourceName.MatchString(resource) || body.Data == nil {
				fail(400)
				return
			}
			if len(body.Data) > 1<<20 {
				fail(413)
				return
			}
			route = "save-resource"
		}
		switch route {
		case "PUT " + user + "web_service_status":
			// No external web service is connected in local mode.
		case "PUT " + user + "land":
			valid := false
			for _, l := range d.Lands {
				if l.ID == body.ID && subtle.ConstantTimeCompare([]byte(l.Password), []byte(body.Password)) == 1 {
					valid = true
				}
			}
			if !valid {
				fail(401)
				return
			}
			d.Homes[uid] = body.ID
			dirty = true
		case "GET " + user + "profile_status":
			out = M{"land_profile": "ok", "user_profile": "ok"}
		case "POST notification_tokens":
			if body.Token == nil || len(*body.Token) > 8192 {
				fail(400)
				return
			}
			if d.Notifications == nil {
				d.Notifications = map[uint64]string{}
			}
			d.Notifications[uid] = *body.Token
			dirty = true
		case "save-resource", "PUT " + user + "profile", "PUT " + user + "icon", "PUT lands/" + strconv.FormatUint(d.Homes[uid], 10) + "/profile":
			if route != "save-resource" && (len(blob) == 0 || d.Homes[uid] == 0) {
				fail(400)
				return
			}
			suffix := "profile"
			if strings.HasPrefix(path, "lands/") {
				suffix = "land"
			} else if strings.HasSuffix(path, "/icon") {
				suffix = "icon"
			}
			if route == "save-resource" {
				suffix = "resource-" + resource
				blob = body.Data
			}
			target := fmt.Sprintf("islands-%d-%d-%s.bin", pid, uid, suffix)
			if os.WriteFile(target+".tmp", blob, 0600) != nil || os.Rename(target+".tmp", target) != nil {
				fail(500)
				return
			}
			out = M{"id": fresh().ID, "digest": fmt.Sprintf("%x", sha1.Sum(blob)), "created_at": time.Now().Unix()}
		case "GET friend_requests":
			out = M{"count": 0, "friend_requests": []any{}}
		case "GET message_cards":
			out = M{"total": 0, "count": 0, "headers": []any{}}
		case "GET friends":
			out = M{"count": 0, "friends": []any{}}
		case "POST lands/updated_addresses":
			out = M{"accessed_at": time.Now().Unix(), "addresses": []any{}}
		default:
			fail(404)
			return
		}
	}
	if dirty {
		data, err := json.Marshal(d)
		if err != nil || os.WriteFile(file+".tmp", data, 0600) != nil || os.Rename(file+".tmp", file) != nil {
			fail(500)
			return
		}
	}
	result, err := msgpack.Marshal(out)
	if err != nil {
		fail(500)
		return
	}
	status = 200
	w.Header().Set("Content-Type", "application/x-msgpack")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(200)
	w.Write(result)
}

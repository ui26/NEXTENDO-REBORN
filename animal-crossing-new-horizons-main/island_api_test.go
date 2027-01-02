package main

import (
	"bytes"
	"github.com/vmihailenco/msgpack/v5"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestLocalIsland(t *testing.T) {
	old, _ := os.Getwd()
	defer os.Chdir(old)
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	api := islandAPI{sessions: map[string]islandSession{}, identify: func(s string) (uint64, bool) { return 1, s == "local" }}
	post := func(path string, data, out any, status int) {
		b, _ := msgpack.Marshal(data)
		r := httptest.NewRequest("POST", "/api/v1/"+path, bytes.NewReader(b))
		r.Header.Set("Authorization", "Bearer local")
		w := httptest.NewRecorder()
		api.serve(w, r)
		if w.Code != status {
			t.Fatal(w.Code)
		}
		if status == 200 && msgpack.Unmarshal(w.Body.Bytes(), out) != nil {
			t.Fatal(path)
		}
	}
	var l, l2, u islandCred
	p := map[string]any{"name": "test", "in_app_id": uint32(42)}
	post("lands", p, &l, 200)
	post("lands", p, &l2, 200)
	if l != l2 || l.ID == 0 {
		t.Fatal("not stable")
	}
	post("users", p, &u, 200)
	var resp map[string]any
	start := time.Now()
	post("auth_token", u, &resp, 200)
	exp := resp["expire_at"].(int64)
	if exp < start.Add(24*time.Hour).UnixMilli() || exp > time.Now().Add(24*time.Hour).UnixMilli() {
		t.Fatal("unexpected session lifetime")
	}
	if resp["token"] == nil {
		t.Fatal("no session")
	}
	api.sessions = map[string]islandSession{}
	r := httptest.NewRequest("POST", "/api/v1/notification_tokens", bytes.NewReader([]byte{0x81, 0xa5, 't', 'o', 'k', 'e', 'n', 0xa0}))
	r.Header.Set("Authorization", "Bearer "+resp["token"].(string))
	w := httptest.NewRecorder()
	api.serve(w, r)
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), []byte{0x80}) {
		t.Fatal(w.Code)
	}
	put := func(name string, data []byte, token string, status int) {
		raw, _ := msgpack.Marshal(map[string]any{"data": data})
		req := httptest.NewRequest("PUT", "/api/v1/web_service_resources/"+name, bytes.NewReader(raw))
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		api.serve(rec, req)
		if rec.Code != status {
			t.Fatalf("%s: %d", name, rec.Code)
		}
		if status == 200 {
			var result map[string]any
			if msgpack.Unmarshal(rec.Body.Bytes(), &result) != nil || result["digest"] != "a9993e364706816aba3e25717850c26c9cd0d89d" || result["id"] == nil || result["created_at"] == nil {
				t.Fatal("missing metadata")
			}
		}
	}
	token := resp["token"].(string)
	put("emoticon", []byte("abc"), token, 200)
	put("..%2Fx", []byte("abc"), token, 400)
	put("catalog", make([]byte, 1048577), token, 413)
	put("emoticon", []byte("abc"), "unknown", 401)
	api.identify = func(s string) (uint64, bool) { return 2, true }
	put("emoticon", []byte("abc"), "other-account", 401)
	u.Password = "bad"
	post("auth_token", u, nil, 401)
	for k, v := range api.sessions {
		v.Until = time.Now().UnixMilli() - 1
		api.sessions[k] = v
	}
	put("emoticon", []byte("abc"), token, 401)
}

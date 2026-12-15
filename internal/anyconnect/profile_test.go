package anyconnect

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func FuzzAnyConnect(f *testing.F) {
	f.Add([]byte(`{"server":"https://192.0.2.2:443","username":"lab","authgroup":"team","password":"test"}`))
	f.Add([]byte(`{"server":"https://[2001:db8::1]:8443","username":"lab","password":"test"}`))
	f.Add([]byte(`{"username":"lab","username":null}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		p, err := Parse(b)
		if err != nil {
			if p != (Profile{}) || err != invalid {
				t.Fatal("failure included profile data or an unfiltered error")
			}
			return
		}
		if len(b) > 8192 || p.Validate() != nil {
			t.Fatal("invalid gateway profile accepted")
		}
		raw, err := json.Marshal(p)
		next, parseErr := Parse(raw)
		if err != nil || parseErr != nil || next != p {
			t.Fatal("profile changed on round trip")
		}
		for _, field := range []string{`{"password":"duplicate",`, `{"script":"invalid",`} {
			if _, err = Parse(bytes.Replace(raw, []byte("{"), []byte(field), 1)); err == nil {
				t.Fatal("ambiguous or unsupported field accepted")
			}
		}
	})
}

func TestLocal(t *testing.T) {
	raw := `{"server":"https://192.0.2.2:443","username":"lab","authgroup":"team","password":"testing"}`
	if _, e := Parse([]byte(raw)); e != nil {
		t.Fatal(e)
	}
	for _, change := range [][2]string{{"https", "http"}, {":443", ":443/"}, {"192.0.2.2", "127.0.0.1"}, {"team", `bad\nscript=x`}, {"testing", `bad\u0000`}, {"username", "Username"}, {"password", "token"}, {"}", `,"username":"other"}`}, {"}", "}{}"}, {`"lab"`, "null"}} {
		if _, e := Parse([]byte(strings.Replace(raw, change[0], change[1], 1))); e == nil {
			t.Fatal("unsafe parameters accepted")
		}
	}
}

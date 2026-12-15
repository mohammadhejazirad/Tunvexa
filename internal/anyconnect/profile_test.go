package anyconnect

import (
	"strings"
	"testing"
)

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

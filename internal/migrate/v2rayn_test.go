package migrate

import (
	"strings"
	"testing"
)

func TestGUIConfig(t *testing.T) {
	const secret = "11111111-1111-4111-8111-111111111111"
	raw := []byte(`{"profileItems":[
		{"ConfigType":5,"Remarks":"Edge","Address":"example.com","Port":443,"Password":"` + secret + `","Network":"tcp","StreamSecurity":"tls"},
		{"ConfigType":2,"Remarks":"custom","Address":"/tmp/core.json","Port":1},
		{"ConfigType":5,"Remarks":"bad","Address":"example.com","Port":443,"Password":"` + secret + `","AllowInsecure":"true"}
	],"subItem":[{"remarks":"demo","url":"https://updates.example/list"}]}`)
	report, err := ParseGUI(raw)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(report.Body)
	if report.Profiles != 1 || report.Subscriptions != 1 || report.Skipped < 2 {
		t.Fatalf("%+v", report)
	}
	text := strings.Join(report.Notes, "\n")
	if strings.Contains(text, secret) || strings.Contains(text, "updates.example") {
		t.Fatal("report leaked data")
	}
	if !strings.Contains(string(report.Body), "vless://") || !strings.Contains(string(report.Body), secret) {
		t.Fatal("profile body")
	}
}

func TestStrictMigration(t *testing.T) {
	const first = `{"profileItems":[{"ConfigType":10,"Address":"edge.example","Port":443,`
	const last = `}]}`
	for i, s := range []string{
		first + `"AllowInsecure":true` + last,
		first + `"AllowInsecure":1` + last,
		first + `"AllowInsecure":{}` + last,
		first + `"StreamSecurity":"unknown"` + last,
		first + `"StreamSecurity":true` + last,
		first + `"StreamSecurity":"tls","streamsecurity":"none"` + last,
		first + `"Port":443` + last,
		first + `"network":"ws"` + last,
		first + `"fingerprint":"custom"` + last,
		first + `"plugin":"unknown"` + last,
		strings.Replace(first, "443", "443.5", 1) + `"Remarks":"bad"` + last,
		first + `"StreamSecurity":"tls"` + last + `{}`,
		`{"subItem":[{"url":"https://example.org/s"}],"other":` + strings.Repeat("[", 18) + strings.Repeat("]", 18) + "}",
		`{"subItem":[{"url":"https://example.org/s"}],"vmess":[` + strings.Repeat("null,", 10000) + "null]}",
		`{"subItem":[{"url":"https://example.org/s"}],"vmess":[` + strings.Repeat("null,", 9999) + "null]}",
	} {
		r, e := ParseGUI([]byte(s))
		if e == nil || len(r.Body) != 0 {
			t.Fatal("unsafe export accepted", i)
		}
	}
	r, e := ParseGUI([]byte(first + `"AllowInsecure":false,"StreamSecurity":"tls","Sni":"example.org","Alpn":"h2"` + last))
	if e != nil || string(r.Body) != "https://edge.example:443?alpn=h2&sni=example.org" {
		t.Fatal("HTTPS settings lost", e)
	}
}
func FuzzMigration(f *testing.F) {
	f.Add([]byte(`{"profileitems":[{"ConfigType":4,"Address":"example.org","Port":1080}]}`))
	f.Add([]byte(`{"subItem":[{"url":"https://updates.example/sub"}]}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		r, e := ParseGUI(b)
		if e == nil && (r.Profiles+r.Subscriptions > 10000 || len(r.Body) > 5000000) {
			t.Fatal("unbounded output")
		}
	})
}

func TestMigrationFamilies(t *testing.T) {
	const id = "11111111-1111-4111-8111-111111111111"
	for _, entry := range []string{
		`"ConfigType":1,"Password":"` + id + `","Network":"grpc","Path":"lab","StreamSecurity":"tls","SNI":"one.example"`,
		`"ConfigType":1,"Password":"` + id + `","Network":"ws","Path":"/live","StreamSecurity":"tls","SNI":"one.example","RequestHost":"two.example","Security":"aes-128-gcm"`,
		`"ConfigType":3,"Password":"a:b","ProtocolExtra":{"ssMethod":"aes-128-gcm"}`,
		`"ConfigType":4,"Username":"name","Password":"p@ss"`,
		`"ConfigType":5,"Password":"` + id + `","StreamSecurity":"tls","Network":"grpc","Path":"test"`,
		`"ConfigType":6,"Password":"a:b@c","StreamSecurity":"tls"`,
		`"ConfigType":7,"Password":"a:b@c"`,
		`"ConfigType":8,"Username":"` + id + `","Password":"a:b"`,
		`"ConfigType":10,"StreamSecurity":"tls"`,
		`"ConfigType":11,"Password":"a:b@c"`,
	} {
		body := `{"vmess":[{"Address":"2001:db8::1","Port":443,"Remarks":"edge",` + entry + `}]}`
		r, e := ParseGUI([]byte(body))
		if e != nil || r.Profiles != 1 || r.Skipped != 0 {
			t.Fatal("family import failed", e)
		}
	}
}

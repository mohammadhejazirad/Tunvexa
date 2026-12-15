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

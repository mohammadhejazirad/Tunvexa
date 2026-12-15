package ipdetect

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRejectsDirectTarget(t *testing.T) {
	if _, err := ThroughProxy(t.Context(), "203.0.113.5", 10808); err == nil {
		t.Fatal("accepted a non-loopback proxy")
	}
}

func TestClosedProxyDoesNotInventAnAddress(t *testing.T) {
	report, err := ThroughProxy(t.Context(), "127.0.0.1", 1)
	if err != nil || report.IPv4 != "" || report.IPv6 != "" || !strings.Contains(report.Summary, "Verification unavailable") {
		t.Fatal(err, report)
	}
}

func TestParseProviders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v4":
			w.Write([]byte(`{"ip":"8.8.8.8"}`))
		case "/v6":
			w.Write([]byte(`{"ip":"2001:4860:4860::8888"}`))
		default:
			w.Write([]byte(`{"ip":"8.8.8.8","country":"United States","cc":"US"}`))
		}
	}))
	defer srv.Close()
	report := detect(t.Context(), srv.Client(), endpoints{srv.URL + "/v4", srv.URL + "/v6", srv.URL + "/geo"})
	if report.IPv4 != "8.8.8.8" || report.IPv6 != "2001:4860:4860::8888" || report.CountryCode != "US" || report.IPv4Status != "Available" {
		t.Fatal(report)
	}
	if ascii := Label("DE", "Germany", true); ascii != "DE Germany" {
		t.Fatal(ascii)
	}
	if mark := Label("DE", "Germany", false); !strings.Contains(mark, "Germany") {
		t.Fatal(mark)
	}
}

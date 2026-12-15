package app

import (
	"strings"
	"testing"
)

func TestReleaseFields(t *testing.T) {
	for _, s := range []string{
		"ID=ubuntu\nVERSION_ID=\"26.04\"\nID_LIKE='debian ubuntu'",
		"ID=ubuntu\nVERSION_ID=26.04\nID_LIKE=\"debian ubuntu\"\nNAME=ignored",
	} {
		got := releaseFields(strings.NewReader(s))
		if len(got) != 3 || got["ID"] != "ubuntu" || got["ID_LIKE"] != "debian ubuntu" || got["VERSION_ID"] != "26.04" {
			t.Fatal(got)
		}
	}
	if len(releaseFields(strings.NewReader("ID=$(unused)\nID_LIKE=\x1b[0m\nVERSION_ID=bad/field"))) != 0 {
		t.Fatal("unsafe fields")
	}
	report := (Runtime{}).Doctor()
	if report.OS != "linux" || report.TUN == "" || report.NetAdmin == "" || report.Check != nil || report.Tunnel == "" {
		t.Fatal(report)
	}
}

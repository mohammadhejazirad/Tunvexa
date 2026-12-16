package main

import (
	"strings"
	"testing"
)

func TestLocalIdentities(t *testing.T) {
	const users = "root:x:0:0::/:/bin/sh\ntunvexa-net:x:997:998::/var/lib/tunvexa-network:/usr/sbin/nologin\nlab:x:1000:1000::/home/lab:/bin/sh\n"
	const groups = "tunvexa-net:x:998:\ntunvexa-control:x:999:lab\nlab:x:1000:\n"
	for _, group := range []string{groups, strings.Replace(groups, ":999:lab", ":999:", 1)} {
		if err := verifyIdentities([]byte(users), []byte(group)); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []string{"", users + users, users + "alias:x:997:17::/:/bin/sh", users + "foreign:x:123:998::/:/bin/sh", users + "foreign:x:123:999::/:/bin/sh", strings.Replace(users, "997", "0", 1), strings.Replace(users, "/usr/sbin/nologin", "/bin/sh", 1), strings.Replace(users, "998", "0", 1)} {
		if verifyIdentities([]byte(bad), []byte(groups)) == nil {
			t.Error("unsafe user database accepted")
		}
	}
	for _, bad := range []string{"", groups + groups, groups + "alias:x:00998:", groups + "extra:x:102:lab,tunvexa-net", strings.Replace(groups, ":998:", ":998:lab", 1), strings.Replace(groups, "999", "998", 1), strings.Replace(groups, "999", "0", 1), strings.Replace(groups, account, "other", 1)} {
		if verifyIdentities([]byte(users), []byte(bad)) == nil {
			t.Error("unsafe group database accepted")
		}
	}
}

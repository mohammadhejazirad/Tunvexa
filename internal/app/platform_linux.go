package app

import (
	"bufio"
	"io"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

func releaseFields(r io.Reader) map[string]string {
	result := map[string]string{}
	scan := bufio.NewScanner(io.LimitReader(r, 65536))
	for scan.Scan() {
		key, value, ok := strings.Cut(scan.Text(), "=")
		if !ok || (key != "ID" && key != "ID_LIKE" && key != "VERSION_ID") {
			continue
		}
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[0] == value[len(value)-1] {
			value = value[1 : len(value)-1]
		}
		if len(value) > 128 || strings.IndexFunc(value, func(c rune) bool {
			return !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("._-", c) || c == ' ' && key == "ID_LIKE")
		}) >= 0 {
			continue
		}
		result[key] = value
	}
	return result
}

func inspectPlatform(report *Report) {
	for _, path := range []string{"/etc/os-release", "/usr/lib/os-release"} {
		f, e := os.Open(path)
		if e != nil {
			continue
		}
		fields := releaseFields(f)
		f.Close()
		report.Distribution, report.Version, report.Like = fields["ID"], fields["VERSION_ID"], strings.Fields(fields["ID_LIKE"])
		break
	}
	if b, e := os.ReadFile("/proc/1/comm"); e == nil {
		switch strings.TrimSpace(string(b)) {
		case "systemd":
			report.Init = "systemd"
		case "openrc-init":
			report.Init = "OpenRC"
		}
	}
	if _, e := os.Stat("/run/openrc/softlevel"); e == nil && report.Init == "Unknown" {
		report.Init = "OpenRC"
	}
	var st unix.Stat_t
	const path = "/dev/net/tun"
	report.TUN = "Unavailable. Ask the administrator to provide /dev/net/tun."
	if unix.Lstat(path, &st) == nil && st.Mode&unix.S_IFMT == unix.S_IFCHR && unix.Major(uint64(st.Rdev)) == 10 && unix.Minor(uint64(st.Rdev)) == 200 {
		report.TUN = "Device present. Access restricted for this account."
		if unix.Access(path, unix.R_OK|unix.W_OK) == nil {
			report.TUN = "Device present. Mode permits access. TUN creation untested."
		}
	}
	header := unix.CapUserHeader{Version: unix.LINUX_CAPABILITY_VERSION_3}
	var caps [2]unix.CapUserData
	if unix.Capget(&header, &caps[0]) == nil {
		report.NetAdmin = "Absent in the current process"
		if caps[0].Effective&(1<<unix.CAP_NET_ADMIN) != 0 {
			report.NetAdmin = "Effective in the current process"
		}
	}
}

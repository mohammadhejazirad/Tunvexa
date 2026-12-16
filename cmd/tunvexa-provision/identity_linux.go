package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strconv"

	"golang.org/x/sys/unix"
)

const account = "tunvexa-net"
const control = "tunvexa-control"

var errIdentity = errors.New("missing or unsafe local service identities, review tunvexa-sysusers.conf and local accounts")

// Only local identities are supported. Refuse ambiguous IDs and additional
// access through either primary or supplementary group membership.
func verifyIdentities(passwd, group []byte) error {
	var uid, gid, clients uint32
	userIDs := make(map[uint32]int)
	primary := make(map[uint32]int)
	groupIDs := make(map[uint32]int)
	for index, data := range [][]byte{passwd, group} {
		for line := range bytes.Lines(data) {
			line = bytes.TrimSuffix(line, []byte("\n"))
			if len(line) == 0 || line[0] == '#' {
				continue
			}
			fields := bytes.Split(line, []byte(":"))
			if index == 0 && len(fields) != 7 || index == 1 && len(fields) != 4 {
				return errIdentity
			}
			n, err := strconv.ParseUint(string(fields[2]), 10, 32)
			if err != nil || n == 1<<32-1 {
				return errIdentity
			}
			id := uint32(n)
			name := string(fields[0])
			if index == 0 {
				g, err := strconv.ParseUint(string(fields[3]), 10, 32)
				if err != nil {
					return errIdentity
				}
				userIDs[id]++
				primary[uint32(g)]++
				if name == account {
					if uid != 0 || id == 0 || string(fields[1]) != "x" || g == 0 || string(fields[5]) != "/var/lib/tunvexa-network" || string(fields[6]) != "/usr/sbin/nologin" {
						return errIdentity
					}
					uid, gid = id, uint32(g)
				}
				continue
			}
			groupIDs[id]++
			switch name {
			case account:
				if id != gid || len(fields[3]) != 0 || gid == 0 {
					return errIdentity
				}
			case control:
				if id == 0 || clients != 0 || id == gid {
					return errIdentity
				}
				clients = id
			default:
				if id == gid {
					return errIdentity
				}
			}
			for member := range bytes.SplitSeq(fields[3], []byte(",")) {
				if string(member) == account {
					return errIdentity
				}
			}
		}
	}
	if uid == 0 || clients == 0 || userIDs[uid] != 1 || primary[gid] != 1 || groupIDs[gid] != 1 || groupIDs[clients] != 1 || primary[clients] != 0 {
		return errIdentity
	}
	return nil
}

func localIdentities() error {
	var files [2][]byte
	for index, path := range []string{"/etc/passwd", "/etc/group"} {
		if !trustedParent(path) {
			return errIdentity
		}
		f, err := os.OpenFile(path, os.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW, 0)
		if err != nil {
			return errIdentity
		}
		defer f.Close()
		var st unix.Stat_t
		if unix.Fstat(int(f.Fd()), &st) != nil || st.Uid != 0 || st.Mode&unix.S_IFMT != unix.S_IFREG || st.Mode&0022 != 0 || st.Size <= 0 || st.Size > limit {
			return errIdentity
		}
		files[index], err = io.ReadAll(io.LimitReader(f, limit+1))
		if err != nil || int64(len(files[index])) != st.Size {
			return errIdentity
		}
	}
	return verifyIdentities(files[0], files[1])
}

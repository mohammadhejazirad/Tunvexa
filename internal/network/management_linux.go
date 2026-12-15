package network

import (
	"strconv"
	"strings"
	"time"
)

// TCP socket cookies distinguish a new connection that reuses an old tuple.
// Counters are evidence of bidirectional data, not proof of SSH authentication.
type streamSample struct {
	cookie, received, acked uint64
}
type managementProof struct {
	primary   streamSample
	existing  map[uint64]bool
	confirmed bool
	progress  time.Duration
}

func streams(m Management, data []byte) (streamSample, []streamSample, error) {
	var primary streamSample
	var other []streamSample
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) < 4 {
			return streamSample{}, nil, unsafeNetwork
		}
		// An additional management address or client would lose its route.
		// A single policy cannot preserve unrelated management connections.
		if endpoint(f[2]) != m.Local {
			return streamSample{}, nil, unsafeNetwork
		}
		peer := endpoint(f[3])
		if peer.Addr() != m.Remote.Addr() {
			return streamSample{}, nil, unsafeNetwork
		}
		var s streamSample
		var err error
		for _, field := range f[4:] {
			name, value, _ := strings.Cut(field, ":")
			switch name {
			case "sk":
				s.cookie, err = strconv.ParseUint(value, 16, 64)
			case "bytes_received":
				s.received, err = strconv.ParseUint(value, 10, 64)
			case "bytes_acked":
				s.acked, err = strconv.ParseUint(value, 10, 64)
			}
			if err != nil {
				return streamSample{}, nil, unsafeNetwork
			}
		}
		if s.cookie == 0 {
			return streamSample{}, nil, unsafeNetwork
		}
		if peer == m.Remote {
			if primary.cookie != 0 {
				return streamSample{}, nil, unsafeNetwork
			}
			primary = s
		} else {
			other = append(other, s)
		}
	}
	if primary.cookie == 0 || primary.received == 0 || primary.acked == 0 {
		return streamSample{}, nil, unsafeNetwork
	}
	return primary, other, nil
}

func sampleManagement(m Management) (streamSample, []streamSample, error) {
	data, err := tool(ss, "", "-HtineO", "state", "established", "sport", "=", ":"+port(m.Local))
	if err != nil {
		return streamSample{}, nil, unsafeNetwork
	}
	return streams(m, data)
}

func baseline(m Management) (managementProof, error) {
	s, others, e := sampleManagement(m)
	p := managementProof{primary: s, existing: make(map[uint64]bool)}
	for _, v := range others {
		p.existing[v.cookie] = true
	}
	return p, e
}

func (p *managementProof) check(s streamSample, others []streamSample, now time.Duration) (bool, error) {
	if s.cookie != p.primary.cookie || s.received < p.primary.received || s.acked < p.primary.acked {
		return false, unsafeNetwork
	}
	if s.received > p.primary.received && s.acked > p.primary.acked {
		p.primary = s
		p.progress = now
	}
	if !p.confirmed {
		for _, v := range others {
			if !p.existing[v.cookie] && v.received > 0 && v.acked > 0 && p.progress > 0 {
				p.confirmed = true
				break
			}
		}
	}
	if p.confirmed && now-p.progress >= time.Minute {
		return false, unsafeNetwork
	}
	return p.confirmed, nil
}

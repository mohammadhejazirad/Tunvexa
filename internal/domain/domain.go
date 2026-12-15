// Package domain defines the wire-safe error vocabulary and public profile metadata.
package domain

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	Invalid     = 2
	Dependency  = 3
	Permission  = 4
	Connection  = 5
	Timeout     = 6
	Policy      = 7
	Unsupported = 8
)

type Failure struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (f *Failure) Error() string             { return f.Message }
func Fail(code int, message string) *Failure { return &Failure{code, message} }

// Public never passes arbitrary parser, engine or network errors to a user.
func Public(err error) *Failure {
	if err == nil {
		return nil
	}
	var f *Failure
	if errors.As(err, &f) {
		return f
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return Fail(Timeout, "Operation timed out.")
	}
	if errors.Is(err, context.Canceled) {
		return Fail(Connection, "Operation canceled.")
	}
	return Fail(Policy, "Operation failed. Check permissions and input.")
}

func Text(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			return false
		}
	}
	return true
}

type Profile struct {
	Groups     []string  `json:"groups,omitempty"`
	Tags       []string  `json:"tags,omitempty"`
	ID         string    `json:"id"`
	Source     string    `json:"source_id,omitempty"`
	Label      string    `json:"label"`
	Protocol   string    `json:"protocol"`
	Transport  string    `json:"transport"`
	TLS        bool      `json:"tls"`
	Favorite   bool      `json:"favorite"`
	Stale      bool      `json:"stale"`
	LatencyMS  int       `json:"latency_ms,omitempty"`
	TestStatus string    `json:"test_status,omitempty"`
	Tested     time.Time `json:"tested_at,omitzero"`
	Created    time.Time `json:"created"`
	Updated    time.Time `json:"updated"`
}
type Quota struct {
	Upload   *uint64 `json:"upload,omitempty"`
	Download *uint64 `json:"download,omitempty"`
	Total    *uint64 `json:"total,omitempty"`
	Expire   *uint64 `json:"expire,omitempty"`
}
type Subscription struct {
	Group           string    `json:"group,omitempty"`
	Format          string    `json:"format"`
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Updated         time.Time `json:"updated"`
	Quota           Quota     `json:"quota"`
	ViaProxy        bool      `json:"via_proxy"`
	Private         bool      `json:"private_source"`
	Disabled        bool      `json:"disabled,omitempty"`
	ProfileCount    int       `json:"profile_count,omitempty"`
	WorkingCount    int       `json:"working_profiles,omitempty"`
	FailedCount     int       `json:"failed_profiles,omitempty"`
	IntervalSeconds int64     `json:"interval_seconds"`
	TimeoutSeconds  int64     `json:"timeout_seconds"`
	NextCheck       time.Time `json:"next_check,omitzero"`
}

// Name validates non-secret labels and group names that cross terminal and JSON boundaries.
func Name(s string) bool {
	return Text(s) && len(s) <= 160 && strings.TrimSpace(s) != "" && !strings.Contains(s, "://")
}

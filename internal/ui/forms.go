package ui

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	tea "charm.land/bubbletea/v2"
	"tunvexa/internal/app"
	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
)

const (
	manualURI      = "Profile URI (hidden)"
	newLabel       = "New label"
	newTag         = "Tag to add or remove"
	newGroup       = "Replace local group with"
	cloneLabel     = "Label for independent local copy"
	removeProfile  = "Type DELETE to remove this profile"
	removeSource   = "Type DELETE to remove profiles, or KEEP to detach them"
	exitPrompt     = "Exit"
	deleteAll      = "Type DELETE to remove every profile"
	removeSelected = "Type DELETE to remove the selected profiles"
	confirmURL     = "Type CHANGE to replace the subscription URL"
	replaceURL     = "New HTTPS URL (hidden). Enter validates and saves."
	subGroup       = "Group (optional)"
	subFormat      = "Format (auto, uri, base64, clash, sing-box, xray)"
	subInterval    = "Refresh interval for subs watch (default 24h)"
	subTimeout     = "HTTPS timeout (default 15s)"
	proxyURL       = "HTTPS URL via verified proxy (local DNS check)"
	testProbe      = "HTTPS probe for a brief connection test"
)

func (m *model) form(label, value string) tea.Cmd {
	id := m.selected()
	switch label {
	case manualURI:
		m.search = ""
		m.favorites = false
		m.row = 0
		m.applyFilter()
		return m.work("Validating profile...", func(_ context.Context, a app.Runtime) (string, error) {
			data := []byte(value)
			defer clear(data)
			report, e := a.Store.ImportText(data, false, "Imported Servers")
			return report.Message(), e
		})
	case newLabel, newTag, newGroup:
		action := map[string]string{newLabel: "rename", newTag: "tag", newGroup: "group"}[label]
		return m.work("Saving...", func(_ context.Context, a app.Runtime) (string, error) {
			return "Profile updated.", a.Store.Edit(id, action, value)
		})
	case cloneLabel:
		return m.work("Copying...", func(_ context.Context, a app.Runtime) (string, error) {
			_, e := a.Store.Clone(id, value)
			return "Independent local profile created.", e
		})
	case removeProfile, removeSource, deleteAll, removeSelected:
		if label == removeSource && value == "KEEP" {
			return m.work("Detaching...", func(_ context.Context, a app.Runtime) (string, error) {
				return "Subscription removed. Profiles were kept as local copies.", a.Store.ReleaseSubscription(id)
			})
		}
		if value != "DELETE" {
			m.notice = "Removal canceled."
			return nil
		}
		return m.work("Removing...", func(_ context.Context, a app.Runtime) (string, error) {
			if label == removeSource {
				return "Source and associated profiles removed.", a.Store.RemoveSubscription(id)
			}
			if label == removeSelected {
				ids := append([]string(nil), m.pendingIDs...)
				e := a.Store.DeleteIDs(ids)
				return "Selected profiles removed.", e
			}
			if label == deleteAll {
				path := filepath.Join(a.Store.Dir, "redacted-"+time.Now().UTC().Format("20060102T150405Z")+".json")
				n, e := a.Store.DeleteProfiles(path)
				return fmt.Sprintf("%d profiles removed. Redacted backup written in the data directory.", n), e
			}
			return "Profile removed.", a.Store.Edit(id, "delete", "")
		})
	case testProbe:
		return m.work("Testing through both listeners...", func(ctx context.Context, a app.Runtime) (string, error) {
			a.Probe = value
			result, e := a.Test(ctx, id)
			return fmt.Sprintf("Dual HTTPS check took %d ms. Test stopped.", result.ProbeMS), e
		})
	case confirmURL:
		if value != "CHANGE" || id == "" {
			m.notice = "URL change canceled."
			return nil
		}
		return m.ask(replaceURL)
	case replaceURL:
		if id == "" {
			m.notice = "Select a subscription first."
			return nil
		}
		via := m.list.Subscriptions[m.row].ViaProxy
		return m.work("Validating new subscription URL...", func(ctx context.Context, a app.Runtime) (string, error) {
			d, e := a.Store.RotateSubscription(ctx, id, value, false, via)
			return fmt.Sprintf("URL updated. %d added, %d updated, %d stale.", d.Added, d.Updated, d.Removed), e
		})
	case subName:
		if !domain.Name(value) || len(value) > 120 {
			m.notice = "Choose a name of 1 to 120 bytes."
			return m.ask(subName)
		}
		m.subName = value
		return m.ask(subGroup)
	case subGroup:
		if value != "" && !domain.Name(value) {
			m.notice = "Invalid group."
			return m.ask(subGroup)
		}
		m.subOptions.Group = value
		return m.ask(subFormat)
	case subFormat:
		if !profiles.FormatValid(value) {
			m.notice = "Choose a listed format."
			return m.ask(subFormat)
		}
		m.subOptions.Format = value
		return m.ask(subInterval)
	case subInterval, subTimeout:
		var duration time.Duration
		if value != "" {
			d, e := time.ParseDuration(value)
			if e != nil || d%time.Second != 0 || label == subInterval && (d < 15*time.Minute || d > 720*time.Hour) || label == subTimeout && (d < time.Second || d > 2*time.Minute) {
				m.notice = "Use 15m to 720h for intervals and 1s to 2m for timeouts."
				return m.ask(label)
			}
			duration = d
		}
		if label == subInterval {
			m.subOptions.Interval = duration
			return m.ask(subTimeout)
		}
		m.subOptions.Timeout = duration
		if m.subOptions.ViaProxy {
			return m.ask(proxyURL)
		}
		return m.ask(subURL)
	case subURL, proxyURL:
		name, opts := m.subName, m.subOptions
		note := "Fetching directly..."
		if opts.ViaProxy {
			note = "Fetching via verified proxy..."
		}
		return m.work(note, func(ctx context.Context, a app.Runtime) (string, error) {
			d, e := a.Store.Subscribe(ctx, name, value, opts)
			return fmt.Sprintf("%d profiles added.", d.Added), e
		})
	}
	return nil
}

func (m *model) applyFilter() {
	m.matches = nil
	if m.search != "" || m.favorites || m.sort != "" {
		m.matches, _ = (app.Filter{Query: m.search, Favorites: m.favorites, Sort: m.sort}).Profiles(m.list.Profiles)
	}
}

func (m *model) lock() {
	clear(m.runtime.Store.Pass)
	m.runtime.Store.Pass = nil
	m.locked = true
	m.list = app.List{}
	m.row = 0
	m.search, m.subName, m.sort = "", "", ""
	m.favorites = false
	m.subOptions = app.SubscriptionOptions{}
	m.applyFilter()
	m.notice = "Vault locked."
}

func (m *model) profileKey(key string) tea.Cmd {
	switch key {
	case "a":
		return m.ask(manualURI)
	case "*":
		m.favorites = !m.favorites
		m.row = 0
		m.applyFilter()
		return nil
	case "s":
		m.sort = map[string]string{"": "label", "label": "protocol", "protocol": "updated", "updated": ""}[m.sort]
		m.row = 0
		m.applyFilter()
		return nil
	}
	id := m.selected()
	if id == "" {
		m.notice = "Select a profile first."
		return nil
	}
	switch key {
	case "f":
		return m.work("Saving...", func(_ context.Context, r app.Runtime) (string, error) {
			return "Favorite updated.", r.Store.Edit(id, "favorite", "")
		})
	case "n":
		return m.ask(newLabel)
	case "g":
		return m.ask(newGroup)
	case "b":
		return m.ask(newTag)
	case "y":
		return m.ask(cloneLabel)
	case "x":
		return m.ask(removeProfile)
	case "v":
		return m.ask(testProbe)
	}
	return nil
}

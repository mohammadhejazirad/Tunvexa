// Package cli provides the non-interactive entry point and output contract.
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/term"
	"tunvexa/internal/app"
	"tunvexa/internal/desktop"
	"tunvexa/internal/domain"
	"tunvexa/internal/engine"
	"tunvexa/internal/installation"
	"tunvexa/internal/network"
	"tunvexa/internal/profiles"
	"tunvexa/internal/storage"
	"tunvexa/internal/ui"
)

const usage = `Tunvexa   Connect. Route. Protect.   Internal development build

tunvexa [options] [command]
  version | doctor [--check-network --probe HTTPS_URL]
  engines list | engines verify [--engine xray|wireguard --file PATH]
  install | repair | uninstall --user (--dry-run | --yes)
  engines import --user --engine xray --file PATH (--dry-run | --yes)
  engines remove --user --engine xray (--dry-run | --yes)
  profiles import (--stdin | --file PATH) [--dry-run] [--format F] [--group NAME]
  profiles add (--stdin | --file PATH) [--format F] [--group NAME]
  profiles edit ID (--stdin | --file PATH) [--format F] --yes
  profiles clone ID --name LABEL
  profiles tag ID --name TAG | profiles group ID --name NAME
  profiles export ID --file NEW_PATH [--encrypted --yes]
  profiles list [--search TEXT] [--group NAME] [--tag TAG] [--favorites]
      [--sort label|protocol|updated]
  profiles show ID | profiles test ID [--probe HTTPS_URL]
  profiles batch --group NAME --probe HTTPS_URL
  profiles favorite ID | profiles rename ID --name LABEL
  profiles delete ID --yes | profiles delete-all --yes --file REDACTED_BACKUP
  profiles copy-address ID | profiles copy-share ID --yes
  subs add --name NAME --stdin (--direct | --via-proxy)
      [--group NAME] [--format F] [--interval 24h] [--timeout 15s]
      [--allow-private --yes]
  subs list | subs show ID
  subs refresh ID (--direct | --via-proxy) [--dry-run]
  subs rotate ID --stdin (--direct | --via-proxy) (--dry-run | --yes)
  subs watch ID (--direct | --via-proxy)
  subs remove ID --yes [--keep-profiles]
  subs enable ID | subs disable ID
  run --profile ID --mode proxy --probe HTTPS_URL
  connect ID --mode proxy [--dry-run] [--probe HTTPS_URL]
  routing show | connect ID --mode tunnel --dry-run
  connect ID --mode tunnel --daemon --dry-run
  connect ID --mode tunnel --daemon --plan ID --yes [--auto-reconnect]
      Requires the approved Linux service and a live SSH management path.
      Keep SSH active and open a second login during verification.
  recover --yes                Request installed Linux network recovery
  daemon run | service status
  service start|stop|restart|enable|disable --user --yes
  connect --profile ID --daemon --probe HTTPS_URL [--auto-reconnect]
  status [--watch] | disconnect | reconnect
  config validate | config backup --file NEW_PATH [--encrypted --yes]
  config restore --file ENCRYPTED_BACKUP --yes   (empty workspace only)
  proxy gnome --yes   Follow the active daemon in GNOME. Ctrl+C restores desktop settings.
  proxy gnome-restore --yes   Recover after an interrupted desktop session.
  proxy env --shell bash|zsh|fish|powershell
  import (--file PATH | --stdin | --clipboard) [--dry-run] [--group NAME]
  ip [--refresh]
  migrate --file PATH [--dry-run]
  settings show | settings set --name KEY --value VALUE
  exec -- COMMAND [ARG...]

  --format F                   auto, uri, base64, clash, sing-box or xray
                               wireguard, openvpn or anyconnect for local profiles
  --portable --data-dir DIR    Private workspace, required for portable mode
  --passphrase-file PATH       Private file for automation, 12-4096 bytes
  --core PATH                  Absolute path to the locked tunvexa-core executable
  --socks-port N --http-port N Default loopback ports 10808 and 10809
  --daemon                     Use an existing user daemon for connections
  --mixed-port N               Serve both protocols on one loopback port
  --listen 127.0.0.1|::1       Loopback address
  --auth-file PATH             Private file containing username and password on two lines
  --theme midnight|light|native
  --json --non-interactive --ascii --no-color --help

Without a command, a terminal opens the dashboard. Connections run in the
foreground unless --daemon is set. A managed start returns Validating.
Check status for Connected after both probes succeed. Use a user-controlled HTTPS probe without secrets. A dry run or
profile test without --probe checks the core configuration only. A profile
test with --probe opens both ports briefly. Subscription DNS checks run
locally even with --via-proxy. Use --allow-private --yes only for your
own direct HTTPS service at one private or loopback IP literal.
Proxy settings affect participating apps only. Use socks5h for remote DNS
when supported. Clients using socks5 may resolve names locally.`

var invalid = domain.Fail(domain.Invalid, "Invalid command or arguments. See tunvexa --help.")

type options struct {
	app.Runtime
	flags        map[string]string
	words, child []string
}

func (o *options) has(name string) bool { _, ok := o.flags[name]; return ok }
func (o *options) parse(args []string) error {
	o.flags = map[string]string{}
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		if arg == "--" {
			if len(args) == 0 {
				return invalid
			}
			o.child = args
			break
		}
		if !strings.HasPrefix(arg, "-") {
			if strings.ContainsAny(arg, " \t\n") || arg == "" {
				return invalid
			}
			o.words = append(o.words, arg)
			continue
		}
		name := strings.TrimPrefix(arg, "--")
		if o.has(name) {
			return invalid
		}
		switch name {
		case "user", "daemon", "auto-reconnect", "check-network", "favorites", "via-proxy", "allow-private", "encrypted", "json", "non-interactive", "no-color", "ascii", "help", "portable", "direct", "stdin", "dry-run", "yes", "watch", "clipboard", "keep-profiles", "refresh":
			o.flags[name] = "1"
		case "plan", "engine", "listen", "mixed-port", "auth-file", "theme", "group", "format", "tag", "search", "sort", "interval", "timeout", "name", "value", "data-dir", "passphrase-file", "core", "probe", "profile", "shell", "file", "mode", "socks-port", "http-port":
			if len(args) == 0 || args[0] == "" || strings.HasPrefix(args[0], "--") {
				return invalid
			}
			o.flags[name] = args[0]
			args = args[1:]
		default:
			return invalid
		}
	}
	if len(o.child) > 0 && !slices.Equal(o.words, []string{"exec"}) {
		return invalid
	}
	switch {
	case len(o.words) == 1 && o.words[0] == "backup":
		o.words = []string{"config", "backup"}
	case len(o.words) == 1 && o.words[0] == "restore":
		o.words = []string{"config", "restore"}
	case len(o.words) > 0 && (o.words[0] == "subscriptions" || o.words[0] == "subscription"):
		o.words[0] = "subs"
	}
	if e := o.validate(); e != nil {
		return e
	}
	if o.has("portable") && !o.has("data-dir") {
		return invalid
	}
	dir := o.flags["data-dir"]
	if dir == "" {
		if runtime.GOOS == "linux" {
			dir = os.Getenv("XDG_DATA_HOME")
			if !filepath.IsAbs(dir) {
				home, e := os.UserHomeDir()
				if e != nil {
					return storage.ErrPrivate
				}
				dir = filepath.Join(home, ".local", "share")
			}
		} else if runtime.GOOS == "windows" {
			dir = os.Getenv("LOCALAPPDATA")
			if !filepath.IsAbs(dir) {
				return storage.ErrPrivate
			}
		} else {
			var e error
			dir, e = os.UserConfigDir()
			if e != nil {
				return storage.ErrPrivate
			}
		}
		dir = filepath.Join(dir, "tunvexa")
	}
	abs, e := filepath.Abs(dir)
	if e != nil {
		return storage.ErrPrivate
	}
	o.Store.Dir = abs
	o.Core = o.flags["core"]
	if o.Core == "" {
		exe, e := os.Executable()
		if e != nil {
			return invalid
		}
		o.Core = filepath.Join(filepath.Dir(exe), "tunvexa-core")
	}
	o.Managed = o.has("daemon")
	o.TunnelReview = o.Managed && !o.has("portable") && !o.has("core") && !o.has("probe") && !o.has("auth-file") &&
		!o.has("listen") && !o.has("mixed-port") && !o.has("socks-port") && !o.has("http-port")
	o.Probe = o.flags["probe"]
	o.Ports = engine.Ports{SOCKS: 10808, HTTP: 10809}
	if o.has("http-port") {
		o.Ports.HTTP, _ = strconv.Atoi(o.flags["http-port"])
	}
	if o.has("socks-port") {
		o.Ports.SOCKS, _ = strconv.Atoi(o.flags["socks-port"])
	}
	o.Ports.Listen = o.flags["listen"]
	if o.has("mixed-port") {
		if o.has("http-port") || o.has("socks-port") {
			return invalid
		}
		o.Ports.Mixed = true
		o.Ports.HTTP, _ = strconv.Atoi(o.flags["mixed-port"])
		o.Ports.SOCKS = o.Ports.HTTP
	}
	if o.has("auth-file") && !o.has("help") {
		b, e := storage.ReadPrivate(o.flags["auth-file"], 512)
		if e != nil {
			return e
		}
		defer clear(b)
		user, pass, ok := strings.Cut(strings.TrimSuffix(string(b), "\n"), "\n")
		o.Auth = &profiles.LocalAuth{Username: user, Password: pass}
		if !ok || !o.Auth.Valid() {
			return domain.Fail(domain.Invalid, "Use a username and a password of 12 to 255 bytes on separate lines.")
		}
		o.Ports.Authenticated = true
	}
	return o.Ports.Validate()
}

type envelope struct {
	Schema   int             `json:"schema_version"`
	OK       bool            `json:"ok"`
	Data     any             `json:"data"`
	Error    *domain.Failure `json:"error"`
	Warnings []string        `json:"warnings"`
}

func (o *options) output(value any, err error) int {
	f := domain.Public(err)
	if f != nil {
		value = nil
	}
	if o.has("json") {
		_ = json.NewEncoder(os.Stdout).Encode(envelope{1, f == nil, value, f, []string{}})
	} else if f != nil {
		fmt.Fprintln(os.Stderr, f.Message)
	} else if s, ok := value.(string); ok {
		fmt.Println(strings.TrimSuffix(s, "\n"))
	} else if st, ok := value.(engine.State); ok {
		if st.Tunnel != "" {
			fmt.Println("Tunnel Mode", st.Tunnel, st.Phase)
			if st.Phase == "Verifying" {
				fmt.Println("Keep SSH active and open a fresh login from the same address.")
			}
			if st.Phase == "Failed" {
				fmt.Println("Check network recovery and the approved policy before retrying.")
			}
		} else if st.Phase == "Connected" {
			fmt.Println("Proxy connected — apps must use proxy")
			fmt.Println(st.Ports.URLs())
			if st.Ports.Authenticated {
				fmt.Println("Local proxy authentication required.")
			}
		} else {
			fmt.Println(st.Phase)
		}
	} else {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(value)
	}
	if f != nil {
		return f.Code
	}
	return 0
}

func (o *options) unlock() error {
	var b []byte
	var e error
	if o.has("passphrase-file") {
		b, e = storage.ReadPrivate(o.flags["passphrase-file"], 4098)
		if e != nil {
			return e
		}
		b = bytes.TrimRight(b, "\r\n")
	} else if !o.has("json") && !o.has("non-interactive") && !o.has("stdin") && term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Fprint(os.Stderr, "Vault passphrase: ")
		b, e = term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
	}
	if e != nil || len(b) < 12 || len(b) > 4096 {
		clear(b)
		return domain.Fail(domain.Permission, "Use a passphrase of 12 to 4096 bytes. For automation supply --passphrase-file.")
	}
	o.Store.Pass = b
	return nil
}

func Main(ctx context.Context, args []string) int {
	var o options
	if err := o.parse(args); err != nil {
		for _, arg := range args {
			if arg == "--" {
				break
			}
			if arg == "--json" {
				o.flags["json"] = "1"
			}
		}
		return o.output(nil, err)
	}
	defer func() { clear(o.Store.Pass) }()
	words := o.words
	tty := term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
	if o.has("help") || len(words) == 0 && (!tty || o.has("non-interactive") || o.has("json") || os.Getenv("TERM") == "dumb") {
		return o.output(usage, nil)
	}
	if len(words) == 0 || words[0] == "run" || words[0] == "daemon" || words[0] == "connect" || words[0] == "profiles" && len(words) > 1 && (words[1] == "batch" || words[1] == "test") {
		release, e := installation.Hold()
		if e != nil {
			return o.output(nil, e)
		}
		defer release()
	}
	if len(words) == 0 {
		if e := engine.Unprivileged(); e != nil {
			return o.output(nil, e)
		}
		if o.has("passphrase-file") {
			if e := o.unlock(); e != nil {
				return o.output(nil, e)
			}
		}
		if err := ui.Run(ctx, o.Runtime, o.has("ascii"), o.has("no-color") || os.Getenv("NO_COLOR") != "", o.flags["theme"]); err != nil {
			return o.output(nil, err)
		}
		return 0
	}
	cmd := strings.Join(words, " ")
	switch cmd {
	case "install", "repair", "uninstall", "engines import", "engines remove":
		if !o.has("user") || o.has("portable") || o.has("yes") && o.has("dry-run") {
			return o.output(nil, invalid)
		}
		if !o.has("yes") && !o.has("dry-run") {
			return o.output(nil, domain.Fail(domain.Permission, "Review --dry-run before confirming with --yes."))
		}
		op := strings.TrimPrefix(cmd, "engines ")
		if op != cmd && (o.flags["engine"] != "xray" || (op == "import" && !o.has("file")) || o.has("core")) {
			return o.output(nil, invalid)
		}
		return o.output(installation.User(op, o.Core, o.flags["file"], o.has("dry-run")))
	case "config backup", "config restore", "config validate":
		if cmd != "config validate" && !o.has("file") {
			return o.output(nil, invalid)
		}
		if (cmd == "config restore" || o.has("encrypted")) && !o.has("yes") {
			return o.output(nil, domain.Fail(domain.Permission, "This operation includes credentials. Review the destination and use --yes to confirm."))
		}
		if e := o.unlock(); e != nil {
			return o.output(nil, e)
		}
		switch cmd {
		case "config restore":
			return o.output("Encrypted snapshot restored.", o.Store.Restore(o.flags["file"]))
		case "config backup":
			msg := "Redacted metadata exported. Credentials are excluded."
			if o.has("encrypted") {
				msg = "Encrypted backup saved. Keep the passphrase separate."
			}
			return o.output(msg, o.Store.Backup(o.flags["file"], o.has("encrypted")))
		default:
			return o.output("Workspace validated.", o.Store.Validate())
		}
	case "version":
		return o.output(map[string]string{"version": "development", "go": runtime.Version(), "os": runtime.GOOS, "arch": runtime.GOARCH}, nil)
	case "doctor":
		report := o.Doctor()
		if o.has("check-network") {
			check, e := engine.CheckActive(ctx, o.Store.Dir, o.Probe)
			if e != nil {
				return o.output(nil, e)
			}
			report.Check = &check
		}
		return o.output(report, nil)
	case "recover":
		if !o.has("yes") {
			return o.output(nil, domain.Fail(domain.Permission, "Confirm rollback of the service-owned network lease with --yes."))
		}
		return o.output(network.RequestRecovery(ctx))
	case "routing show":
		return o.output(network.Preview())
	case "engines list":
		return o.output(engine.Inventory(ctx, o.Core), nil)
	case "engines verify":
		if o.flags["engine"] == "xray" {
			file := o.flags["file"]
			if file == "" {
				file = filepath.Join(filepath.Dir(o.Core), engine.XrayBinary)
			}
			return o.output("Verified Xray "+engine.XrayVersion, engine.VerifyXray(file))
		}
		if o.flags["engine"] == "wireguard" && o.has("file") {
			return o.output("Verified wireguard-tools "+engine.WGVersion, engine.VerifyWireGuard(ctx, o.flags["file"]))
		}
		if o.has("file") || o.has("engine") && o.flags["engine"] != "sing-box" {
			return o.output(nil, invalid)
		}
		return o.output("Verified sing-box "+engine.Version, engine.Verify(o.Core))
	case "proxy gnome", "proxy gnome-restore":
		if !o.has("yes") {
			return o.output(nil, domain.Fail(domain.Permission, "Use --yes to confirm changes to the GNOME desktop proxy. Bypass rules still apply."))
		}
		return o.output(desktop.GNOME(ctx, o.Store.Dir, cmd == "proxy gnome-restore"))
	case "proxy env":
		return o.output(shellEnv(o.flags["shell"], o.Ports))
	case "exec":
		if len(o.child) == 0 || o.has("json") {
			return o.output(nil, invalid)
		}
		code, e := execute(ctx, o.Store.Dir, o.child)
		if e != nil {
			return o.output(nil, e)
		}
		return code
	case "daemon run":
		if err := engine.Daemon(ctx, o.Store.Dir, o.Core); err != nil {
			return o.output(nil, err)
		}
		return 0
	case "service start", "service stop", "service restart", "service enable", "service disable":
		if !o.has("yes") {
			return o.output(nil, domain.Fail(domain.Permission, "Confirm the installed user service operation with --yes. Stop and restart interrupt current connections."))
		}
		return o.output(installation.Service(ctx, words[1]))
	case "service status":
		st, e := engine.Status(o.Store.Dir, false)
		return o.output(map[string]bool{"running": st.Daemon}, e)
	case "reconnect":
		return o.output(engine.Reconnect(o.Store.Dir))
	case "import":
		return o.output(o.importMixed(ctx))
	case "ip":
		return o.output(o.publicIP(ctx))
	case "migrate":
		return o.output(o.migrateFile())
	case "settings show", "settings set":
		if e := o.unlock(); e != nil {
			return o.output(nil, e)
		}
		if cmd == "settings show" {
			list, e := o.Store.List()
			return o.output(list.Session, e)
		}
		if !o.has("name") || !o.has("value") {
			return o.output(nil, invalid)
		}
		return o.output("Setting saved.", o.Store.SetPref(o.flags["name"], o.flags["value"]))
	case "status", "disconnect":
		for {
			state, e := engine.Status(o.Store.Dir, cmd == "disconnect")
			code := o.output(state, e)
			if e != nil || !o.has("watch") || cmd != "status" {
				return code
			}
			select {
			case <-ctx.Done():
				return 0
			case <-time.After(time.Second):
			}
		}
	}
	if words[0] == "run" || words[0] == "connect" {
		id := o.flags["profile"]
		if len(words) == 2 && words[0] == "connect" {
			id = words[1]
		} else if id == "" {
			return o.output(nil, invalid)
		}
		if o.flags["mode"] == "tunnel" && o.Managed {
			if !o.has("dry-run") && (!o.has("yes") || !o.has("plan")) {
				return o.output(nil, domain.Fail(domain.Permission, "Review the service dry run and confirm with --plan ID --yes."))
			}
			if e := o.unlock(); e != nil {
				return o.output(nil, e)
			}
			if o.has("dry-run") {
				return o.output(o.TunnelPlan(ctx, id))
			}
			return o.output(o.StartTunnel(ctx, id, o.flags["plan"], o.has("auto-reconnect")))
		}
		if o.flags["mode"] == "tunnel" && o.has("dry-run") {
			if e := o.unlock(); e != nil {
				return o.output(nil, e)
			}
			out, e := o.Store.Resolve(id)
			native := e == app.ErrNative
			if e != nil && !native {
				return o.output(nil, e)
			}
			p, e := network.Preview()
			if e != nil {
				return o.output(nil, e)
			}
			if native {
				p.Blockers = append(p.Blockers, "The selected profile requires a native network adapter.")
			} else if _, e := (profiles.Request{MTU: 1400, Out: out}).Configuration(); e != nil {
				p.Blockers = append(p.Blockers, "The tunnel adapter requires an IP endpoint and UDP capability.")
			}
			return o.output(p, nil)
		}
		if o.has("mode") && o.flags["mode"] != "proxy" {
			return o.output(nil, domain.Fail(domain.Unsupported, "Unsupported configuration. Tunnel Mode requires a validated network service. No changes were made."))
		}
		if !o.has("dry-run") && !o.has("probe") {
			return o.output(nil, domain.Fail(domain.Invalid, "Specify --probe with an HTTPS endpoint you control."))
		}
		if e := o.unlock(); e != nil {
			return o.output(nil, e)
		}
		if o.Managed {
			return o.output(o.StartManaged(id, o.has("auto-reconnect")))
		}
		e := o.Run(ctx, id, o.has("dry-run"), func(st engine.State) {
			// Report failure once, with its typed error and unsuccessful envelope.
			if st.Phase != "Failed" {
				o.output(st, nil)
			}
		})
		if e != nil {
			return o.output(nil, e)
		}
		if o.has("dry-run") {
			return o.output("Core configuration validated. No connection started.", nil)
		}
		return 0
	}
	if len(words) < 2 || len(words) > 3 || words[0] != "profiles" && words[0] != "subs" {
		return o.output(nil, invalid)
	}
	if e := o.unlock(); e != nil {
		return o.output(nil, e)
	}
	if len(words) == 3 && words[0] == "subs" && words[1] == "watch" {
		err := o.Store.Watch(ctx, words[2], o.has("via-proxy"), func(d app.Diff) { o.output(d, nil) })
		if err != nil {
			return o.output(nil, err)
		}
		return 0
	}
	return o.output(o.manage(ctx))
}

func (o *options) manage(ctx context.Context) (any, error) {
	group, act := o.words[0], o.words[1]
	id := ""
	if len(o.words) == 3 {
		id = o.words[2]
	}
	if act == "batch" && group == "profiles" && id == "" {
		return o.TestGroup(ctx, o.flags["group"])
	}
	if act == "delete-all" && group == "profiles" && id == "" {
		if !o.has("yes") || !o.has("file") {
			return nil, domain.Fail(domain.Permission, "Delete all writes a redacted backup first. Pass --yes and --file.")
		}
		n, e := o.Store.DeleteProfiles(o.flags["file"])
		return fmt.Sprintf("%d profiles removed. Redacted backup created.", n), e
	}
	if (act == "list" || act == "import" || act == "add") != (id == "") {
		return nil, invalid
	}
	if act == "list" || act == "show" {
		l, err := o.Store.List()
		if err != nil {
			return nil, err
		}
		if group == "subs" {
			if id == "" {
				return l.Subscriptions, nil
			}
			for _, s := range l.Subscriptions {
				if s.ID == id {
					return s, nil
				}
			}
		} else {
			if id == "" {
				f := app.Filter{Query: o.flags["search"], Tag: o.flags["tag"], Group: o.flags["group"], Sort: o.flags["sort"], Favorites: o.has("favorites")}
				return f.Profiles(l.Profiles)
			}
			for _, p := range l.Profiles {
				if p.ID == id {
					return p, nil
				}
			}
		}
		return nil, domain.Fail(domain.Invalid, "Entry not found.")
	}
	if act == "delete" || act == "remove" {
		if !o.has("yes") {
			return nil, domain.Fail(domain.Permission, "Review the selected ID. Pass --yes to confirm removal.")
		}
	}
	if group == "profiles" {
		switch act {
		case "export":
			if !o.has("file") {
				return nil, invalid
			}
			if o.has("encrypted") && !o.has("yes") {
				return nil, domain.Fail(domain.Permission, "This export includes credentials. Confirm with --yes.")
			}
			return "Profile exported.", o.Store.Export(id, o.flags["file"], o.has("encrypted"))
		case "clone":
			return o.Store.Clone(id, o.flags["name"])
		case "import", "add", "edit":
			if act == "edit" && !o.has("yes") {
				return nil, domain.Fail(domain.Permission, "Confirm replacement of the selected local profile with --yes.")
			}
			if o.has("stdin") == o.has("file") {
				return nil, invalid
			}
			var b []byte
			var e error
			if o.has("stdin") {
				b, e = io.ReadAll(io.LimitReader(os.Stdin, profiles.MaxBytes+1))
				if e != nil {
					return nil, invalid
				}
			} else {
				b, e = storage.ReadPrivate(o.flags["file"], profiles.MaxBytes)
				if e != nil {
					return nil, e
				}
			}
			defer clear(b)
			if act == "edit" {
				return "Saved profile updated. Existing sessions keep their original settings.", o.Store.Replace(id, b, o.flags["format"])
			}
			if act == "add" && o.flags["format"] != "wireguard" && o.flags["format"] != "openvpn" && o.flags["format"] != "anyconnect" {
				nodes, e := profiles.ParseAs(b, o.flags["format"])
				if e != nil {
					return nil, e
				}
				if len(nodes) != 1 {
					return nil, domain.Fail(domain.Invalid, "Provide one profile or use profiles import for a list.")
				}
			}
			return o.Store.ImportAs(b, o.has("dry-run"), o.flags["format"], o.flags["group"])
		case "favorite", "delete", "rename", "tag", "group":
			return "Profile updated.", o.Store.Edit(id, act, o.flags["name"])
		case "copy-address":
			addr, e := o.Store.Address(id)
			if e != nil {
				return nil, e
			}
			if e = clipboardWrite(ctx, addr); e != nil {
				return nil, domain.Fail(domain.Dependency, "Clipboard unavailable. Server address was not copied.")
			}
			return "Server address copied.", nil
		case "copy-share":
			if !o.has("yes") {
				return nil, domain.Fail(domain.Permission, "Copying a share link includes credentials. Confirm with --yes.")
			}
			return "Share link copied to the clipboard.", o.Store.CopyShare(ctx, id)
		case "test":
			if o.has("probe") {
				result, e := o.Test(ctx, id)
				status, ms := "Available", 0
				if e != nil {
					status = "Unreachable"
					if domain.Public(e).Code == domain.Timeout {
						status = "Timeout"
					}
				} else {
					ms = int(result.ProbeMS)
				}
				_ = o.Store.RememberTest(id, status, ms)
				if e != nil {
					return nil, e
				}
				return map[string]any{"profile_id": id, "dual_https_probe_ms": result.ProbeMS, "timings": result.Timings, "verified_at": result.Verified, "state": result.Phase}, nil
			}
			return "Core configuration validated. No connection started.", o.Run(ctx, id, true, nil)
		}
	} else {
		switch act {
		case "add", "rotate":
			if !o.has("stdin") || act == "add" && !o.has("name") {
				return nil, invalid
			}
			opts := app.SubscriptionOptions{Format: o.flags["format"], Group: o.flags["group"], ViaProxy: o.has("via-proxy")}
			for key, dst := range map[string]*time.Duration{"interval": &opts.Interval, "timeout": &opts.Timeout} {
				if o.has(key) {
					val, e := time.ParseDuration(o.flags[key])
					if e != nil || val <= 0 {
						return nil, invalid
					}
					*dst = val
				}
			}
			if o.has("allow-private") && !o.has("yes") {
				return nil, domain.Fail(domain.Permission, "Confirm access to your private HTTPS address with --yes.")
			}
			b, e := io.ReadAll(io.LimitReader(os.Stdin, 8193))
			if e != nil || len(b) > 8192 {
				return nil, invalid
			}
			defer clear(b)
			raw := strings.TrimSpace(string(b))
			if act == "rotate" {
				return o.Store.RotateSubscription(ctx, id, raw, o.has("dry-run"), o.has("via-proxy"))
			}
			if o.has("allow-private") {
				u, err := url.Parse(raw)
				if err != nil || u.Hostname() == "" {
					return nil, invalid
				}
				opts.PrivateIP = u.Hostname()
			}
			return o.Store.Subscribe(ctx, o.flags["name"], raw, opts)
		case "refresh":
			return o.Store.Refresh(ctx, id, o.has("dry-run"), o.has("via-proxy"))
		case "enable", "disable":
			return "Subscription updated.", o.Store.SetSubscription(id, act == "disable")
		case "remove":
			if o.has("keep-profiles") {
				return "Subscription removed. Profiles were kept as local copies.", o.Store.ReleaseSubscription(id)
			}
			return "Subscription and associated profiles removed.", o.Store.RemoveSubscription(id)
		}
	}
	return nil, invalid
}

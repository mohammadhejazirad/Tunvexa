package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"tunvexa/internal/engine"
)

func TestOptions(t *testing.T) {
	for _, s := range []string{
		"subs rotate id --direct --stdin", "subs rotate id --direct --stdin --yes --dry-run",
		"subs rotate id --stdin --yes", "subs rotate id --direct --yes", "subs rotate id --stdin --via-proxy --yes --allow-private",
		"subs rotate id --direct --via-proxy --stdin --dry-run", "subs rotate --direct --stdin --yes",
		"recover --user --yes", "recover --yes --portable --data-dir /tmp", "recover --yes --core /bin/false", "recover --dry-run", "service start", "service restart --user --core /bin/false", "service enable --user --data-dir /tmp", "service start --user --yes --portable", "service status --yes", "service disable --user --dry-run", "subs add --direct --via-proxy", "subs add --via-proxy --allow-private --yes", "subs watch id", "subs refresh id --direct --via-proxy", "profiles delete ID --dry-run", "profiles import --mode tunnel", "run --profile a --profile b", "doctor --watch", "status --shell bash", "exec --", "proxy env --http-port 10808", "--portable", "--probe --mode", "status --wat", "unknown", "--dry-run"} {
		var o options
		if e := o.parse(strings.Fields(s)); e == nil {
			t.Errorf("accepted %q", s)
		}
	}
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		out, e := shellEnv(shell, engine.Ports{SOCKS: 10808, HTTP: 10809})
		if e != nil || !strings.Contains(out, "socks5h://127.0.0.1:10808") || strings.Contains(out, "0.0.0.0") {
			t.Fatal(e)
		}
	}
	if _, e := shellEnv("sh;exit", engine.Ports{}); e == nil {
		t.Fatal("invalid shell")
	}
}
func TestProcess(t *testing.T) {
	if os.Getenv("TUNVEXA_CLI_TEST") != "1" {
		return
	}
	for i, s := range os.Args {
		if s == "--" {
			os.Exit(Main(t.Context(), os.Args[i+1:]))
		}
	}
	t.Fatal("missing arguments")
}
func TestCLI(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux filesystem test")
	}
	tmp := t.TempDir()
	pass := filepath.Join(tmp, "passphrase")
	if err := os.WriteFile(pass, []byte("synthetic passphrase\n"), 0600); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(tmp, "data")
	run := func(code int, stdin string, arguments ...string) envelope {
		t.Helper()
		args := []string{"-test.run=^TestProcess$", "--", "--json", "--portable", "--data-dir", dir, "--non-interactive", "--passphrase-file", pass}
		cmd := exec.Command(os.Args[0], append(args, arguments...)...)
		cmd.Env = append(os.Environ(), "TUNVEXA_CLI_TEST=1", "GORACE=atexit_sleep_ms=0")
		cmd.Stdin = strings.NewReader(stdin)
		var buf, diag bytes.Buffer
		cmd.Stdout = &buf
		cmd.Stderr = &diag
		_ = cmd.Run()
		var response envelope
		if cmd.ProcessState.ExitCode() != code || diag.Len() != 0 || json.Unmarshal(buf.Bytes(), &response) != nil || response.Schema != 1 || response.OK != (code == 0) || strings.Contains(buf.String(), "private-value") || strings.Contains(buf.String(), "\x1b") {
			t.Fatalf("unexpected CLI result exit %d %q %q", cmd.ProcessState.ExitCode(), buf.String(), diag.String())
		}
		return response
	}
	run(0, "", "version")
	run(0, "", "doctor")
	run(8, "", "connect", "example", "--mode", "tunnel")
	run(2, "", "connect", "example", "--mode", "tunnel", "--dry-run")
	run(2, "", "profiles", "import", "--file", "file", "--stdin")
	run(2, "", "profiles", "delete", "x", "--dry-run", "--yes")
	run(4, "https://127.0.0.1/private-value", "subs", "add", "--name", "test", "--stdin", "--direct", "--allow-private")
	run(7, "https://169.254.169.254/private-value", "subs", "add", "--name", "test", "--stdin", "--direct", "--allow-private", "--yes")
	run(7, "https://example.invalid/private-value", "subs", "add", "--name", "test", "--stdin", "--via-proxy")
	run(2, "https://example.invalid/private-value", "subs", "add", "--name", "test", "--stdin", "--direct", "--interval", "1s")
	run(7, "https://127.0.0.1/private-value", "subs", "add", "--name", "test", "--stdin", "--direct")
	run(0, "socks5://u:private-value@127.0.0.1:8080#Example", "profiles", "import", "--stdin", "--dry-run")
	if _, e := os.Stat(filepath.Join(dir, "profiles.vault")); !os.IsNotExist(e) {
		t.Fatal("dry run wrote a vault")
	}
	run(0, "socks5://u:private-value@127.0.0.1:8080#Example", "profiles", "import", "--stdin")
	run(2, "invalid-private-value", "profiles", "import", "--stdin")
	result := run(0, "", "profiles", "list")
	id := result.Data.([]any)[0].(map[string]any)["id"].(string)
	run(0, "", "profiles", "show", id)
	run(0, "", "profiles", "favorite", id)
	run(0, "", "profiles", "rename", id, "--name", "New label")
	run(0, "", "profiles", "tag", id, "--name", "Team")
	run(0, "", "profiles", "group", id, "--name", "Work")
	run(2, "", "profiles", "list", "--sort", "broken")
	if l := run(0, "", "profiles", "list", "--favorites", "--group", "Work", "--tag", "Team", "--search", "new", "--sort", "label"); len(l.Data.([]any)) != 1 {
		t.Fatal("filter mismatch")
	}
	copy := run(0, "", "profiles", "clone", id, "--name", "Second").Data.(map[string]any)["id"].(string)
	run(4, "", "profiles", "edit", copy, "--stdin")
	run(0, "https://host.invalid:443", "profiles", "edit", copy, "--stdin", "--format", "uri", "--yes")
	run(4, "", "profiles", "export", id, "--file", filepath.Join(tmp, "untouched"), "--encrypted")
	run(0, "", "profiles", "export", id, "--file", filepath.Join(tmp, "public"))
	run(2, "socks5://example.invalid:80\nhttp://example.invalid:88", "profiles", "add", "--stdin")
	run(0, "socks5://example.invalid:80", "profiles", "add", "--stdin", "--group", "Work", "--format", "uri")
	run(3, "", "profiles", "test", id, "--core", filepath.Join(tmp, "absent"))
	run(4, "", "profiles", "delete", id)
	run(0, "", "profiles", "delete", id, "--yes")
	run(2, "", "profiles", "show", id)
}

func TestTunnelApprovalFlags(t *testing.T) {
	for _, args := range []string{
		"connect abc --mode proxy --yes", "connect abc --mode proxy --plan id",
		"connect abc --mode tunnel --yes", "connect abc --mode tunnel --daemon --dry-run --yes",
		"connect abc --mode tunnel --daemon --dry-run --auto-reconnect",
		"connect abc --mode tunnel --daemon --core /bin/false",
		"connect abc --mode tunnel --daemon --auth-file cred",
		"connect abc --mode tunnel --daemon --portable --data-dir /tmp",
		"connect abc --mode tunnel --daemon --probe https://invalid.test/"} {
		if new(options).parse(strings.Fields(args)) == nil {
			t.Errorf("accepted %s", args)
		}
	}
}

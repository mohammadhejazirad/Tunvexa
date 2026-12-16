// The service manager supplies a connected Unix seqpacket socket on stdin
// and a private working directory. This executable never elevates itself.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"golang.org/x/sys/unix"
	"tunvexa/internal/domain"
	"tunvexa/internal/network"
)

func confined() bool {
	if os.Getuid() == 0 || os.Getuid() != os.Geteuid() || os.Getgid() != os.Getegid() {
		return false
	}
	status, err := os.ReadFile("/proc/thread-self/status")
	if err != nil {
		return false
	}
	for _, field := range []string{"CapInh", "CapPrm", "CapEff", "CapBnd", "CapAmb"} {
		want := fmt.Sprintf("\n%s:\t%016x\n", field, 1<<unix.CAP_NET_ADMIN)
		if !strings.Contains(string(status), want) {
			return false
		}
	}
	return strings.Contains(string(status), "\nNoNewPrivs:\t1\n")
}

func run() int {
	mode := ""
	if len(os.Args) == 2 {
		mode = os.Args[1]
	}
	if (len(os.Args) != 1 && mode != "--recovery-only" && mode != "--system-recovery" && mode != "--approved-tunnel") || !confined() ||
		unix.Setrlimit(unix.RLIMIT_CORE, &unix.Rlimit{}) != nil ||
		unix.Prctl(unix.PR_SET_DUMPABLE, 0, 0, 0, 0) != nil {
		fmt.Fprintln(os.Stderr, "Network service requires an isolated account, only CAP_NET_ADMIN and NoNewPrivileges.")
		return domain.Permission
	}
	os.Clearenv()
	unix.Umask(0077)
	ctx, stop := signal.NotifyContext(context.Background(), unix.SIGTERM, unix.SIGINT)
	defer stop()
	dir, err := os.Getwd()
	if err == nil {
		err = network.ServeGuard(ctx, dir, os.Stdin, mode)
	}
	if err != nil {
		f := domain.Public(err)
		fmt.Fprintln(os.Stderr, f.Message)
		return f.Code
	}
	return 0
}

func main() { os.Exit(run()) }

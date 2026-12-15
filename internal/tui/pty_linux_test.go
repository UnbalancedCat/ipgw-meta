package tui_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"testing"
	"time"

	"github.com/creack/pty"
	"golang.org/x/sys/unix"

	ipgw "github.com/UnbalancedCat/ipgw-meta"
	"github.com/UnbalancedCat/ipgw-meta/internal/app"
	"github.com/UnbalancedCat/ipgw-meta/internal/cli"
	"github.com/UnbalancedCat/ipgw-meta/internal/config"
	"github.com/UnbalancedCat/ipgw-meta/internal/tui"
)

// A missing method fails the child process. A smoke test must never authenticate.
type offlineGateway struct{ cli.Gateway }

func (offlineGateway) Status(context.Context, app.RequestOptions) (ipgw.Status, error) {
	return ipgw.Status{Network: ipgw.NetworkReachable, Session: ipgw.SessionOffline, ObservedAt: time.Now()}, nil
}

func (offlineGateway) ListInterfaces(context.Context) ([]ipgw.Interface, error) {
	return nil, nil
}

// Use a separate session with its own controlling terminal for real SIGWINCH,
// raw keyboard input and SIGTERM, without touching the test runner's terminal.
func TestConsolePTY(t *testing.T) {
	if os.Getenv("IPGW_TEST_PTY_CHILD") == "1" {
		ctx, stop := signal.NotifyContext(t.Context(), os.Interrupt, syscall.SIGTERM)
		code := cli.Execute(ctx, cli.Options{
			Mode: cli.ModeMeta, Args: []string{"tui"}, ResolvePaths: config.DefaultPaths,
			NewGateway: func(config.Paths) cli.Gateway { return offlineGateway{} },
			RunTUI:     tui.Run,
			Input:      os.Stdin, Out: os.Stdout, Err: os.Stderr, IsTTY: cli.IsSafeTerminal(os.Stdin, os.Stderr),
		})
		stop()
		os.Exit(code)
	}
	for _, tc := range []struct {
		name string
		key  string
		want int
	}{
		{"quit", "q", 0},
		{"interrupt", "\x03", 130},
		{"terminate", "", 130},
	} {
		t.Run(tc.name, func(t *testing.T) {
			master, slave, err := pty.Open()
			if err != nil {
				t.Fatal(err)
			}
			defer master.Close()
			defer slave.Close()
			termios := func() unix.Termios {
				t.Helper()
				state, err := unix.IoctlGetTermios(int(slave.Fd()), unix.TCGETS)
				if err != nil {
					t.Fatal(err)
				}
				return *state
			}
			resize := func(cols, rows uint16) {
				t.Helper()
				if err := pty.Setsize(master, &pty.Winsize{Cols: cols, Rows: rows}); err != nil {
					t.Fatal(err)
				}
			}
			resize(80, 24)
			before := termios()
			var stdout bytes.Buffer
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestConsolePTY$")
			cmd.Env = []string{"IPGW_TEST_PTY_CHILD=1", "HOME=" + t.TempDir(), "TERM=xterm-256color", "NO_COLOR=1"}
			cmd.Stdin, cmd.Stderr, cmd.Stdout = slave, slave, &stdout
			cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() {
				cancel()
				if cmd.ProcessState == nil {
					_ = cmd.Wait()
				}
			}()
			write := func(key string) {
				t.Helper()
				if _, err := master.WriteString(key); err != nil {
					t.Fatal(err)
				}
			}
			expect := func(text string) {
				t.Helper()
				var seen bytes.Buffer
				fds := []unix.PollFd{{Fd: int32(master.Fd()), Events: unix.POLLIN}}
				var buf [4096]byte
				for !bytes.Contains(seen.Bytes(), []byte(text)) {
					if n, err := unix.Poll(fds, 4000); errors.Is(err, unix.EINTR) {
						continue
					} else if n < 1 || ctx.Err() != nil {
						t.Fatalf("waiting for %q after %d PTY bytes: %v", text, seen.Len(), err)
					}
					n, err := master.Read(buf[:])
					if err != nil {
						t.Fatal(err)
					}
					seen.Write(buf[:n])
				}
			}
			expect("SESSION")
			if termios().Lflag&(unix.ICANON|unix.ECHO) != 0 {
				t.Fatal("console did not enter raw input mode")
			}
			if tc.name == "quit" {
				write("2")
				expect("ACCOUNTS")
				resize(35, 10)
				expect("Resize")
				resize(80, 24)
				expect("ACCOUNTS")
			}
			if tc.key != "" {
				write(tc.key)
			} else if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
				t.Fatal(err)
			}
			expect("\x1b[?1049l")
			err = cmd.Wait()
			if cmd.ProcessState.ExitCode() != tc.want || stdout.Len() != 0 || termios() != before {
				t.Fatalf("exit=%d want=%d stdout bytes=%d restored=%t: %v", cmd.ProcessState.ExitCode(), tc.want, stdout.Len(), termios() == before, err)
			}
		})
	}
}

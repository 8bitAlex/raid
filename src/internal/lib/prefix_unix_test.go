//go:build unix

package lib

import (
	"io"
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

func TestExecPrintPreservesNonblockingPipe(t *testing.T) {
	t.Setenv(noColorEnvVar, "")
	for _, tt := range []struct {
		name                 string
		concurrent, noPrefix bool
	}{
		{"sequential", false, false},
		{"concurrent without prefix", true, true},
		{"concurrent with prefix enabled", true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			defer w.Close()
			defer SetCommandOutput(w, io.Discard)()
			defer SetPrefixDisabledForTest(tt.noPrefix)()

			// Inspect flags on an empty pipe instead of timing a blocked write.
			conn, err := w.SyscallConn()
			if err != nil {
				t.Fatal(err)
			}
			flags := func() int {
				t.Helper()
				var value int
				var err error
				if controlErr := conn.Control(func(fd uintptr) {
					value, err = unix.FcntlInt(fd, unix.F_GETFL, 0)
				}); controlErr != nil {
					t.Fatal(controlErr)
				}
				if err != nil {
					t.Fatal(err)
				}
				return value
			}
			if flags()&unix.O_NONBLOCK == 0 {
				t.Fatal("expected a nonblocking pipe")
			}
			if err := ExecuteTask(Task{Type: Print, Message: "hi", Color: "green", Concurrent: tt.concurrent}); err != nil {
				t.Fatal(err)
			}
			if flags()&unix.O_NONBLOCK == 0 {
				t.Error("Print cleared O_NONBLOCK on the output pipe")
			}
		})
	}
}

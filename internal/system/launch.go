package system

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"

	"chameth.com/x/desktop"
)

const journalSocket = "/run/systemd/journal/stdout"

// Launch starts a program detached, as [desktop.Launch] does. Where journald
// is running, the program's stdout and stderr are connected straight to the
// journal under its name, so they stay usable after glauncher exits.
func Launch(name string, args []string) error {
	ident := strings.ReplaceAll(filepath.Base(name), "\n", " ")
	var opts []desktop.LaunchOption
	for _, s := range []struct {
		priority int
		option   func(w io.Writer) desktop.LaunchOption
	}{
		{6, desktop.WithStdout},
		{3, desktop.WithStderr},
	} {
		f, err := journalStream(journalSocket, ident, s.priority)
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				log.Printf("not sending %s output to the journal: %v", ident, err)
			}
			continue
		}
		defer f.Close()
		opts = append(opts, s.option(f))
	}
	return desktop.Launch(name, args, opts...)
}

// journalStream connects to journald's stream socket and returns the
// connection as a file a child process can inherit. Lines written to it are
// logged with the given identifier and syslog priority.
func journalStream(socket, ident string, priority int) (*os.File, error) {
	conn, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: socket, Net: "unix"})
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	// Identifier, unit ID, priority, level prefix, and forwarding to syslog,
	// kmsg and the console.
	if _, err := fmt.Fprintf(conn, "%s\n\n%d\n0\n0\n0\n0\n", ident, priority); err != nil {
		return nil, err
	}
	if err := conn.CloseRead(); err != nil {
		return nil, err
	}
	return conn.File()
}

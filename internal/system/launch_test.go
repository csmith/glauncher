package system

import (
	"io"
	"io/fs"
	"net"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJournalStream(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "stdout")
	l, err := new(net.ListenConfig).Listen(t.Context(), "unix", socket)
	require.NoError(t, err)
	defer l.Close()

	f, err := journalStream(socket, "agent", 3)
	require.NoError(t, err)

	conn, err := l.Accept()
	require.NoError(t, err)
	defer conn.Close()

	_, err = io.WriteString(f, "panic: oops\n")
	require.NoError(t, err)
	require.NoError(t, f.Close())

	got, err := io.ReadAll(conn)
	require.NoError(t, err)
	assert.Equal(t, "agent\n\n3\n0\n0\n0\n0\npanic: oops\n", string(got))
}

func TestJournalStreamWithoutJournal(t *testing.T) {
	_, err := journalStream(filepath.Join(t.TempDir(), "stdout"), "agent", 6)
	assert.ErrorIs(t, err, fs.ErrNotExist)
}

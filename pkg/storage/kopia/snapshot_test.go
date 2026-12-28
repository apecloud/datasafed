package kopia

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/kopia/kopia/repo"
	"github.com/stretchr/testify/require"

	"github.com/apecloud/datasafed/pkg/storage/rclone"
)

func TestStreamingSnapshotRoundTrip(t *testing.T) {
	ctx := t.Context()
	t.Setenv("TMPDIR", t.TempDir())
	backend, err := rclone.New(ctx, map[string]string{"type": "local", "root": t.TempDir()}, "")
	require.NoError(t, err)
	previous := GetUnderlyingStorage()
	SetUnderlyingStorage(backend)
	t.Cleanup(func() { SetUnderlyingStorage(previous) })

	rep, err := getInitedRepository(ctx, "snapshots", "test-password", "")
	require.NoError(t, err)
	defer func() { require.NoError(t, rep.Close(ctx)) }()

	// Repeated uploads from the same source must restore the latest data.
	for _, content := range []string{"first backup", "updated backup"} {
		var id string
		err := repo.WriteSession(ctx, rep, repo.WriteSessionOptions{Purpose: "test upload"},
			func(ctx context.Context, w repo.RepositoryWriter) error {
				manifest, err := snapshotSingleFile(ctx, "data", bytes.NewBufferString(content), w, nil)
				if err != nil {
					return err
				}
				id = string(manifest.ID)
				return nil
			})
		require.NoError(t, err)
		r, err := dumpSingleFile(ctx, rep, id, "data", 0, -1)
		require.NoError(t, err)
		got, err := io.ReadAll(r)
		require.NoError(t, r.Close())
		require.NoError(t, err)
		require.Equal(t, content, string(got))
	}
}

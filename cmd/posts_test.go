package main

import (
	"context"
	"errors"
	"testing"

	"github.com/acidsailor/sponsrdownloader/internal/manager"
	"github.com/acidsailor/sponsrdownloader/pkg/sponsr"
	"github.com/stretchr/testify/require"
)

func TestDownloadPosts(t *testing.T) {
	broken := errors.New("missing iframe")
	expired := errors.Join(manager.ErrManager, manager.ErrSessionExpired)
	for _, tc := range []struct {
		name  string
		first error
		calls int
	}{
		{"continue after post failure", broken, 3},
		{"stop after session failure", expired, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			err := downloadPosts(t.Context(), make([]sponsr.Post, 3), 1,
				func(context.Context, *sponsr.Post) error {
					calls++
					if calls == 1 {
						return tc.first
					}
					return nil
				})
			require.ErrorIs(t, err, tc.first)
			require.Equal(t, tc.calls, calls)
		})
	}
}

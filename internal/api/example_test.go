package api_test

import (
	"context"
	"io"
	"log/slog"

	"github.com/sorotrail/sorovista/internal/api"
	"github.com/sorotrail/sorovista/internal/source"
)

// fakeEventSource is a minimal source.EventSource implementation for the example.
type fakeEventSource struct{}

func (f *fakeEventSource) Events(ctx context.Context, after *uint64) (<-chan source.Event, <-chan error) {
	ch := make(chan source.Event)
	errCh := make(chan error)
	return ch, errCh
}

func (f *fakeEventSource) ContractStats(ctx context.Context, contractID string) (source.ContractStats, error) {
	return source.ContractStats{}, nil
}

func ExampleNew() {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	src := &fakeEventSource{}

	srv := api.New(src, log)

	if srv != nil {
		print("API server created successfully\n")
	}

	// Output:
	// API server created successfully
}

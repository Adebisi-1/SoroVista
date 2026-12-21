package api_test

import (
	"io"
	"log/slog"

	"github.com/sorotrail/sorovista/internal/api"
	"github.com/sorotrail/sorovista/internal/source"
)

// fakeEventSource is a minimal source.EventSource implementation for the example.
type fakeEventSource struct {
	source.EventSource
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

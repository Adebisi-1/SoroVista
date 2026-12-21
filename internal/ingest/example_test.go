package ingest_test

import (
	"io"
	"log/slog"
	"time"

	"github.com/sorotrail/sorovista/internal/decode"
	"github.com/sorotrail/sorovista/internal/ingest"
	"github.com/sorotrail/sorovista/internal/rpc"
	"github.com/sorotrail/sorovista/internal/store"
)

func ExampleNew() {
	var client rpc.Client
	var st store.Store
	var dec decode.Decoder
	opts := ingest.Options{
		PollInterval: 10 * time.Second,
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	ingester := ingest.New(client, st, dec, opts, log)
	_ = ingester
}

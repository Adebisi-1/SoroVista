package source

import (
	"fmt"
	"time"
)

func ExampleBucketQuery() {
	query := BucketQuery{
		ContractID: "CABC123",
		From:       time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC),
		To:         time.Date(2025, time.January, 1, 1, 0, 0, 0, time.UTC),
		Interval:   15 * time.Minute,
	}

	fmt.Printf("Count events for %s every %s.\n", query.ContractID, FormatBucketInterval(query.Interval))
	// Output: Count events for CABC123 every 15m.
}

func ExampleBucketSeries() {
	series := BucketSeries{
		Interval:    "15m",
		TotalEvents: 3,
		Buckets: []EventBucket{
			{Count: 2},
			{Count: 1},
		},
	}

	fmt.Printf("%d events across %d buckets.\n", series.TotalEvents, len(series.Buckets))
	// Output: 3 events across 2 buckets.
}

func ExampleStatus() {
	status := Status{
		Mode:    "rpc",
		Healthy: true,
		State:   StateOK,
	}

	fmt.Printf("Source is %s (%s).\n", status.State, status.Mode)
	// Output: Source is ok (rpc).
}

func ExampleStats() {
	stats := Stats{
		TotalEvents:   42,
		ContractCount: 3,
		FirstLedger:   100,
		LastLedger:    200,
	}

	fmt.Printf("%d events across %d contracts.\n", stats.TotalEvents, stats.ContractCount)
	// Output: 42 events across 3 contracts.
}

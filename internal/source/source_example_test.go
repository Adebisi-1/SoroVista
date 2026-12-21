package source

import (
	"fmt"
	"time"
)

func ExampleNormalizeLimit() {
	fmt.Println("default:", NormalizeLimit(0))
	fmt.Println("negative:", NormalizeLimit(-10))
	fmt.Println("valid:", NormalizeLimit(25))
	fmt.Println("clamped:", NormalizeLimit(500))
	// Output:
	// default: 50
	// negative: 50
	// valid: 25
	// clamped: 200
}

func ExampleFormatBucketInterval() {
	fmt.Println(FormatBucketInterval(0))
	fmt.Println(FormatBucketInterval(30 * time.Second))
	fmt.Println(FormatBucketInterval(15 * time.Minute))
	fmt.Println(FormatBucketInterval(2 * time.Hour))
	fmt.Println(FormatBucketInterval(1500 * time.Millisecond))
	// Output:
	// 0s
	// 30s
	// 15m
	// 2h
	// 1.5s
}

func ExampleBuildEmptyBuckets() {
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(50 * time.Minute)

	buckets := BuildEmptyBuckets(from, to, 20*time.Minute)
	for _, b := range buckets {
		fmt.Printf("%s-%s: %d\n", b.Start.Format("15:04"), b.End.Format("15:04"), b.Count)
	}
	// Output:
	// 00:00-00:20: 0
	// 00:20-00:40: 0
	// 00:40-00:50: 0
}

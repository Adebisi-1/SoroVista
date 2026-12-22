package reqid_test

import (
	"context"
	"fmt"

	"github.com/sorotrail/sorovista/internal/reqid"
)

func ExampleFrom() {
	ctx := reqid.New(context.Background(), "test-req-123")
	id, ok := reqid.From(ctx)
	fmt.Printf("ID: %s, OK: %t\n", id, ok)
	// Output:
	// ID: test-req-123, OK: true
}

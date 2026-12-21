package reqid_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/sorotrail/sorovista/internal/reqid"
)

func ExampleFrom() {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-ID", "example-request-123")

	id := reqid.From(req)
	fmt.Println(id)

	// Output:
	// example-request-123
}

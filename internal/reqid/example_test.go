package reqid_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/sorotrail/sorovista/internal/reqid"
)

func ExampleFrom() {
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	id := reqid.From(req)
	fmt.Println(len(id) > 0)

	// Output:
	// true
}

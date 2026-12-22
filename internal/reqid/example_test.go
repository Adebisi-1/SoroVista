package reqid_test

import (
	"fmt"
	"net/http"

	"github.com/sorotrail/sorovista/internal/reqid"
)

func ExampleFrom() {
	req, _ := http.NewRequest("GET", "/", nil)
	req.Header.Set(reqid.Header, "test-req-id")

	var id string
	handler := reqid.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id = reqid.From(r)
	}))
	handler.ServeHTTP(nil, req)

	fmt.Println(id)
	// Output:
	// test-req-id
}

package api_test

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"

	"github.com/sorotrail/sorovista/internal/api"
	"github.com/sorotrail/sorovista/internal/source"
)

// exampleSource stands in for a real event source. /version never reads from
// the source, so the embedded interface can stay nil.
type exampleSource struct{ source.EventSource }

func ExampleServer() {
	srv := api.New(exampleSource{}, slog.New(slog.DiscardHandler))

	req := httptest.NewRequest(http.MethodGet, "/version", http.NoBody)
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)

	fmt.Println(rec.Code)
	fmt.Print(rec.Body.String())
	// Output:
	// 200
	// {"version":"dev","commit":"none","build_date":"unknown"}
}

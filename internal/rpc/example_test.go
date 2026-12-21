package rpc

import (
	"encoding/json"
	"fmt"
)

// A filter matches events of one type from a set of contracts. It is sent to
// the node as the JSON below.
func ExampleEventFilter() {
	filter := EventFilter{
		Type:        "contract",
		ContractIDs: []string{"CDLZFC3SYJYDZT7K67VZ75HPJVIEUVNIXF47ZG2FB2RMQQVU2HHGCYSC"},
	}

	out, _ := json.Marshal(filter)
	fmt.Println(string(out))
	// Output:
	// {"type":"contract","contractIds":["CDLZFC3SYJYDZT7K67VZ75HPJVIEUVNIXF47ZG2FB2RMQQVU2HHGCYSC"]}
}

// Pagination asks for one page of 50 events. After the first page, pass the
// cursor the node returned and leave StartLedger unset on the request.
func ExamplePagination() {
	page := Pagination{Cursor: "0004303916032008192-0000000001", Limit: 50}

	out, _ := json.Marshal(page)
	fmt.Println(string(out))
	// Output:
	// {"cursor":"0004303916032008192-0000000001","limit":50}
}

// A request that resumes from a cursor carries the filters and the page, and
// no StartLedger, because the node rejects both together.
func ExampleGetEventsRequest() {
	req := GetEventsRequest{
		Filters: []EventFilter{{
			Type:        "contract",
			ContractIDs: []string{"CDLZFC3SYJYDZT7K67VZ75HPJVIEUVNIXF47ZG2FB2RMQQVU2HHGCYSC"},
		}},
		Pagination: &Pagination{Cursor: "0004303916032008192-0000000001", Limit: DefaultEventsLimit},
	}

	out, _ := json.Marshal(req)
	fmt.Println(string(out))
	// Output:
	// {"filters":[{"type":"contract","contractIds":["CDLZFC3SYJYDZT7K67VZ75HPJVIEUVNIXF47ZG2FB2RMQQVU2HHGCYSC"]}],"pagination":{"cursor":"0004303916032008192-0000000001","limit":100}}
}

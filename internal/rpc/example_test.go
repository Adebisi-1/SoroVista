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

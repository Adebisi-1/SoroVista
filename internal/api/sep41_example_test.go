package api

import (
	"encoding/json"
	"fmt"

	"github.com/sorotrail/sorovista/internal/source"
)

func ExampleTokenInfo() {
	// A SEP-41 transfer event: topics are the event name, the sender
	// and the recipient; the value is the i128 amount.
	info := DetectTokenEvent(source.Event{
		Topics: json.RawMessage(`[
			{"symbol": "transfer"},
			{"address": "GA...SENDER"},
			{"address": "GA...RECIPIENT"}]`),
		Value: json.RawMessage(`{"i128": "1000000"}`),
	})

	fmt.Printf("%s: %s sent %s to %s\n", info.Event, info.From, info.Amount, info.To)

	// Output:
	// transfer: GA...SENDER sent 1000000 to GA...RECIPIENT
}

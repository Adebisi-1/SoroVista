package decode_test

import (
	"encoding/json"
	"fmt"

	"github.com/sorotrail/sorovista/internal/decode"
)

// ExampleDecoder decodes through the interface, so any implementation could
// stand in for the default one, and renders each result for display.
func ExampleDecoder() {
	var d decode.Decoder = decode.NewXDRDecoder()

	for _, payload := range []string{
		"AAAADwAAAAh0cmFuc2Zlcg==",     // symbol
		"AAAACgAAAAAAAAAAAAAAAAAAA+g=", // i128
	} {
		raw, err := d.DecodeScVal(payload)
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		fmt.Printf("%s renders as %s\n", raw, decode.Render(raw))
	}
	// Output:
	// {"symbol":"transfer"} renders as transfer
	// {"i128":"1000"} renders as 1000
}

// ExampleRawEvent extracts topics and value from an event whose topics are
// base64 XDR and whose value the node already decoded. Node-decoded JSON
// takes precedence; everything else goes through the Decoder.
func ExampleRawEvent() {
	event := decode.RawEvent{
		Topic:     []string{"AAAADwAAAAh0cmFuc2Zlcg=="},
		ValueJSON: json.RawMessage(`{"i128":"1000"}`),
	}

	topics, value, err := decode.TopicsValue(decode.NewXDRDecoder(), event)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println("topics:", string(topics))
	fmt.Println("value:", string(value))
	// Output:
	// topics: [{"symbol":"transfer"}]
	// value: {"i128":"1000"}
}

// ExampleXDRDecoder decodes one base64 XDR ScVal into the single-key JSON
// shape the RPC emits. The i128 becomes a decimal string, so no precision is
// lost passing through JSON.
func ExampleXDRDecoder() {
	raw, err := decode.NewXDRDecoder().DecodeScVal("AAAACgAAAAAAAAAAAAAAAAAAA+g=")
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(string(raw))
	// Output:
	// {"i128":"1000"}
}

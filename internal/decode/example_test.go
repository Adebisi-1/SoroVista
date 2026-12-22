package decode_test

import (
	"encoding/json"
	"fmt"

	"github.com/sorotrail/sorovista/internal/decode"
	"github.com/stellar/go-stellar-sdk/xdr"
)

func ExampleShorten() {
	got := decode.Shorten("Hello, World!", 5)
	fmt.Println(got)
	// Output:
	// Hello…orld!
}
func ExampleNewXDRDecoder() {
	dec := decode.NewXDRDecoder()

	var sym xdr.ScSymbol = "transfer"
	sc := xdr.ScVal{
		Type: xdr.ScValTypeScvSymbol,
		Sym:  &sym,
	}
	base64XDR, err := xdr.MarshalBase64(sc)
	if err != nil {
		fmt.Println("err:", err)
		return
	}

	got, err := dec.DecodeScVal(base64XDR)
	if err != nil {
		fmt.Println("err:", err)
		return
	}

	fmt.Println(string(got))
	// Output:
	// {"symbol":"transfer"}
}

func ExampleRenderTopics() {
	raw := json.RawMessage(`[{"symbol":"transfer"},{"address":"GABC"}]`)
	topics := decode.RenderTopics(raw)
	fmt.Println(topics)
	// Output:
	// [transfer GABC]
}

package decode_test

import (
	"encoding/json"
	"fmt"

	"github.com/sorotrail/sorovista/internal/decode"
	"github.com/stellar/go-stellar-sdk/xdr"
)

func ExampleShorten() {
	// Shorten abbreviates a long identifier for table display,
	// keeping the specified number of runes from each end.
	id := "CDLZFC3SYJYDZT7K67VZ75HPJVIEUVNIXF47ZG2FB2RMQQVU2HHGCYSC"
	short := decode.Shorten(id, 6)
	fmt.Println(short)

	// Output:
	// CDLZFC…HGCYSC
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

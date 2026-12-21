package decode_test

import (
	"fmt"

	"github.com/stellar/go-stellar-sdk/xdr"
	"github.com/sorotrail/sorovista/internal/decode"
)

func ExampleNewXDRDecoder() {
	dec := decode.NewXDRDecoder()

	sym := xdr.ScSymbol("transfer")
	sc := xdr.ScVal{Type: xdr.ScValTypeScvSymbol, Sym: &sym}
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

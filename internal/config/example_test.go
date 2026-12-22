package config_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/config"
	"github.com/sorotrail/sorovista/internal/rpc"
)

func ExampleNetworkByName() {
	if net := config.NetworkByName("testnet"); net != nil {
		fmt.Println(net.Name)
	}
	// Output:
	// testnet
}

func ExampleVerifyPassphrase() {
	err := config.VerifyPassphrase(rpc.PassphraseTestnet, rpc.PassphraseTestnet)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("passphrases match")

	// Output:
	// passphrases match
}

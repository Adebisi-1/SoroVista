package config_test

import (
	"fmt"
	"os"

	"github.com/sorotrail/sorovista/internal/config"
)


func ExampleNetworkByName() {
	env := func(key string) string {
		switch key {
		case "NETWORK":
			return "testnet"
		default:
			return ""
		}
	}

	net, err := config.NetworkByName(env)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(net.Name)
	// Output:
	// testnet
}
func ExampleParseNetwork() {
	os.Setenv("NETWORK", "testnet")
	defer os.Unsetenv("NETWORK")

	net, err := config.ParseNetwork(os.Getenv)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(net.Name)
	fmt.Println(net.RPCURL)
	// Output:
	// testnet
	// https://soroban-testnet.stellar.org
}

package config_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/config"
)

func ExampleNetworkByName() {
	net := config.NetworkByName("testnet")
	if net != nil {
		fmt.Println(net.Name)
	}
	// Output:
	// testnet
}

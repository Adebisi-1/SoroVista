package config_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/config"
)

func ExampleNetworkByName() {
	if net := config.NetworkByName("testnet"); net != nil {
		fmt.Println(net.Name)
	}
	// Output:
	// testnet
}

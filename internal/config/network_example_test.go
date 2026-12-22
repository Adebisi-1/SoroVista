package config_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/config"
)

func ExampleParseNetwork() {
	net, err := config.ParseNetwork("mainnet")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(net)
	// Output:
	// mainnet
}

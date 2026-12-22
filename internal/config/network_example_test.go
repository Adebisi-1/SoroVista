package config_test

import (
	"fmt"
	"github.com/sorotrail/sorovista/internal/config"
)

func ExampleParseNetwork() {
	netConfig, err := config.ParseNetwork("tcp://127.0.0.1:8080")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println(netConfig.Network)
	fmt.Println(netConfig.Address)
	// Output:
	// tcp
	// 127.0.0.1:8080
}

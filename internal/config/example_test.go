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

func ExampleLoad() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("error: %v\n", err)
		return
	}

	// Verify configuration loaded successfully
	fmt.Println(cfg.HTTPAddr != "")
	// Output:
	// true
}

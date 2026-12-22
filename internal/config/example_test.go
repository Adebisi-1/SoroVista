package config_test

import (
	"fmt"
	"os"

	"github.com/sorotrail/sorovista/internal/config"
)

func ExampleLoad() {
	_ = os.Setenv("SOURCE_MODE", "sorotrail")
	_ = os.Setenv("SOROTRAIL_URL", "http://localhost:8080")

	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("error: %v\n", err)
		return
	}

	fmt.Println(cfg.SourceMode)
	fmt.Println(cfg.SoroTrailURL)

	// Output:
	// sorotrail
	// http://localhost:8080
}

func ExampleNetworkByName() {
	if net := config.NetworkByName("testnet"); net != nil {
		fmt.Println(net.Name)
	}
	// Output:
	// testnet
}

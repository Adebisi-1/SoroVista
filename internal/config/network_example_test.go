package config_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/config"
)

func ExampleParseNetwork() {
	netType, addr, err := config.ParseNetwork("tcp://127.0.0.1:8080")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Network: %s, Address: %s\n", netType, addr)
	// Output:
	// Network: tcp, Address: 127.0.0.1:8080
}

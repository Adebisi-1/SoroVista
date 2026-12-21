package config_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/config"
)

func ExampleNetworkByName() {
	net, err := config.NetworkByName("PUBLIC")
	if err == nil {
		fmt.Println(net.Name)
	}
	// Output:
	// PUBLIC
}

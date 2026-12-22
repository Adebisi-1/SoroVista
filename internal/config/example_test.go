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

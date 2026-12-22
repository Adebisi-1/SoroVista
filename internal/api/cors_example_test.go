package api

import "fmt"

func ExampleCORSConfig() {
	cfg := CORSConfig{Origins: []string{"https://app.example.com"}}

	fmt.Println(cfg.Allowed("https://app.example.com"))
	fmt.Println(cfg.Allowed("https://evil.example.com"))
	fmt.Println(cfg.Allowed(""))

	// Output:
	// true
	// false
	// false
}

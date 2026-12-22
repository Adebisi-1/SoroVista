package reqid_test

import (
	"fmt"
	"regexp"

	"github.com/sorotrail/sorovista/internal/reqid"
)

func ExampleNew() {
	id := reqid.New()

	// Verify the ID is a 16-character hex string.
	matched, _ := regexp.MatchString(`^[0-9a-f]{16}$`, id)
	fmt.Println(matched)

	// Output:
	// true
}

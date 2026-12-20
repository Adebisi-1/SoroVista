package source

import (
	"fmt"
)

func ExampleEvent() {
	event := Event{
		ID:         "0000000042-0000000001",
		ContractID: "CABC",
		Ledger:     42,
		Type:       "contract",
	}

	fmt.Printf("%s event for contract %s in ledger %d.\n", event.Type, event.ContractID, event.Ledger)
	// Output: contract event for contract CABC in ledger 42.
}

func ExampleDependencyStatus() {
	dependency := DependencyStatus{
		Healthy: true,
		Status:  StateOK,
		Detail:  "reachable",
	}

	fmt.Printf("Healthy: %t; status: %s; detail: %s\n",
		dependency.Healthy, dependency.Status, dependency.Detail)
	// Output: Healthy: true; status: ok; detail: reachable
}

func ExampleDependencyState() {
	status := DependencyStatus{
		Healthy: false,
		Status:  StateDegraded,
		Detail:  "one check is failing",
	}

	fmt.Printf("Dependency is %s: %s.\n", status.Status, status.Detail)
	// Output: Dependency is degraded: one check is failing.
}

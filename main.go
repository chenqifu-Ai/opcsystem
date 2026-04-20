package main

import (
	"fmt"
	"github.com/openpc/system/src/kernel"
)

func main() {
	fmt.Println("🚀 OpenPC System Kernel v0.1 Alpha - Physical Boot")
	
	// Initialize Kernel: Buffer=100, StateHistory=1000
	k := kernel.NewKernel(100, 1000)
	k.Start()

	// Test Case 1: Deterministic PING
	fmt.Println("\n--- Test Case 1: Physical PING ---")
	respChan := k.Dispatch("req-001", "PING", nil)
	resp := <-respChan
	fmt.Printf("Result: Success=%v, Data=%v, Error=%v\n", resp.Success, resp.Data, resp.Error)

	// Test Case 2: Unknown Action (Error Path)
	fmt.Println("\n--- Test Case 2: Invalid Action ---")
	respChan2 := k.Dispatch("req-002", "UNKNOWN", nil)
	resp2 := <-respChan2
	fmt.Printf("Result: Success=%v, Data=%v, Error=%v\n", resp2.Success, resp2.Data, resp2.Error)

	fmt.Println("\n✅ Kernel Basic Functional Test Completed")
}

package main

import (
	"fmt"
	"strings"
	"github.com/openpc/system/src/kernel"
	"github.com/openpc/system/src/pure"
)

func main() {
	fmt.Println("🚀 OpenPC System - Pure Layer Integration Test")

	// 1. Initialize Pure Pipeline
	pipeline := pure.NewPurePipeline()
	pipeline.AddFilter(&pure.SyntaxFilter{})
	pipeline.AddFilter(&pure.SemanticFilter{AllowedActions: []string{"PING", "STATUS", "EXEC"}})
	pipeline.AddFilter(&pure.BoundaryFilter{Blacklist: []string{"/etc/passwd", "/root/.ssh"}})
	pipeline.AddFilter(&pure.ContextFilter{DeviceFingerprint: "OPC-NODE-001"})

	// 2. Initialize Kernel
	k := kernel.NewKernel(100, 1000)
	k.Start()

	tests := []struct {
		name  string
		input string
	}{
		{"✅ Valid Request", "  PING  "},
		{"❌ Syntax Error (Empty)", "   "},
		{"❌ Semantic Error (Forbidden Action)", "DELETE SYSTEM"},
		{"❌ Boundary Error (Path Violation)", "EXEC read /etc/passwd"},
	}

	for _, tc := range tests {
		fmt.Printf("\n--- Test: %s ---\n", tc.name)
		fmt.Printf("Input: [%s]\n", tc.input)

		// Step A: Purification
		cleaned, err := pipeline.Process(tc.input)
		if err != nil {
			fmt.Printf("Purification Failed: %v\n", err)
			continue
		}
		fmt.Printf("Purified: [%v]\n", cleaned)

		// Step B: Kernel Dispatch
		action := "UNKNOWN"
		s := cleaned.(string)
		if strings.Contains(strings.ToUpper(s), "PING") { 
			action = "PING" 
		}

		respChan := k.Dispatch("req-test", action, cleaned)
		resp := <-respChan
		fmt.Printf("Kernel Result: Success=%v, Data=%v\n", resp.Success, resp.Data)
	}

	fmt.Println("\n✅ Pure Layer Integration Test Completed")
}

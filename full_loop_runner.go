package main

import (
	"fmt"
	"github.com/openpc/system/src/executor"
	"github.com/openpc/system/src/kernel"
	"github.com/openpc/system/src/pure"
)

func main() {
	fmt.Println("🚀 OpenPC System - Full-Loop Physical Integration Test")

	// 1. Setup Components
	pipeline := pure.NewPurePipeline()
	pipeline.AddFilter(&pure.SyntaxFilter{})
	pipeline.AddFilter(&pure.SemanticFilter{AllowedActions: []string{"EXEC", "PING"}})
	pipeline.AddFilter(&pure.BoundaryFilter{Blacklist: []string{"/etc/passwd"}})
	pipeline.AddFilter(&pure.ContextFilter{DeviceFingerprint: "OPC-CORE-001"})

	k := kernel.NewKernel(100, 1000)
	k.Start()

	execEngine := executor.NewOpcExecutor("/tmp/opc-sandbox")

	// 2. Test Scenarios
	tests := []struct {
		name      string
		input     string
		command   string
		validator executor.PhysicalValidator
	}{
		{
			name:    "✅ Successful File Creation",
			input:   "EXEC create_file",
			command: "echo 'Hello OpenPC' > /tmp/opc_test.txt",
			validator: executor.FileExistsValidator("/tmp/opc_test.txt"),
		},
		{
			name:    "❌ Failed Execution (Bad Command)",
			input:   "EXEC bad_cmd",
			command: "ls /non_existent_directory",
			validator: executor.FileExistsValidator("/tmp/opc_test.txt"), // Should fail verification
		},
	}

	for _, tc := range tests {
		fmt.Printf("\n--- Test: %s ---\n", tc.name)
		
		// Step 1: Purification
		cleaned, err := pipeline.Process(tc.input)
		if err != nil {
			fmt.Printf("Purification Failed: %v\n", err)
			continue
		}
		fmt.Printf("Purified: [%v]\n", cleaned)

		// Step 2: Kernel Dispatch
		respChan := k.Dispatch("req-full", "EXEC", cleaned)
		<-respChan // Wait for dispatch
		fmt.Printf("Kernel Dispatch OK\n")

		// Step 3: Physical Execution & Verification
		result, verified := execEngine.VerifyAndLearn(tc.command, tc.validator)
		fmt.Printf("Physical Result: ExitCode=%d, Verified=%v, Duration=%v\n", result.ExitCode, verified, result.Duration)
	}

	fmt.Println("\n✅ Full-Loop Integration Test Completed")
}

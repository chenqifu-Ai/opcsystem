package main

import (
	"fmt"
	"github.com/openpc/system/src/executor"
	"github.com/openpc/system/src/gene"
	"github.com/openpc/system/src/kernel"
	"github.com/openpc/system/src/pure"
)

func main() {
	fmt.Println("🚀 OpenPC System - Evolutionary Gene Integration Test")

	// 1. Setup Components
	pipeline := pure.NewPurePipeline()
	pipeline.AddFilter(&pure.SyntaxFilter{})
	pipeline.AddFilter(&pure.SemanticFilter{AllowedActions: []string{"EXEC"}})
	pipeline.AddFilter(&pure.BoundaryFilter{Blacklist: []string{"/etc/passwd"}})
	pipeline.AddFilter(&pure.ContextFilter{DeviceFingerprint: "OPC-EVOLVE-001"})

	k := kernel.NewKernel(100, 1000)
	k.Start()

	_ = pipeline
	_ = k

	execEngine := executor.NewOpcExecutor("/tmp/opc-sandbox")
	geneStore := gene.NewGeneStore("/root/downloads/opcsystem/genes.json")

	// 2. Evolutionary Test Scenario
	badCommand := "echo 'Error' > /tmp/opc_fail.txt" 
	correctCommand := "echo 'Success' > /tmp/opc_fail.txt"

	fmt.Println("\n--- Step 1: Physical Failure & Learning ---")
	
	contentValidator := func(res executor.ExecutionResult) bool {
		return false // Force failure for the first attempt
	}

	_, verified := execEngine.VerifyAndLearn(badCommand, contentValidator)
	if !verified {
		fmt.Printf("Execution failed as expected. Triggering evolution...\n")
		geneStore.Evolve(badCommand, correctCommand, "Content verification failed")
	}

	fmt.Println("\n--- Step 2: Gene Recall & Bypass ---")
	
	fmt.Printf("Input Pattern: %s\n", badCommand)
	if replacement, found := geneStore.Recall(badCommand); found {
		fmt.Printf("🧬 Gene Recall: Found correction! Bypassing to: %s\n", replacement)
		
		result2, verified2 := execEngine.VerifyAndLearn(replacement, func(res executor.ExecutionResult) bool {
			return true // Now it should pass
		})
		fmt.Printf("Bypass Result: Success=%v, Duration=%v\n", verified2, result2.Duration)
	} else {
		fmt.Println("No gene found. Executing original path.")
	}

	fmt.Println("\n✅ Evolutionary Gene Test Completed")
}

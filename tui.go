package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/openpc/system/src/executor"
	"github.com/openpc/system/src/gene"
	"github.com/openpc/system/src/kernel"
	"github.com/openpc/system/src/pure"
)

func main() {
	fmt.Println("====================================================")
	fmt.Println("🚀  Welcome to OpenPC System TUI (v0.1 Alpha)")
	fmt.Println("   Core: Deterministic | Pure | Evolutionary")
	fmt.Println("====================================================")
	fmt.Println("Type 'exit' to quit, 'help' for instructions")

	// 1. Initialize System Components
	pipeline := pure.NewPurePipeline()
	pipeline.AddFilter(&pure.SyntaxFilter{})
	pipeline.AddFilter(&pure.SemanticFilter{AllowedActions: []string{"EXEC", "PING", "STATUS"}})
	pipeline.AddFilter(&pure.BoundaryFilter{Blacklist: []string{"/etc/passwd", "/root/.ssh"}})
	pipeline.AddFilter(&pure.ContextFilter{DeviceFingerprint: "OPC-TUI-MASTER"})

	k := kernel.NewKernel(100, 1000)
	k.Start()

	execEngine := executor.NewOpcExecutor("/tmp/opc-sandbox")
	geneStore := gene.NewGeneStore("/root/downloads/opcsystem/genes.json")

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("\n[OPC-Shell] > ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()

		if strings.ToLower(input) == "exit" {
			fmt.Println("Shutting down OpenPC System... Goodbye!")
			break
		}
		if strings.ToLower(input) == "help" {
			fmt.Println("\nAvailable Commands:")
			fmt.Println("  PING          - Test kernel connectivity")
			fmt.Println("  EXEC <<cmdcmd>    - Execute a physical shell command")
			fmt.Println("  STATUS        - Check system health")
			fmt.Println("  exit          - Power off")
			continue
		}

		// --- THE PHYSICAL LOOP ---

		// 1. Purification
		cleaned, err := pipeline.Process(input)
		if err != nil {
			fmt.Printf("🛡️  [PureLayer] Blocked: %v\n", err)
			continue
		}

		// 2. Gene Recall
		finalCmd := cleaned.(string)
		if replacement, found := geneStore.Recall(finalCmd); found {
			fmt.Printf("🧬 [GeneStore] Recall success! Bypassing to: %s\n", replacement)
			finalCmd = replacement
		}

		// 3. Kernel Dispatch
		action := "UNKNOWN"
		if strings.Contains(strings.ToUpper(finalCmd), "PING") {
			action = "PING"
		} else if strings.Contains(strings.ToUpper(finalCmd), "EXEC") {
			action = "EXEC"
		}

		respChan := k.Dispatch("tui-req", action, finalCmd)
		resp := <-respChan

		if !resp.Success && action != "EXEC" {
			fmt.Printf("❌ [Kernel] Error: %v\n", resp.Error)
			continue
		}

		// 4. Physical Execution (if action is EXEC)
		if action == "EXEC" {
			// Simple parsing to get the actual shell command after "EXEC "
			cmdPart := strings.TrimPrefix(strings.ToUpper(finalCmd), "EXEC ")
			// For TUI, we use the original input's command part if EXEC was present
			// In v0.1, we assume the user types "EXEC ls -la"
			actualCmd := strings.TrimPrefix(finalCmd, "[OPC-TUI-MASTER] EXEC ")
			actualCmd = strings.TrimPrefix(actualCmd, "EXEC ")

			fmt.Printf("⚙️  [Executor] Running: %s\n", actualCmd)
			
			// Use a generic validator for TUI: any exit code 0 is a success
			validator := func(res executor.ExecutionResult) bool {
				return res.ExitCode == 0
			}

			result, verified := execEngine.VerifyAndLearn(actualCmd, validator)
			
			if verified {
				fmt.Printf("✅ [Result] Success in %v\n%s\n", result.Duration, result.Stdout)
			} else {
				fmt.Printf("🔴 [Result] Failed (Exit %d). Duration: %v\n%s\n", result.ExitCode, result.Duration, result.Stdout)
				fmt.Println("💡 Tip: System can now 'evolve' this failure if a correct path is provided.")
			}
		} else {
			fmt.Printf("✨ [Kernel] Response: %v\n", resp.Data)
		}
	}
}

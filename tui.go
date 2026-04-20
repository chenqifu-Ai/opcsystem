package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Request matches the Gateway API schema
type Request struct {
	ID      string `json:"id"`
	Command string `json:"command"`
}

// Response matches the Gateway API schema
type Response struct {
	ID        string      `json:"id"`
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
	Duration  string      `json:"duration,omitempty"`
	Verified  bool        `json:"verified"`
}

func main() {
	fmt.Println("====================================================")
	fmt.Println("🚀  OpenPC System TUI (Remote Client Mode)")
	fmt.Println("   Connected to: http://localhost:8080")
	fmt.Println("====================================================")
	fmt.Println("Type 'exit' to quit, 'help' for instructions")

	gatewayURL := "http://localhost:8080/api/dispatch"
	scanner := bufio.NewScanner(os.Stdin)
	httpClient := &http.Client{Timeout: 30 * time.Second}

	for {
		fmt.Print("\n[OPC-Shell] > ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()

		if strings.ToLower(input) == "exit" {
			fmt.Println("Disconnecting from Gateway... Goodbye!")
			break
		}
		if strings.ToLower(input) == "help" {
			fmt.Println("\nAvailable Commands:")
			fmt.Println("  PING          - Test kernel connectivity")
			fmt.Println("  EXEC <<<cmdcmdcmd>    - Execute a physical shell command")
			fmt.Println("  STATUS        - Check system health")
			fmt.Println("  exit          - Power off")
			continue
		}

		// --- THE REMOTE PHYSICAL LOOP ---

		// 1. Package request
		reqID := fmt.Sprintf("tui-%d", time.Now().UnixNano())
		reqBody := Request{
			ID:      reqID,
			Command: input,
		}
		jsonData, _ := json.Marshal(reqBody)

		// 2. Dispatch to Gateway
		resp, err := httpClient.Post(gatewayURL, "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			fmt.Printf("🌐 [Connection Error]: %v\n", err)
			continue
		}

		// 3. Parse Response
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var systemResp Response
		if err := json.Unmarshal(body, &systemResp); err != nil {
			fmt.Printf("❌ [Protocol Error]: Failed to decode response: %v\n", err)
			continue
		}

		// 4. Display Result (Maintaining original TUI experience)
		if !systemResp.Success {
			fmt.Printf("🔴 [System Error]: %s\n", systemResp.Error)
			continue
		}

		// Logic to distinguish output style based on command
		if strings.Contains(strings.ToUpper(input), "EXEC") {
			fmt.Printf("✅ [Result] Verified: %v | Duration: %s\n%v\n", systemResp.Verified, systemResp.Duration, systemResp.Data)
		} else {
			fmt.Printf("✨ [Kernel] Response: %v\n", systemResp.Data)
		}
	}
}

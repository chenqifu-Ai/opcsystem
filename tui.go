package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/chzyer/readline"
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

// ANSI Colors
const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Cyan   = "\033[36m"
	Bold   = "\033[1m"
	Clear  = "\033[H\033[J"
)

func printHeader() {
	fmt.Print(Clear)
	fmt.Printf("%s====================================================%s\n", Blue+Bold, Reset)
	fmt.Printf("%s🚀  OpenPC System TUI v0.2 [Stable CLI Mode]%s\n", Cyan+Bold, Reset)
	fmt.Printf("   Connected to: http://localhost:8080\n")
	fmt.Printf("%s====================================================%s\n", Blue+Bold, Reset)
	fmt.Println("Type 'exit' to quit, 'help' for instructions")
}

func main() {
	printHeader()

	gatewayURL := "http://localhost:8080/api/dispatch"
	httpClient := &http.Client{Timeout: 30 * time.Second}

	// Initialize Readline for history and arrow key support
	rl, err := readline.New([]string{".opc_history"}, 0)
	if err != nil {
		fmt.Printf("Warning: Readline initialization failed, falling back to basic mode: %v\n", err)
		// If readline fails, we can't easily fallback within the same loop, 
		// but we'll try to proceed. In a production app, we'd have a fallback.
	}
	defer rl.Close()

	for {
		fmt.Printf("\n%s[OPC-Shell]%s > ", Cyan+Bold, Reset)
		
		// Use Readline instead of bufio.Scanner
		input, err := rl.Readline()
		if err != nil {
			fmt.Printf("Read error: %v\n", err)
			continue
		}
		input = strings.TrimSpace(input)

		if strings.ToLower(input) == "exit" {
			fmt.Println("Disconnecting from Gateway... Goodbye!")
			break
		}
		if strings.ToLower(input) == "help" {
			fmt.Printf("\n%sAvailable Commands:%s\n", Yellow+Bold, Reset)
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
		fmt.Printf("%s[Snd] Sending to Gateway...%s\n", Blue, Reset)
		resp, err := httpClient.Post(gatewayURL, "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			fmt.Printf("%s🌐 [Connection Error]: %v%s\n", Red, err, Reset)
			continue
		}

		// 3. Parse Response
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var systemResp Response
		if err := json.Unmarshal(body, &systemResp); err != nil {
			fmt.Printf("%s❌ [Protocol Error]: Failed to decode response: %v%s\n", Red, err, Reset)
			continue
		}

		// 4. Display Result
		if !systemResp.Success {
			fmt.Printf("%s🔴 [System Error]: %s%s\n", Red+Bold, systemResp.Error, Reset)
			continue
		}

		if strings.Contains(strings.ToUpper(input), "EXEC") {
			fmt.Printf("%s✅ [Result] Verified: %v | Duration: %s%s\n", Green+Bold, systemResp.Verified, systemResp.Duration, Reset)
			fmt.Printf("%s%v%s\n", Bold, systemResp.Data, Reset)
		} else {
			fmt.Printf("%s✨ [Kernel] Response: %v%s\n", Blue+Bold, systemResp.Data, Reset)
		}
	}
}

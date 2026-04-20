package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// API Models
type Request struct {
	ID      string `json:"id"`
	Command string `json:"command"`
}

type Response struct {
	ID        string      `json:"id"`
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
	Duration  string      `json:"duration,omitempty"`
	Verified  bool        `json:"verified"`
}

func main() {
	// 1. Initialize UI Framework
	app := tview.NewApplication()

	// 2. Layout Components
	// Status Bar (Top)
	statusBar := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter).
		SetText("🚀 OpenPC System TUI v0.2 [Remote Mode] | Status: Connected to :8080")

	// Log Area (Center)
	logView := tview.NewTextView().
		SetDynamicColors(true).
		SetRegions(true).
		SetChangedFunc(func() {
			app.Draw()
		})
	logView.SetBorder(true).SetTitle(" Physical Execution Log ")

	// Input Field (Bottom)
	inputField := tview.NewInputField().
		SetLabel(" [OPC-Shell] > ").
		SetFieldWidth(0)

	// Layout Setup
	flex := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(statusBar, 1, 0, false).
		AddItem(logView, 0, 1, false).
		AddItem(inputField, 1, 0, true)

	// 3. API Client Logic
	gatewayURL := "http://localhost:8080/api/dispatch"
	httpClient := &http.Client{Timeout: 30 * time.Second}

	// Handle Input Submission
	inputField.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			input := inputField.GetText()
			if input == "" {
				return
			}
			
			// Echo input to log
			fmt.Fprintf(logView, "[green]User:[white] %s\n", input)
			inputField.SetText("")

			if strings.ToLower(input) == "exit" {
				app.Stop()
				return
			}
			if strings.ToLower(input) == "help" {
				fmt.Fprintf(logView, "[yellow]Help: PING, EXEC <<cmdcmd>, STATUS, exit\n")
				return
			}

			// Async API Call to prevent UI freezing
			go func(cmd string) {
				reqID := fmt.Sprintf("tui-%d", time.Now().UnixNano())
				reqBody := Request{ID: reqID, Command: cmd}
				jsonData, _ := json.Marshal(reqBody)

				resp, err := httpClient.Post(gatewayURL, "application/json", bytes.NewBuffer(jsonData))
				if err != nil {
					fmt.Fprintf(logView, "[red]🌐 Connection Error: %v\n", err)
					return
				}
				defer resp.Body.Close()

				body, _ := io.ReadAll(resp.Body)
				var systemResp Response
				if err := json.Unmarshal(body, &systemResp); err != nil {
					fmt.Fprintf(logView, "[red]❌ Protocol Error: %v\n", err)
					return
				}

				// Render response according to la-physics
				if !systemResp.Success {
					fmt.Fprintf(logView, "[red]🔴 System Error: %s\n", systemResp.Error)
				} else {
					if strings.Contains(strings.ToUpper(cmd), "EXEC") {
						fmt.Fprintf(logView, "[green]✅ Result Verified: %v | Duration: %s\n[white]%v\n", 
							systemResp.Verified, systemResp.Duration, systemResp.Data)
					} else {
						fmt.Fprintf(logView, "[blue]✨ Kernel Response: %v\n", systemResp.Data)
					}
				}
			}(input)
		}
	})

	// Start Application
	if err := app.SetRoot(flex, true).Run(); err != nil {
		panic(err)
	}
}

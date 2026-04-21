package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/chzyer/readline"
)

// --- API SCHEMAS ---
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

type SystemStatus struct {
	Kernel struct {
		Status          string `json:"status"`
		ScheduleLatency string `json:"schedule_latency"`
		QueueDepth      int    `json:"queue_depth"`
	} `json:"kernel"`
	Pipeline struct {
		Status        string `json:"status"`
		Interceptions int    `json:"interceptions"`
		PureLatency   string `json:"pure_latency"`
	} `json:"pipeline"`
	Executor struct {
		Status           string  `json:"status"`
		VerificationRate float64 `json:"verification_rate"`
		SandboxPath      string  `json:"sandbox_path"`
	} `json:"executor"`
	GeneStore struct {
		Size       int     `json:"size"`
		RecallRate float64 `json:"recall_rate"`
	} `json:"geneStore"`
	Uptime string `json:"uptime"`
}

// --- UI CONSTANTS ---
const (
	Reset     = "\033[0m"
	Red       = "\033[31m"
	Green     = "\033[32m"
	Yellow    = "\033[33m"
	Blue      = "\033[34m"
	Cyan      = "\033[36m"
	Magenta   = "\033[35m"
	Bold      = "\033[1m"
	Clear     = "\033[H\033[J"
)

var currentStatus SystemStatus

// Config 配置文件结构
type Config struct {
	Gateway struct {
		Port           int `json:"port"`
		MaxConnections int `json:"max_connections"`
	} `json:"gateway"`
}

func getGatewayPort() int {
	configFile := "config.json"
	port := 8181
	if data, err := os.ReadFile(configFile); err == nil {
		var config Config
		if err := json.Unmarshal(data, &config); err == nil {
			if config.Gateway.Port != 0 {
				port = config.Gateway.Port
			}
		}
	}
	return port
}

func main() {
	gatewayPort := getGatewayPort()
	gatewayURL := fmt.Sprintf("http://localhost:%d/api/dispatch", gatewayPort)
	statusURL := fmt.Sprintf("http://localhost:%d/api/status", gatewayPort)
	httpClient := &http.Client{Timeout: 5 * time.Second}

	// 清除屏幕并显示欢迎信息
	fmt.Print(Clear)
	fmt.Printf("%s%s🚀 OpenPC System TUI%s\n", Blue+Bold, Cyan, Reset)
	fmt.Printf("Connected to: http://localhost:%d\n", gatewayPort)
	fmt.Printf("%s%s%s\n", Blue, strings.Repeat("=", 50), Reset)
	fmt.Println("Type 'exit' to quit, 'help' for instructions")
	fmt.Printf("%s%s%s\n\n", Blue, strings.Repeat("=", 50), Reset)

	// 状态更新goroutine
	go func() {
		for {
			resp, err := httpClient.Get(statusURL)
			if err == nil {
				var s SystemStatus
				if err := json.NewDecoder(resp.Body).Decode(&s); err == nil {
					currentStatus = s
				}
				resp.Body.Close()
			}
			time.Sleep(2 * time.Second)
		}
	}()

	// 初始化readline
	rl, err := readline.NewEx(&readline.Config{
		HistoryFile: "/dev/null",
	})
	if err != nil {
		fmt.Printf("Warning: Readline failed: %v\n", err)
	}
	defer rl.Close()

	for {
		// 在固定位置显示输入提示
		fmt.Print("\033[10;1H\033[K") // 移动到第10行并清除该行
		fmt.Printf("%s[OPC-Shell]%s > ", Cyan+Bold, Reset)
		
		input, err := rl.Readline()
		if err != nil {
			continue
		}
		input = strings.TrimSpace(input)

		if strings.ToLower(input) == "exit" {
			break
		}
		if strings.ToLower(input) == "help" {
			fmt.Print("\033[12;1H\033[J") // 清除显示区域
			fmt.Printf("%sAvailable Commands:%s\n", Yellow+Bold, Reset)
			fmt.Println("  PING          - Test kernel connectivity")
			fmt.Println("  EXEC <command>  - Execute a physical shell command")
			fmt.Println("  STATUS        - Manual status check")
			fmt.Println("  exit          - Power off")
			fmt.Println("  help          - Show this help")
			continue
		}

		// 处理命令
		reqID := fmt.Sprintf("tui-%d", time.Now().UnixNano())
		reqBody := Request{ID: reqID, Command: input}
		jsonData, _ := json.Marshal(reqBody)

		// 清除显示区域
		fmt.Print("\033[12;1H\033[J")
		fmt.Printf("%s[Sending]%s Dispatching to Kernel...%s\n", Blue, Bold, Reset)
		
		resp, err := httpClient.Post(gatewayURL, "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			fmt.Printf("%s[Error]%s Connection failed: %v%s\n", Red, Reset, err, Reset)
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var systemResp Response
		if err := json.Unmarshal(body, &systemResp); err != nil {
			fmt.Printf("%s[Error]%s Protocol error: %v%s\n", Red, Reset, err, Reset)
			continue
		}

		if !systemResp.Success {
			fmt.Printf("%s[Error]%s System error: %s%s\n", Red+Bold, Reset, systemResp.Error, Reset)
			continue
		}

		// 显示结果
		if strings.Contains(strings.ToUpper(input), "EXEC") {
			if systemResp.Verified {
				fmt.Printf("%s[Success]%s Physical verification passed!%s\n", Green, Reset, Reset)
				fmt.Printf("Output: %s%v%s\n", Green, systemResp.Data, Reset)
				fmt.Printf("Duration: %s%s%s\n", Blue, systemResp.Duration, Reset)
			} else {
				fmt.Printf("%s[Warning]%s Physical verification failed!%s\n", Yellow, Reset, Reset)
				fmt.Printf("Output: %s%v%s\n", Yellow, systemResp.Data, Reset)
			}
		} else {
			fmt.Printf("%s[Response]%s %v%s\n", Blue, Reset, systemResp.Data, Reset)
		}
	}

	fmt.Println("\nGoodbye!")
}
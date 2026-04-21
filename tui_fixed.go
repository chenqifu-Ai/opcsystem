package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strconv"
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
		RecallRate float64 `极速响应思维json:"recall_rate"`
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
	AltScreen = "\033[?1049h"
	NormScreen = "\033[?1049l"
)

var currentStatus SystemStatus

func getTerminalSize() (int, int) {
	cmd := exec.Command("stty", "size")
	out, err := cmd.Output()
	if err != nil {
		return 24, 80
	}
	parts := strings.Fields(string(out))
	if len(parts) == 2 {
		rows, _ := strconv.Atoi(parts[0])
		cols, _ := strconv.Atoi(parts[1])
		return rows, cols
	}
	return 24, 80
}

func moveCursor(row, col int) {
	fmt.Printf("\033[%d;%dH", row, col)
}

func clearLine(row int) {
	rows, cols := getTerminalSize()
	moveCursor(row, 1)
	fmt.Printf("%s", strings.Repeat(" ", cols))
}

func renderUI(inputLine string, responseLine string) {
	rows, cols := getTerminalSize()
	
	// 清除屏幕
	fmt.Print(Clear)
	
	// 显示标题
	moveCursor(1, 1)
	fmt.Printf("%sOpenPC System TUI%s", Cyan+Bold, Reset)
	moveCursor(2, 1)
	fmt.Printf("%s%s%s", Blue, strings.Repeat("─", cols), Reset)
	
	// 显示响应区域（如果有）
	if responseLine != "" {
		moveCursor(4, 1)
		fmt.Printf("%s", responseLine)
	}
	
	// 显示状态信息
	moveCursor(rows-6, 1)
	fmt.Printf("%s状态:%s %sKernel: %s%s | %sPipeline: %s%s", 
		Yellow+Bold, Reset, Green, currentStatus.Kernel.Status, Reset, 
		Green, currentStatus.Pipeline.Status, Reset)
	
	moveCursor(rows-5, 1)
	fmt.Printf("%s延迟:%s %s调度: %s%s | %s净化: %s%s", 
		Yellow+Bold, Reset, Blue, currentStatus.Kernel.ScheduleLatency, Reset,
		Blue, currentStatus.Pipeline.PureLatency, Reset)
	
	moveCursor(rows-4, 1)
	fmt.Printf("%s基因:%s %s数量: %d%s | %s召回率: %.1f%%%s", 
		Yellow+Bold, Reset, Magenta, currentStatus.GeneStore.Size, Reset,
		Magenta, currentStatus.GeneStore.RecallRate*100, Reset)
	
	// 状态栏
	moveCursor(rows-2, 1)
	fmt.Printf("%s%s%s", Blue, strings.Repeat("─", cols), Reset)
	
	moveCursor(rows-1, 1)
	fmt.Printf("%sOPC Gateway:%s localhost:8282 | %s运行中%s", 
		Green, Reset, Green, Reset)
	
	// 输入框（在状态栏上方）
	moveCursor(rows-3, 1)
	fmt.Printf("%s输入%s > %s", Cyan+Bold, Reset, inputLine)
}

// Config 配置文件结构
type Config struct {
	Gateway struct {
		Port           int `json:"port"`
		MaxConnections int `json:"max_connections"`
	} `json:"gateway"`
}

func getGatewayPort() int {
	configFile := "config.json"
	port := 8282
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

	fmt.Print(AltScreen)
	
	// 初始化状态获取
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

	rl, err := readline.NewEx(&readline.Config{
		HistoryFile: "/dev/null",
	})
	if err != nil {
		fmt.Printf("Warning: Readline failed: %v\n", err)
	}
	defer rl.Close()

	var currentInput string
	var lastResponse string
	
	for {
		// 渲染界面
		renderUI(currentInput, lastResponse)
		
		// 移动光标到输入位置
		rows, _ := getTerminalSize()
		moveCursor(rows-3, 10) // 输入框开始位置
		
		input, err := rl.Readline()
		if err != nil {
			continue
		}
		input = strings.TrimSpace(input)

		if strings.ToLower(input) == "exit" {
			break
		}
		if strings.ToLower(input) == "help" {
			lastResponse = fmt.Sprintf("%s可用命令: PING, EXEC <cmd>, STATUS, help, exit%s", Yellow, Reset)
			continue
		}
		if input == "" {
			continue
		}

		currentInput = input
		renderUI(currentInput, "") // 清除响应，显示正在处理
		
		reqID := fmt.Sprintf("tui-%d", time.Now().UnixNano())
		reqBody := Request{ID: reqID, Command: input}
		jsonData, _ := json.Marshal(reqBody)

		resp, err := httpClient.Post(gatewayURL, "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			lastResponse = fmt.Sprintf("%s连接错误: %v%s", Red, err, Reset)
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var systemResp Response
		if err := json.Unmarshal(body, &systemResp); err != nil {
			lastResponse = fmt.Sprintf("%s协议错误: %v%s", Red, err, Reset)
			continue
		}

		if !systemResp.Success {
			lastResponse = fmt.Sprintf("%s错误: %s%s", Red+Bold, systemResp.Error, Reset)
		} else {
			lastResponse = fmt.Sprintf("%s响应: %v%s", Green, systemResp.Data, Reset)
		}
		
		currentInput = "" // 清空输入
	}

	fmt.Print(NormScreen)
	fmt.Print(Clear)
}
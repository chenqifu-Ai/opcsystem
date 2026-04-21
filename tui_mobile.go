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
	Dim       = "\033[2m"
	Clear     = "\033[H\033[J"
)

var currentStatus SystemStatus

// --- UI HELPER FUNCTIONS ---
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

func clearLine() {
	fmt.Print("\033[K")
}

func clearToBottom() {
	fmt.Print("\033[J")
}

// --- RENDER FUNCTIONS ---
func renderHeader(cols int) {
	moveCursor(1, 1)
	fmt.Printf("%s%s🚀 OpenPC System TUI%s\n", Blue+Bold, Cyan, Reset)
	fmt.Printf("%s%s%s\n", Blue, strings.Repeat("═", cols), Reset)
}

func renderStatusRow(row int, label, value, color string) {
	moveCursor(row, 1)
	fmt.Printf("%s%s:%s %s%s%s\n", Dim, label, Reset, color, value, Reset)
}

func renderStatusPanel(rows, cols int) {
	// 状态面板区域：第 2-6 行
	renderHeader(cols)
	
	kernelInfo := fmt.Sprintf("%s (%s)", currentStatus.Kernel.Status, currentStatus.Kernel.ScheduleLatency)
	pipelineInfo := fmt.Sprintf("%s (%s)", currentStatus.Pipeline.Status, currentStatus.Pipeline.PureLatency)
	executorInfo := fmt.Sprintf("%s (%.1f%%)", currentStatus.Executor.Status, currentStatus.Executor.VerificationRate)
	geneInfo := fmt.Sprintf("%d 个", currentStatus.GeneStore.Size)
	
	renderStatusRow(2, "Kernel   ", kernelInfo, Green)
	renderStatusRow(3, "Pipeline ", pipelineInfo, Green)
	renderStatusRow(4, "Executor ", executorInfo, Green)
	renderStatusRow(5, "Genes    ", geneInfo, Yellow)
	
	// 分隔线
	moveCursor(6, 1)
	fmt.Printf("%s%s%s\n", Blue, strings.Repeat("─", cols), Reset)
}

func renderContentArea(rows, cols int, content []string, scrollOffset int) {
	// 内容区域：第 7 行到倒数第 3 行
	// 对于 80 行终端：第 7-77 行 (71 行内容区域)
	// 对于 24 行终端：第 7-21 行 (15 行内容区域)
	startRow := 7
	endRow := rows - 3
	contentHeight := endRow - startRow + 1
	
	// 计算显示起始位置（考虑滚动偏移）
	displayStart := 0
	if len(content) > contentHeight {
		// 有足够多的内容可以滚动
		maxOffset := len(content) - contentHeight
		if scrollOffset > maxOffset {
			scrollOffset = maxOffset
		}
		displayStart = len(content) - contentHeight - scrollOffset
		if displayStart < 0 {
			displayStart = 0
		}
	}
	
	// 清除内容区域
	for row := startRow; row <= endRow; row++ {
		moveCursor(row, 1)
		clearLine()
	}
	
	// 显示内容
	for i := 0; i < contentHeight && (displayStart+i) < len(content); i++ {
		moveCursor(startRow+i, 1)
		fmt.Printf("%s\n", content[displayStart+i])
	}
	
	// 显示滚动指示器（如果有更多内容）
	if len(content) > contentHeight {
		moveCursor(startRow, cols-10)
		if scrollOffset > 0 && scrollOffset < (len(content) - contentHeight) {
			fmt.Printf("%s↑%d↓%d%s", Dim, scrollOffset, len(content)-contentHeight-scrollOffset, Reset)
		} else if scrollOffset == 0 {
			fmt.Printf("%s↓%d%s", Dim, len(content)-contentHeight, Reset)
		} else {
			fmt.Printf("%s↑%d%s", Dim, scrollOffset, Reset)
		}
	}
}

func renderInputBox(rows, cols int) {
	// 输入框区域：底部 3 行
	// 分隔线
	moveCursor(rows-2, 1)
	fmt.Printf("%s%s%s\n", Blue, strings.Repeat("─", cols), Reset)
	
	// 输入提示
	moveCursor(rows-1, 1)
	fmt.Printf("%s%s%s > ", Cyan+Bold, "输入命令", Reset)
}

func renderFooter(rows, cols int) {
	// 页脚：最后 1 行
	moveCursor(rows, 1)
	timeStr := time.Now().Format("15:04:05")
	fmt.Printf("%s%s | Port:8282 | %s%s", Dim, timeStr, "qwen3.5:397b", Reset)
}

func renderFullUI(rows, cols int, content []string, scrollOffset int) {
	fmt.Print(Clear)
	renderStatusPanel(rows, cols)
	renderContentArea(rows, cols, content, scrollOffset)
	renderInputBox(rows, cols)
	renderFooter(rows, cols)
}

// --- CONFIG ---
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

// --- MAIN ---
func main() {
	gatewayPort := getGatewayPort()
	gatewayURL := fmt.Sprintf("http://localhost:%d/api/dispatch", gatewayPort)
	statusURL := fmt.Sprintf("http://localhost:%d/api/status", gatewayPort)
	httpClient := &http.Client{Timeout: 5 * time.Second}

	// 获取终端尺寸
	rows, cols := getTerminalSize()
	
	// 显示欢迎信息
	fmt.Print(Clear)
	fmt.Printf("%s%s🚀 OpenPC System TUI v0.4.0 [Mobile Optimized]%s\n", Blue+Bold, Cyan, Reset)
	fmt.Printf("Connected: http://localhost:%d | Terminal: %dx%d\n\n", gatewayPort, rows, cols)
	fmt.Println("Type 'exit' to quit, 'help' for instructions")
	time.Sleep(1 * time.Second)

	// --- ASYNC STATUS UPDATER (只获取数据，不刷新显示) ---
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

	// 初始化 readline
	rl, err := readline.NewEx(&readline.Config{
		HistoryFile: "/dev/null",
	})
	if err != nil {
		fmt.Printf("Warning: Readline failed: %v\n", err)
	}
	defer rl.Close()

	// 内容历史
	var contentHistory []string
	maxContentLines := 10000
	scrollOffset := 0 // 滚动偏移量

	for {
		// 渲染完整 UI（带滚动偏移）
		rows, cols = getTerminalSize()
		renderFullUI(rows, cols, contentHistory, scrollOffset)
		
		// 读取输入（支持方向键）
		input, err := rl.Readline()
		if err != nil {
			if err == readline.ErrInterrupt {
				// Ctrl+C 退出
				break
			}
			continue
		}
		input = strings.TrimSpace(input)

		if strings.ToLower(input) == "exit" {
			break
		}
		
		if strings.ToLower(input) == "help" {
			contentHistory = append(contentHistory, fmt.Sprintf("%s[帮助] 可用命令:%s", Yellow+Bold, Reset))
			contentHistory = append(contentHistory, "  PING          - 测试内核连接")
			contentHistory = append(contentHistory, "  EXEC <命令>    - 执行物理 shell 命令")
			contentHistory = append(contentHistory, "  STATUS        - 手动状态检查")
			contentHistory = append(contentHistory, "  CLEAR         - 清空内容区域")
			contentHistory = append(contentHistory, "  exit          - 退出")
			contentHistory = append(contentHistory, "  help          - 显示帮助")
			
			// 限制历史记录长度
			if len(contentHistory) > maxContentLines {
				contentHistory = contentHistory[len(contentHistory)-maxContentLines:]
			}
			continue
		}
		
		if strings.ToLower(input) == "clear" {
			contentHistory = []string{}
			scrollOffset = 0
			continue
		}
		
		// 处理滚动命令
		if strings.HasPrefix(input, "/") {
			parts := strings.Fields(input)
			if len(parts) > 0 {
				cmd := strings.ToLower(parts[0])
				switch cmd {
				case "/up", "/u":
					// 向上滚动
					if scrollOffset < len(contentHistory)-1 {
						scrollOffset++
					}
					continue
				case "/down", "/d":
					// 向下滚动
					if scrollOffset > 0 {
						scrollOffset--
					}
					continue
				case "/top", "/t":
					// 滚动到顶部
					scrollOffset = len(contentHistory) - 1
					if scrollOffset < 0 {
						scrollOffset = 0
					}
					continue
				case "/bottom", "/b":
					// 滚动到底部
					scrollOffset = 0
					continue
				}
			}
		}

		// 添加用户输入到历史
		contentHistory = append(contentHistory, fmt.Sprintf("%s%s%s > %s", Cyan+Bold, "User", Reset, input))
		
		// 处理命令
		reqID := fmt.Sprintf("tui-%d", time.Now().UnixNano())
		reqBody := Request{ID: reqID, Command: input}
		jsonData, _ := json.Marshal(reqBody)

		contentHistory = append(contentHistory, fmt.Sprintf("%s[发送] 正在分发到内核...%s", Blue, Reset))
		
		resp, err := httpClient.Post(gatewayURL, "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			contentHistory = append(contentHistory, fmt.Sprintf("%s[错误] 连接失败：%v%s", Red, err, Reset))
			
			if len(contentHistory) > maxContentLines {
				contentHistory = contentHistory[len(contentHistory)-maxContentLines:]
			}
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var systemResp Response
		if err := json.Unmarshal(body, &systemResp); err != nil {
			contentHistory = append(contentHistory, fmt.Sprintf("%s[错误] 协议错误：%v%s", Red, err, Reset))
			
			if len(contentHistory) > maxContentLines {
				contentHistory = contentHistory[len(contentHistory)-maxContentLines:]
			}
			continue
		}

		if !systemResp.Success {
			contentHistory = append(contentHistory, fmt.Sprintf("%s[错误] 系统错误：%s%s", Red+Bold, systemResp.Error, Reset))
		} else {
			if strings.Contains(strings.ToUpper(input), "EXEC") {
				if systemResp.Verified {
					contentHistory = append(contentHistory, fmt.Sprintf("%s[成功] 物理验证通过！%s", Green, Reset))
					contentHistory = append(contentHistory, fmt.Sprintf("输出：%s%v%s", Green, systemResp.Data, Reset))
					contentHistory = append(contentHistory, fmt.Sprintf("耗时：%s%s%s", Blue, systemResp.Duration, Reset))
				} else {
					contentHistory = append(contentHistory, fmt.Sprintf("%s[警告] 物理验证失败！%s", Yellow, Reset))
					contentHistory = append(contentHistory, fmt.Sprintf("输出：%s%v%s", Yellow, systemResp.Data, Reset))
				}
			} else {
				contentHistory = append(contentHistory, fmt.Sprintf("%s[响应] %s%v%s", Blue, Reset, systemResp.Data, Reset))
			}
		}
		
		// 限制历史记录长度
		if len(contentHistory) > maxContentLines {
			contentHistory = contentHistory[len(contentHistory)-maxContentLines:]
		}
	}

	fmt.Print(Clear)
	fmt.Println("\n再见！")
}

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
	"github.com/openpc/system/src/gateway"
)

// logWithTimestamp 添加时间戳的日志函数
func logWithTimestamp(format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	fmt.Printf("[%s] %s\n", timestamp, message)
}

// Config 配置文件结构
type Config struct {
	Gateway struct {
		Port           int `json:"port"`
		MaxConnections int `json:"max_connections"`
	} `json:"gateway"`
	Kernel struct {
		BufferSize int `json:"buffer_size"`
		MaxStates  int `json:"max_states"`
	} `json:"kernel"`
	Executor struct {
		SandboxPath string `json:"sandbox_path"`
	} `json:"executor"`
	GeneStore struct {
		Path string `json:"path"`
	} `json:"gene_store"`
}

// loadConfig 加载配置文件
func loadConfig() (int, error) {
	configFile := "config.json"
	
	// 默认配置
	config := Config{}
	config.Gateway.Port = 8081
	config.Gateway.MaxConnections = 100
	config.Kernel.BufferSize = 100
	config.Kernel.MaxStates = 1000
	config.Executor.SandboxPath = "/tmp/opc-sandbox"
	config.GeneStore.Path = "/root/downloads/opcsystem/genes.json"
	
	// 尝试读取配置文件
	if data, err := os.ReadFile(configFile); err == nil {
		if err := json.Unmarshal(data, &config); err != nil {
			logWithTimestamp("⚠️  Config file parse error: %v, using default values", err)
		} else {
			logWithTimestamp("✅ Config file loaded: %s", configFile)
		}
	} else {
		logWithTimestamp("⚠️  Config file not found, using default values")
	}
	
	return config.Gateway.Port, nil
}

func main() {
	logWithTimestamp("🚀 Starting OpenPC Gateway Service...")
	
	// 加载配置
	port, err := loadConfig()
	if err != nil {
		logWithTimestamp("❌ Failed to load config: %v", err)
		os.Exit(1)
	}
	
	logWithTimestamp("Initializing Gateway on port %d", port)
	gw := gateway.NewOpcGateway(port)
	
	logWithTimestamp("Gateway service starting...")
	gw.Serve(port)
	
	logWithTimestamp("Gateway service stopped")
}

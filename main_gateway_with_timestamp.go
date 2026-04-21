package main

import (
	"fmt"
	"time"
	"github.com/openpc/system/src/gateway"
)

// logWithTimestamp 添加时间戳的日志函数
func logWithTimestamp(format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	fmt.Printf("[%s] %s\n", timestamp, message)
}

func main() {
	logWithTimestamp("🚀 Starting OpenPC Gateway Service...")
	
	// Start Gateway on port 8081 (8080 is already in use)
	logWithTimestamp("Initializing Gateway on port 8081")
	gw := gateway.NewOpcGateway(8081)
	
	logWithTimestamp("Gateway service starting...")
	gw.Serve(8081)
	
	logWithTimestamp("Gateway service stopped")
}
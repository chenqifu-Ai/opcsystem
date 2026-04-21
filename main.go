package main

import (
	"fmt"
	"time"
	"github.com/openpc/system/src/kernel"
)

// logWithTimestamp 添加时间戳的日志函数
func logWithTimestamp(format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	fmt.Printf("[%s] %s\n", timestamp, message)
}

func main() {
	logWithTimestamp("🚀 OpenPC System Kernel v0.1 Alpha - Physical Boot")
	
	// Initialize Kernel: Buffer=100, StateHistory=1000
	k := kernel.NewKernel(100, 1000)
	k.Start()

	// Test Case 1: Deterministic PING
	logWithTimestamp("--- Test Case 1: Physical PING ---")
	respChan := k.Dispatch("req-001", "PING", nil)
	resp := <-respChan
	logWithTimestamp("Result: Success=%v, Data=%v, Error=%v", resp.Success, resp.Data, resp.Error)

	// Test Case 2: Unknown Action (Error Path)
	logWithTimestamp("--- Test Case 2: Invalid Action ---")
	respChan2 := k.Dispatch("req-002", "UNKNOWN", nil)
	resp2 := <-respChan2
	logWithTimestamp("Result: Success=%v, Data=%v, Error=%v", resp2.Success, resp2.Data, resp2.Error)

	logWithTimestamp("✅ Kernel Basic Functional Test Completed")
}

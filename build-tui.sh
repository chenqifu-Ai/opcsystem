#!/bin/bash

# TUI编译脚本

echo "🔧 开始编译TUI程序..."

# 检查依赖
if [ ! -f "go.sum" ]; then
    echo "📦 生成go.sum文件..."
    go mod tidy
fi

# 编译TUI
echo "⚡ 编译TUI程序..."
if go build -o opc-tui tui.go; then
    echo "✅ TUI编译成功!"
    echo "📁 二进制文件: ./opc-tui"
    ls -la opc-tui
else
    echo "❌ TUI编译失败"
    exit 1
fi
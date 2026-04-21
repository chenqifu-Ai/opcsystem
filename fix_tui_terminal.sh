#!/bin/bash

# 修复TUI终端显示问题

echo "修复TUI终端显示配置..."

# 设置更大的终端尺寸以确保输入框可见
export LINES=30
export COLUMNS=80

# 设置终端类型
export TERM=xterm-256color

# 清除屏幕
echo -e "\033[2J\033[H"

echo "终端配置已优化:"
echo "  LINES=$LINES"
echo "  COLUMNS=$COLUMNS" 
echo "  TERM=$TERM"
echo ""
echo "现在启动TUI..."

# 启动TUI
cd "$(dirname "$0")"
./opc-tui

echo "TUI已退出"
echo "恢复终端设置..."

# 恢复终端
tput reset
#!/bin/bash

# TUI包装脚本 - 解决输入框位置问题

# 设置终端尺寸，确保输入框可见
stty rows 30 cols 80

# 启动TUI
cd "$(dirname "$0")"
./opc-tui

# 恢复终端设置
tput reset
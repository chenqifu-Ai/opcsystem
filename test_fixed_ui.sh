#!/bin/bash

# 测试修复后的UI布局

echo "测试修复后的TUI界面布局..."

rows=$(tput lines)
cols=$(tput cols)

clear

echo "=== OpenPC System TUI 测试 ==="
echo ""
echo "终端尺寸: ${rows}行 x ${cols}列"
echo ""
echo "内容区域..."
for i in {1..10}; do
    echo "行 $i: 示例内容"
done

# 状态信息区域
echo ""
echo ""
echo ""

# 状态信息
tput cup $((rows-6)) 1
echo -e "\033[33m\033[1m状态:\033[0m \033[32mKernel: RUNNING\033[0m | \033[32mPipeline: ACTIVE\033[0m"

tput cup $((rows-5)) 1
echo -e "\033[33m\033[1m延迟:\033[0m \033[34m调度: 58.077µs\033[0m | \033[34m净化: 7.307µs\033[0m"

tput cup $((rows-4)) 1
echo -e "\033[33m\033[1m基因:\033[0m \033[35m数量: 0\033[0m | \033[35m召回率: 0.0%\033[0m"

# 分隔线
tput cup $((rows-2)) 1
echo -e "\033[34m$(printf '%*s' $cols '' | tr ' ' '─')\033[0m"

# 状态栏
tput cup $((rows-1)) 1
echo -e "\033[32mOPC Gateway:\033[0m localhost:8282 | \033[32m运行中\033[0m"

# 输入框（在状态栏上方）
tput cup $((rows-3)) 1
echo -e "\033[36m\033[1m输入\033[0m > "

echo ""
echo "输入框位置: 第 $((rows-3)) 行"
echo "状态栏位置: 第 $((rows-1)) 行"
echo "布局测试完成!"
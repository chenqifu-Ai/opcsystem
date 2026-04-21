#!/bin/bash

# TUI 功能测试脚本

GATEWAY_URL="http://localhost:8282/api/dispatch"
STATUS_URL="http://localhost:8282/api/status"
HEALTH_URL="http://localhost:8282/api/health"

echo "🧪 OpenPC TUI 功能测试"
echo "══════════════════════════════════════"
echo ""

# 测试 1: 健康检查
echo "1️⃣  健康检查..."
health=$(curl -s $HEALTH_URL)
if echo "$health" | grep -q "Healthy"; then
    echo "   ✅ 网关健康检查通过"
else
    echo "   ❌ 网关健康检查失败"
    exit 1
fi

# 测试 2: PING 命令
echo "2️⃣  PING 命令测试..."
ping_result=$(curl -s -X POST $GATEWAY_URL -d '{"id":"test-ping","command":"PING"}')
if echo "$ping_result" | grep -q "PONG"; then
    echo "   ✅ PING 命令成功：PONG"
else
    echo "   ❌ PING 命令失败"
    echo "   返回：$ping_result"
fi

# 测试 3: STATUS 命令
echo "3️⃣  STATUS 命令测试..."
status_result=$(curl -s -X POST $GATEWAY_URL -d '{"id":"test-status","command":"STATUS"}')
if echo "$status_result" | grep -q "System Healthy"; then
    echo "   ✅ STATUS 命令成功"
else
    echo "   ❌ STATUS 命令失败"
fi

# 测试 4: EXEC 命令
echo "4️⃣  EXEC 命令测试..."
exec_result=$(curl -s -X POST $GATEWAY_URL -d '{"id":"test-exec","command":"EXEC echo Hello OpenPC"}')
if echo "$exec_result" | grep -q "Hello OpenPC"; then
    echo "   ✅ EXEC 命令成功：Hello OpenPC"
else
    echo "   ❌ EXEC 命令失败"
    echo "   返回：$exec_result"
fi

# 测试 5: 系统状态
echo "5️⃣  系统状态检查..."
status=$(curl -s $STATUS_URL | jq -r '.kernel.status')
if [ "$status" = "RUNNING" ]; then
    echo "   ✅ Kernel 状态：RUNNING"
else
    echo "   ⚠️  Kernel 状态：$status"
fi

# 测试 6: TUI 进程
echo "6️⃣  TUI 进程检查..."
if pgrep -f "opc-tui" > /dev/null; then
    pid=$(pgrep -f "opc-tui")
    echo "   ✅ TUI 运行中 (PID: $pid)"
else
    echo "   ⚠️  TUI 未运行"
fi

echo ""
echo "══════════════════════════════════════"
echo "✅ 所有测试完成！"

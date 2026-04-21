#!/bin/bash

# 修复版TUI启动脚本 - 解决输入框位置问题

# 配置变量
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TUI_BINARY="$SCRIPT_DIR/opc-tui"
CONFIG_FILE="$SCRIPT_DIR/config.json"
LOG_FILE="$SCRIPT_DIR/tui-fixed.log"
PID_FILE="$SCRIPT_DIR/tui-fixed.pid"

# 日志函数
log() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1"
}

# 获取网关端口
get_gateway_port() {
    if [ -f "$CONFIG_FILE" ]; then
        local port=$(grep -o '"port":[[:space:]]*[0-9]*' "$CONFIG_FILE" | grep -o '[0-9]*' | head -1)
        if [ -n "$port" ]; then
            echo "$port"
            return
        fi
    fi
    echo "8282"  # 默认端口
}

# 检查网关服务
check_gateway_health() {
    local port=$1
    if curl -s "http://localhost:$port/api/health" >/dev/null 2>&1; then
        return 0
    fi
    return 1
}

# 停止服务
stop_service() {
    if [ -f "$PID_FILE" ]; then
        local pid=$(cat "$PID_FILE")
        if kill -0 "$pid" 2>/dev/null; then
            log "停止TUI服务 (PID: $pid)"
            kill "$pid"
            sleep 2
        fi
        rm -f "$PID_FILE"
    fi
    pkill -f "opc-tui" 2>/dev/null || true
}

# 启动服务
start_service() {
    local port=$(get_gateway_port)
    
    log "检查网关服务 (端口: $port)..."
    if ! check_gateway_health "$port"; then
        log "网关服务未运行，请先启动网关: ./start-gateway.sh start"
        exit 1
    fi
    
    log "启动修复版TUI客户端..."
    log "输入框位置已修复到屏幕上方"
    
    # 启动TUI
    nohup "$TUI_BINARY" >> "$LOG_FILE" 2>&1 &
    local pid=$!
    echo "$pid" > "$PID_FILE"
    
    sleep 2
    if kill -0 "$pid" 2>/dev/null; then
        log "TUI启动成功! PID: $pid"
        log "查看日志: tail -f $LOG_FILE"
    else
        log "TUI启动失败，请检查日志"
        exit 1
    fi
}

# 显示状态
show_status() {
    if [ -f "$PID_FILE" ]; then
        local pid=$(cat "$PID_FILE")
        if kill -0 "$pid" 2>/dev/null; then
            log "TUI运行中 (PID: $pid)"
            return 0
        else
            rm -f "$PID_FILE"
        fi
    fi
    log "TUI未运行"
    return 1
}

# 显示帮助
show_usage() {
    echo "修复版TUI管理脚本"
    echo "用法: $0 [command]"
    echo ""
    echo "命令:"
    echo "  start     启动TUI（输入框位置已修复）"
    echo "  stop      停止TUI"
    echo "  restart   重启TUI"
    echo "  status    查看状态"
    echo "  logs      查看日志"
    echo "  help      显示帮助"
}

# 主程序
case "${1:-help}" in
    start)
        stop_service
        start_service
        ;;
    stop)
        stop_service
        log "TUI已停止"
        ;;
    restart)
        stop_service
        start_service
        ;;
    status)
        show_status
        ;;
    logs)
        if [ -f "$LOG_FILE" ]; then
            echo "=== 最后20行日志 ==="
            tail -20 "$LOG_FILE"
        else
            log "日志文件不存在"
        fi
        ;;
    help|*)
        show_usage
        ;;
esac
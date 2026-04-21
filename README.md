# OpenPC System

OpenPC System 是一个物理确定性操作系统，提供确定性的命令执行和系统状态管理。

## 🚀 特性

- **物理确定性**: 线性化命令执行，消除竞态条件
- **时间戳日志**: 所有操作都有精确的时间戳记录
- **配置驱动**: 通过配置文件管理所有参数
- **健康检查**: 完整的健康监控和状态报告
- **TUI界面**: 精美的终端用户界面

## 📦 系统架构

### 核心组件

1. **Gateway (网关)**: REST API 接口，端口可配置
2. **Kernel (内核)**: 确定性命令调度器
3. **Executor (执行器)**: 物理命令执行和验证
4. **Gene Store (基因存储)**: 学习和模式匹配
5. **Pure Pipeline (净化管道)**: 输入过滤和安全检查

### 数据流

```
Client → Gateway → Pure Pipeline → Gene Store → Kernel → Executor → Physical Result
```

## 🛠️ 快速开始

###  prerequisites

- Go 1.24+
- Bash shell

### 安装和运行

1. **克隆仓库**
   ```bash
   git clone https://github.com/your-username/opcsystem.git
   cd opcsystem
   ```

2. **配置系统**
   ```bash
   cp config.yaml config.json
   # 编辑 config.json 修改配置
   ```

3. **编译代码**
   ```bash
   go build -o opc-gateway main_gateway.go
   go build -o opc-tui tui.go
   ```

4. **启动服务**
   ```bash
   ./start-gateway.sh start
   ./start-tui.sh start
   ```

5. **验证运行**
   ```bash
   curl http://localhost:8282/api/health
   curl http://localhost:8282/api/status
   ```

## ⚙️ 配置说明

配置文件: `config.json`

```json
{
  "gateway": {
    "port": 8282,
    "max_connections": 100
  },
  "kernel": {
    "buffer_size": 100,
    "max_states": 1000
  },
  "executor": {
    "sandbox_path": "/tmp/opc-sandbox"
  },
  "gene_store": {
    "path": "./genes.json"
  }
}
```

### 可配置参数

- `gateway.port`: 网关监听端口 (默认: 8282)
- `gateway.max_connections`: 最大连接数
- `kernel.buffer_size`: 内核缓冲区大小
- `kernel.max_states`: 最大状态历史
- `executor.sandbox_path`: 执行器沙盒路径
- `gene_store.path`: 基因存储文件路径

## 📡 API 接口

### 健康检查
```bash
GET /api/health
```

响应:
```json
{
  "success": true,
  "data": "OpenPC System Healthy"
}
```

### 系统状态
```bash
GET /api/status
```

响应:
```json
{
  "kernel": {
    "status": "RUNNING",
    "schedule_latency": "0s",
    "queue_depth": 0
  },
  "pipeline": {
    "status": "ACTIVE",
    "interceptions": 0,
    "pure_latency": "0s"
  },
  "executor": {
    "status": "READY",
    "verification_rate": 100,
    "sandbox_path": "/tmp/opc-sandbox"
  },
  "gene_store": {
    "size": 0,
    "recall_rate": 0
  },
  "uptime": "Running"
}
```

### 命令分发
```bash
POST /api/dispatch
Content-Type: application/json

{
  "id": "request-001",
  "command": "PING"
}
```

## 🎯 管理脚本

### 网关管理
```bash
./start-gateway.sh start     # 启动网关
./start-gateway.sh stop      # 停止网关
./start-gateway.sh restart   # 重启网关
./start-gateway.sh status    # 查看状态
./start-gateway.sh logs      # 查看日志
./start-gateway.sh health    # 健康检查
```

### TUI管理
```bash
./start-tui.sh start     # 启动TUI
./start-tui.sh stop      # 停止TUI
./start-tui.sh restart   # 重启TUI
./start-tui.sh status    # 查看状态
./start-tui.sh logs      # 查看日志
```

## 🔧 开发指南

### 项目结构
```
opcsystem/
├── src/                 # 源代码目录
│   ├── gateway/        # 网关模块
│   ├── kernel/         # 内核模块
│   ├── executor/       # 执行器模块
│   ├── gene/           # 基因存储
│   └── pure/           # 净化管道
├── main_gateway.go     # 网关主程序
├── tui.go              # TUI主程序
├── config.yaml         # 配置示例
├── start-gateway.sh    # 网关启动脚本
├── start-tui.sh        # TUI启动脚本
└── README.md           # 项目文档
```

### 添加新功能

1. 在相应模块中添加代码
2. 更新配置文件结构 (如果需要)
3. 修改启动脚本 (如果需要)
4. 测试功能
5. 提交更改

## 📊 日志系统

所有操作都有时间戳记录:
```
[2026-04-21 01:24:44] 🚀 Starting OpenPC Gateway Service...
[2026-04-21 01:24:44] ✅ Config file loaded: config.json
[2026-04-21 01:24:44] Initializing Gateway on port 8282
[2026-04-21 01:24:44] Gateway service starting...
[2026-04-21 01:24:44] 🌐 OpenPC Gateway listening on :8282
```

## 🐛 故障排除

### 常见问题

1. **端口冲突**: 修改 config.json 中的端口配置
2. **权限问题**: 确保脚本有执行权限 `chmod +x *.sh`
3. **依赖问题**: 确保 Go 1.24+ 已安装

### 日志查看
```bash
tail -f gateway.log    # 网关日志
tail -f tui.log        # TUI日志
```

## 📄 许可证

MIT License

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📞 支持

如有问题，请创建 Issue 或联系开发团队。
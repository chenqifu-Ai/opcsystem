# 🏗️ OpenPC System - 架构规格书 (ARCH_SPEC)

**版本**: v0.1 (Alpha)
**状态**: 草案
**核心目标**: 构建一个具备【绝对确定性】和【物理自愈能力】的 AI 执行内核。

---

## 1. 系统拓扑 (System Topology)

OpenPC 采用 **"分层物理穿透"** 架构，确保指令从接收到执行的每一毫秒都可审计。

### 1.1 逻辑分层
- **L0: 物理接口层 (Physical Interface Layer)**
  - 职责：处理原始 I/O、网络 Socket、文件系统读写。
  - 目标：零延迟转发，纯粹的物理传输。
- **L1: 确定性调度内核 (Deterministic Scheduler Kernel)**
  - 职责：状态机管理、指令线性化、资源配额控制。
  - 核心：基于 `SOUL.md` 的确定性状态机，确保相同输入 $\rightarrow$ 相同路径。
- **L2: 能力协商层 (Capability Negotiation Layer)**
  - 职责：模型路由、梯度可用性切换、Token 纯化流水线。
  - 机制：根据 L1 的资源反馈，动态选择 `旗舰` $\rightarrow$ `轻量` $\rightarrow$ `启发式脚本`。
- **L3: 物理执行引擎 (Physical Execution Engine)**
  - 职责：代码生成、沙箱运行、结果物理验证。
  - 闭环：$\text{Think} \rightarrow \text{Code} \rightarrow \text{Exec} \rightarrow \text{Verify} \rightarrow \text{Learn}$。

---

## 2. 核心模块定义 (Core Modules)

### 2.1 `opc-kernel` (确定性内核)
- **物理实现**: 高性能轻量级运行时（建议用 Rust 或 Go）。
- **关键组件**:
  - `StateMirror`: 实时镜像当前系统所有状态，支持瞬间回溯。
  - `Linearizer`: 将并发请求强制线性化，消除竞态条件。
- **KPI**: 调度开销 $\le 10\text{ms}$。

### 2.2 `opc-pure` (纯化流水线)
- **物理实现**: 插件化过滤器链。
- **过滤阶梯**:
  1. $\text{Syntax Filter}$: 剔除非法字符和格式错误。
  2. $\text{Semantic Filter}$: 验证指令意图是否在权限边界内。
  3. $\text{Boundary Filter}$: 强制路径锚定，拦截所有越权访问。
  4. $\text{Context Filter}$: 注入必要的物理上下文（内存状态、设备指纹）。

### 2.3 `opc-executor` (执行引擎)
- **物理实现**: 隔离沙箱 + 真实 API 链路。
- **验证机制**: 每个执行结果必须经过 `PhysicalValidator` 验证（如：文件是否真的生成、接口是否真的返回 200）。

---

## 3. 物理交付路线图 (Implementation Roadmap)

### 阶段一：【极简内核】 (T+7 Days)
- [ ] 实现 `opc-kernel` 的基本状态机。
- [ ] 建立 $\text{L0} \rightarrow \text{L1}$ 的基础通信链路。
- [ ] 交付物：`kernel_benchmark.log` (证明调度延迟 $\le 10\text{ms}$)。

### 阶段二：【纯化链路】 (T+14 Days)
- [ ] 实现 `opc-pure` 的四级过滤流水线。
- [ ] 集成首个真实 LLM 接口（拒绝 Mock）。
- [ ] 交付物：`pure_filter_test.md` (证明拦截率 $100\%$)。

### 阶段三：【自愈闭环】 (T+21 Days)
- [ ] 实现 `opc-executor` 的物理验证机制。
- [ ] 部署基于执行失败的自动基因更新逻辑。
- [ ] 交付物：`evolution_demo.py` (实现一次出错 $\rightarrow$ 自动修复)。

---

## 4. 物理约束 (Physical Constraints)
- **禁止 Mock**：所有接口必须是真实的物理调用。
- **内存上限**：内核常驻内存 $\le 128\text{MB}$。
- **响应标准**：全链路 $\text{P99}$ 延迟 $\le 500\text{ms}$ (不含模型推理时间)。

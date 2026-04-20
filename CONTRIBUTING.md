# 🤝 OpenPC System - 贡献指南 (CONTRIBUTING)

## 1. 提交标准 (Submission Standard)
所有 PR 必须包含以下物理证明：
- **代码实现**：完整、可运行且无 Mock 的实现。
- **验证报告**：包含 $\text{Input} \rightarrow \text{Output}$ 的真实截图或日志。
- **哲学对齐**：说明该改动符合 `SOUL.md` 中的哪一项哲学。

## 2. 开发流程
1. **Fork & Branch**：基于 `main` 创建功能分支。
2. **物理验证**：在本地环境下完成全链路压力测试。
3. **提交 PR**：提交时必须标注 $\text{影响范围}$ 和 $\text{预期量化提升}$。

## 3. 禁止项 (Red Lines)
- ❌ 提交未经验证的“理论优化”。
- ❌ 提交破坏 $\text{SOUL.md}$ 确定性原则的代码。
- ❌ 提交缺乏错误处理的“快乐路径”代码。

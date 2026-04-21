# 🎯 TUI输入框位置修复方案

## 问题描述
OpenPC TUI的输入框位于终端最后一行（第24行），导致以下问题：
- 输入框被终端底部截断
- 状态栏重复渲染导致重影
- 用户体验不佳

## 根本原因
1. **输入框位置**: `moveCursor(rows, 1)` 将输入框放在最后一行
2. **重复渲染**: 后台goroutine中调用 `renderStatusBar()` 导致界面重影
3. **布局冲突**: 状态栏和输入框位置重叠

## 修复方案

### 方案一: 修改源代码（推荐）
```go
// 在 renderFullLayout 函数中修改输入框位置
func renderFullLayout() {
    rows, cols := getTerminalSize()
    
    // 清除屏幕
    fmt.Print(Clear)
    
    // 渲染状态栏（固定在底部）
    moveCursor(rows-5, 1)
    fmt.Printf("%sconnected | idle%s                                           %s\n", Green, Reset, Blue)
    
    // ... 其他状态行 ...
    
    // 输入框放在状态栏上方
    moveCursor(rows-6, 1)
    fmt.Printf("%s输入框%s > ", Cyan+Bold, Reset)
}
```

### 方案二: 移除重复渲染
```go
// 在main函数中，移除后台goroutine中的renderStatusBar调用
// 修改前:
if err := json.NewDecoder(resp.Body).Decode(&s); err == nil {
    currentStatus = s
    renderStatusBar()  // ← 移除这一行
}

// 修改后:
if err := json.NewDecoder(resp.Body).Decode(&s); err == nil {
    currentStatus = s
}
```

### 方案三: 使用包装脚本
```bash
#!/bin/bash
# tui-wrapper.sh

# 调整终端尺寸
stty rows 30
stty cols 80

# 启动TUI
./opc-tui

# 恢复终端设置
stty sane
```

## 测试方法

### 测试当前状态
```bash
# 查看输入框位置
echo "exit" | timeout 3 ./opc-tui
```

### 测试修复效果
```bash
# 使用包装脚本
./tui-wrapper.sh

# 或者直接测试布局
./test_input_position.sh
```

## 预期效果
- 输入框显示在状态栏上方（第18-21行）
- 无重影现象
- 界面布局清晰稳定

## 文件修改记录

### 已修改文件
1. `tui.go` - 移除重复渲染调用（第159行）

### 新增文件
1. `tui-wrapper.sh` - 终端尺寸调整包装脚本
2. `test_input_position.sh` - 布局测试脚本
3. `INPUT_BOX_FIX.md` - 修复文档

## 下一步计划
1. ✅ 移除重复渲染调用
2. ⏳ 修改输入框位置逻辑
3. ⏳ 测试修复效果
4. ⏳ 更新启动脚本

---
**修复状态**: 进行中  
**负责人**: 小智  
**时间**: 2026-04-21 14:50
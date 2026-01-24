# 💰 GoingLedger | 构引记账本

[![Go Version](https://img.shields.io/badge/Language-Go%201.21+-blue.svg)](https://golang.org/)
[![Fyne Version](https://img.shields.io/badge/UI-Fyne%20v2-orange.svg)](https://fyne.io/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**GoingLedger**/**构引记账本** 是一款用于记账的桌面终端应用，拥有优秀的可自定义性。它摒弃了繁琐的点击操作，通过 **智能匹配** 和 **键盘先行** 的逻辑，让你在几秒钟内完成一天的流水录入。

> **为什么选择 GoingLedger？**
> - ⚡ **快**：键盘数字键跳转，流水录入无需鼠标。
> - 🧠 **灵**：内置两层智能匹配逻辑，备注写完分类也就选好了。
> - 📊 **深**：自带饼图、趋势图，资产动态一目了然。
> - 🛠️ **可控**：全功能分类管理、匹配规则自定义、快捷按钮排序，完全按你的习惯来。

---

## ✨ 核心特性

### 1️⃣ 极速键盘流录入 (Keyboard-First)
- **数字瞬移**：在备注框输入 `1-9` 立即跳转到对应的快捷录入栏。
- **回车接力**：金额输入完按回车，自动提交并跳转到下一个快捷项，实现连续录入。
- **日期步进**：回车键、左右方向键快速切换日期，补账体验极佳。

### 2️⃣ 智能匹配引擎 (Smart Match)
- **双层逻辑**：支持“完全匹配”与“包含匹配”。
- **规则自治**：内置规则管理页面，你可以随时根据消费习惯添加、修改或删除匹配逻辑。
- **自动分类**：输入“早餐”自动选好“食品餐饮”，输入“滴滴”自动归类“交通出行”。

### 3️⃣ 深度自定义管理
- **分类树管理**：支持一级/二级分类自由增删，删除分类时自带 **数据安全迁移** 功能。
- **快捷录入配置**：自定义右侧快捷面板的按钮顺序和内容，支持拖拽级排序优化。
- **透明存储**：数据以 CSV 格式存储，规则以 JSON 存储，永不丢失，随时可以用 Excel 打开。

### 4️⃣ 可视化分析
- **桌面端原声绘图**：基于 Fyne Canvas 手绘，无需任何浏览器依赖。
- **月度/年度趋势**：清晰对比收支动态。
- **分类占比饼图**：一眼看出钱都花在哪了。

---

## 🎨 界面展示
![alt text](image.png)
应用包含六大核心标签页：
- **📝 记账操作**：主阵地，支持智能匹配与快捷录入。
- **📋 查阅分析**：全量数据搜索，支持关键词快速过滤。
- **📈 图表分析**：本月统计卡片、趋势图与饼图。
- **⚙️ 智能匹配规则**：打造属于你的大脑规则库。
- **📁 分类管理**：构建个人财务体系。
- **⚡ 快捷录入配置**：定制属于你的录入“捷径”。

---

## 🚀 快速上手

### 环境准备
- 安装 [Go](https://golang.org/doc/install) (1.21+)
- Windows 用户需配置好 C 编译器（如 [Mingw-w64](http://mingw-w64.org/)）以支持 Fyne 的图形渲染。

### 下载与运行
```bash
# 克隆仓库
......

# 直接编译并运行
go run .

# 使用我的logo编译为可执行文件(根据操作系统选择)
fyne package -os windows -icon icon.png
fyne package -os linux -icon icon.png
fyne package -os darwin -icon icon.png


# 直接编译成独立可执行文件 (Windows)
go build -ldflags "-H windowsgui" -o GoingLedger.exe .
```

---

## 目录结构

项目采用了清晰的 **“单包多文件”** 重构结构，便于二次开发：
- `ui_record.go`: 核心录入逻辑。
- `ui_chart.go`: 手绘图表逻辑。
- `ui_category.go`: 分类迁移与管理。
- `store.go`: 业务逻辑与 CSV 数据层。
- `PROJECT_STRUCTURE.md`: 详细的项目架构说明。

---

## 开源协议

本项目采用 [MIT License](LICENSE) 协议。

---

**享受记账的快感，从 GoingLedger 开始。**

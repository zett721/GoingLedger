# GoingLedger 项目文件结构说明

## 📁 当前文件结构

```
GoingLedger/
├── main.go              # 应用入口，初始化和标签页管理
├── config.go            # 全局配置（分类定义、默认规则）
├── store.go             # 数据存储层（CSV操作、分类管理）
├── rules.go             # 智能匹配规则持久化
├── quickentries.go      # 快捷录入配置管理
├── analytics.go         # 数据分析（月度统计、分类统计）
├── charts.go            # 图表绘制（Fyne Canvas）
│
│   # UI 页面 (单包结构拆分)
├── ui_common.go         # 全局UI状态与公共组件
├── ui_record.go         # 记账页面
├── ui_analysis.go       # 查阅分析页面
├── ui_chart.go          # 图表分析页面
├── ui_rules.go          # 智能匹配规则管理页面
├── ui_category.go       # 分类管理页面
├── ui_quickentry.go     # 快捷录入配置页面
│
├── old_ledger.csv       # 账本数据文件
├── rules.json           # 智能匹配规则配置
└── quickentries.json    # 快捷录入配置
```

## 📊 文件职责说明

### 核心文件

| 文件 | 职责 | 依赖 |
|------|------|------|
| `main.go` | 应用入口、窗口管理、标签页组织 | ui_*.go |
| `config.go` | 分类定义、默认规则配置 | - |
| `store.go` | CSV读写、记录CRUD、分类管理 | config.go |
| `rules.go` | 规则JSON持久化 | config.go |
| `quickentries.go` | 快捷录入JSON持久化 | - |
| `analytics.go` | 数据统计分析 | store.go |
| `charts.go` | Fyne Canvas图表绘制 | analytics.go |

### UI 页面文件

| 文件 | 职责 |
|------|------|
| `ui_common.go` | **核心**：定义全局UI组件变量 (myWindow, dateEntry等) 和 `makeStatCard` |
| `ui_record.go` | **记账页面**：数据录入、智能匹配、快捷录入、当日统计 |
| `ui_analysis.go` | **查阅分析**：全量数据搜索、过滤、汇总统计 |
| `ui_chart.go` | **图表分析**：本月统计卡片、趋势表格、分类饼图 |
| `ui_rules.go` | **规则管理**：配置完全匹配和包含匹配规则 |
| `ui_category.go` | **分类管理**：可视化管理收支分类（带数据迁移功能） |
| `ui_quickentry.go` | **快捷录入配置**：自定义快捷按钮的顺序和内容 |

### 数据文件

| 文件 | 格式 | 说明 |
|------|------|------|
| `old_ledger.csv` | CSV (UTF-8 BOM) | 账本记录数据 |
| `rules.json` | JSON | 智能匹配规则（完全匹配+包含匹配） |
| `quickentries.json` | JSON | 快捷录入按钮配置 |

## 🎹 核心交互逻辑 (Keyboard-First)

项目在 `ui_record.go` 中实现了一套极速录入方案：

1. **数字瞬移 (Numeric Jump)**：
   - 在备注框输入 `1-9` 时，系统自动清空备注并跳转焦点到对应的快捷录入框。
   - 依赖 `allQuickEntryWidgets` 全局切片索引实现。
2. **回车链条 (Return Chain)**：
   - 快捷录入框按回车完成录入后，焦点自动移向下一个快捷项。
   - 最后一个项完成后跳回第一个，实现循环闭环。
3. **焦点纠偏**：
   - 解决下拉框选择后焦点丢失或占位符消失的边界情况，确保用户始终可以通过键盘操作。

## 🎯 模块化优势

1. **易于维护**：每个 UI 页面只有 100-400 行代码，逻辑清晰。
2. **职责分离**：UI、业务逻辑、数据持久化完全解耦。
3. **扩展性强**：新增页面只需创建一个新的 `ui_*.go` 文件并在 `main.go` 中注册。
4. **单包结构**：避免了循环依赖和复杂的包导入，适合当前规模的项目。

## 📈 代码量统计

| 类型 | 文件数 | 总行数 |
|------|--------|--------|
| Go源码 | 14 | ~2600 |
| 配置文件 | 3 | 动态 |
| **总计** | 17 | ~2600+ |

## 💡 下一步优化建议

1. **添加注释**：为复杂的组件交互添加更多文档化注释。
2. **错误处理**：统一 UI 层的错误提示逻辑。
3. **单元测试**：为 `store.go` 和 `analytics.go` 中的核心逻辑编写测试。
4. **性能优化**：当 CSV 数据超过万行时，考虑引入 sqlite 数据库。

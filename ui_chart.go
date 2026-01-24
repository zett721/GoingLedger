package main

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// 构建图表分析页面
func makeChartTab() fyne.CanvasObject {
	// 当前选择的时间段（仅影响饼图）
	selectedMonths := 6
	// 当前视图模式：按月或按年
	viewMode := "month" // "month" 或 "year"

	// 统计卡片容器
	statsCards := container.NewGridWithColumns(4)

	// 趋势数据表格容器
	trendTableContainer := container.NewVBox()

	// 饼图容器
	pieChartContainer := container.NewVBox()

	// 刷新图表函数
	var refreshCharts func()
	refreshCharts = func() {
		records, err := LoadRecords()
		if err != nil {
			dialog.ShowError(err, myWindow)
			return
		}

		// 获取统计数据
		summary := GetSummary(records)

		// 更新统计卡片
		statsCards.Objects = []fyne.CanvasObject{
			makeStatCard("💰 本月收入", fmt.Sprintf("¥%.2f", summary["currentMonthIncome"]), color.RGBA{46, 204, 113, 255}),
			makeStatCard("💸 本月支出", fmt.Sprintf("¥%.2f", summary["currentMonthExpense"]), color.RGBA{231, 76, 60, 255}),
			makeStatCard("📊 本月结余", fmt.Sprintf("¥%.2f", summary["currentMonthBalance"]), color.RGBA{52, 152, 219, 255}),
			makeStatCard("💵 总资产", fmt.Sprintf("¥%.2f", summary["balance"]), color.RGBA{155, 89, 182, 255}),
		}
		statsCards.Refresh()

		// 更新趋势表格（显示全部数据）
		var trendTable *widget.Table
		if viewMode == "month" {
			// 按月显示
			monthlyData := GetMonthlyStats(records, 999)
			trendTable = widget.NewTable(
				func() (int, int) { return len(monthlyData) + 1, 4 },
				func() fyne.CanvasObject { return widget.NewLabel("template") },
				func(id widget.TableCellID, o fyne.CanvasObject) {
					label := o.(*widget.Label)
					if id.Row == 0 {
						headers := []string{"月份", "收入", "支出", "结余"}
						label.SetText(headers[id.Col])
						label.TextStyle = fyne.TextStyle{Bold: true}
					} else if id.Row-1 < len(monthlyData) {
						data := monthlyData[id.Row-1]
						switch id.Col {
						case 0:
							label.SetText(data.Month)
						case 1:
							label.SetText(fmt.Sprintf("¥%.2f", data.Income))
						case 2:
							label.SetText(fmt.Sprintf("¥%.2f", data.Expense))
						case 3:
							label.SetText(fmt.Sprintf("¥%.2f", data.Balance))
						}
						label.TextStyle = fyne.TextStyle{}
					}
				},
			)
		} else {
			// 按年显示
			yearlyData := GetYearlyStats(records)
			trendTable = widget.NewTable(
				func() (int, int) { return len(yearlyData) + 1, 4 },
				func() fyne.CanvasObject { return widget.NewLabel("template") },
				func(id widget.TableCellID, o fyne.CanvasObject) {
					label := o.(*widget.Label)
					if id.Row == 0 {
						headers := []string{"年份", "收入", "支出", "结余"}
						label.SetText(headers[id.Col])
						label.TextStyle = fyne.TextStyle{Bold: true}
					} else if id.Row-1 < len(yearlyData) {
						data := yearlyData[id.Row-1]
						switch id.Col {
						case 0:
							label.SetText(data.Month)
						case 1:
							label.SetText(fmt.Sprintf("¥%.2f", data.Income))
						case 2:
							label.SetText(fmt.Sprintf("¥%.2f", data.Expense))
						case 3:
							label.SetText(fmt.Sprintf("¥%.2f", data.Balance))
						}
						label.TextStyle = fyne.TextStyle{}
					}
				},
			)
		}

		trendTable.SetColumnWidth(0, 100)
		trendTable.SetColumnWidth(1, 120)
		trendTable.SetColumnWidth(2, 120)
		trendTable.SetColumnWidth(3, 120)

		// 创建滚动容器并设置最小尺寸
		scrollContainer := container.NewScroll(trendTable)
		scrollContainer.SetMinSize(fyne.NewSize(400, 500)) // 宽400，高500

		trendTableContainer.Objects = []fyne.CanvasObject{
			scrollContainer,
		}
		trendTableContainer.Refresh()

		// 更新饼图（受时间段选择影响）
		filteredRecords := filterRecordsByMonths(records, selectedMonths)
		categoryData := GetCategoryStats(filteredRecords)

		pieChart := DrawPieChart(categoryData)
		pieChartContainer.Objects = []fyne.CanvasObject{
			pieChart,
		}
		pieChartContainer.Refresh()

	}

	// 时间段选择器（仅影响饼图）
	timeSelect := widget.NewSelect([]string{"最近3个月", "最近6个月", "最近12个月", "全部"}, func(s string) {
		switch s {
		case "最近3个月":
			selectedMonths = 3
		case "最近6个月":
			selectedMonths = 6
		case "最近12个月":
			selectedMonths = 12
		case "全部":
			selectedMonths = 999
		}
		refreshCharts()
	})
	timeSelect.SetSelected("最近6个月")

	// 视图切换按钮
	viewToggle := widget.NewSelect([]string{"按月查看", "按年查看"}, func(s string) {
		if s == "按月查看" {
			viewMode = "month"
		} else {
			viewMode = "year"
		}
		refreshCharts()
	})
	viewToggle.SetSelected("按月查看")

	// 刷新按钮
	refreshBtn := widget.NewButtonWithIcon("刷新", theme.ViewRefreshIcon(), func() {
		refreshCharts()
	})

	// 顶部控制栏
	topBar := container.NewVBox(
		widget.NewLabelWithStyle("📈 图表分析", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		container.NewHBox(
			widget.NewLabel("趋势表格:"),
			viewToggle,
			widget.NewLabel("  饼图范围:"),
			timeSelect,
			refreshBtn,
		),
		widget.NewSeparator(),
	)

	// 统计卡片区域
	statsSection := container.NewVBox(
		widget.NewLabelWithStyle("📊 本月统计", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		statsCards,
		widget.NewSeparator(),
	)

	// 左侧：趋势表格
	leftPanel := container.NewVBox(
		widget.NewLabelWithStyle("📈 收支趋势", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		trendTableContainer,
	)

	// 右侧：饼图
	rightPanel := container.NewVBox(
		widget.NewLabelWithStyle("🥧 支出分类占比", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		pieChartContainer,
	)

	// 左右分栏布局
	splitPanel := container.NewHSplit(leftPanel, rightPanel)
	splitPanel.SetOffset(0.5) // 左右各占50%

	// 主内容区域
	mainContent := container.NewVBox(
		statsSection,
		splitPanel,
	)

	// 初始加载数据
	refreshCharts()

	return container.NewBorder(topBar, nil, nil, nil, mainContent)
}

package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
)

func main() {
	// 1. 初始化应用
	myApp = app.NewWithID("com.goingledger.app")
	myWindow = myApp.NewWindow("GoingLedger构引记账本")
	myWindow.Resize(fyne.NewSize(1100, 750))

	if err := InitLedgerFile(); err != nil {
		dialog.ShowError(err, myWindow)
	}
	if err := InitRules(); err != nil {
		dialog.ShowError(err, myWindow)
	}
	if err := InitQuickEntries(); err != nil {
		dialog.ShowError(err, myWindow)
	}

	// 2. 构建主要页面
	recordContent := makeRecordTab()
	analysisContent := makeAnalysisTab()
	chartContent := makeChartTab()
	rulesContent := makeRulesTab()
	categoryContent := makeCategoryTab()
	quickEntryContent := makeQuickEntryTab() // 快捷录入配置页面

	syncContent := makeSyncTab()

	tabs := container.NewAppTabs(
		container.NewTabItemWithIcon(" 记账", theme.DocumentCreateIcon(), recordContent),
		container.NewTabItemWithIcon(" 查阅分析", theme.InfoIcon(), analysisContent),
		container.NewTabItemWithIcon(" 图表分析", theme.VisibilityIcon(), chartContent),
		container.NewTabItemWithIcon(" 智能匹配规则", theme.SettingsIcon(), rulesContent),
		container.NewTabItemWithIcon(" 分类管理", theme.FolderIcon(), categoryContent),
		container.NewTabItemWithIcon(" 快捷录入", theme.ContentAddIcon(), quickEntryContent),
		container.NewTabItemWithIcon(" 同步同步", theme.ViewRefreshIcon(), syncContent),
	)

	tabs.OnSelected = func(t *container.TabItem) {
		switch t.Text {
		case " 查阅分析":
			if refreshAnalysisTable != nil {
				refreshAnalysisTable()
			}
		case " 记账":
			if refreshRecordTable != nil {
				refreshRecordTable()
			}
		case " 图表分析":
			// 图表页面在切换时通常也需要刷新
		}
	}

	myWindow.SetContent(tabs)
	myWindow.ShowAndRun()
}

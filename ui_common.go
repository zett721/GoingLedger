package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// 全局状态组件
var (
	myApp        fyne.App
	myWindow     fyne.Window
	dateEntry    *widget.Entry
	typeSelect   *widget.Select
	catSelect    *widget.Select
	subCatSelect *widget.Select
	amountEntry  *widget.Entry
	noteEntry    *widget.Entry
	accountEntry *widget.Entry
	bookEntry    *widget.Entry

	// 数据刷新回调
	refreshRecordTable   func()
	refreshAnalysisTable func()
	refreshQuickEntries  func() // 刷新快捷录入按钮

	// 保存快捷录入输入框的引用，用于快捷键跳转
	allQuickEntryWidgets []*widget.Entry
)

// 创建统计卡片
func makeStatCard(title, value string, bgColor color.Color) fyne.CanvasObject {
	// 背景
	bg := canvas.NewRectangle(bgColor)

	// 标题
	titleLabel := canvas.NewText(title, color.White)
	titleLabel.TextSize = 12
	titleLabel.Alignment = fyne.TextAlignCenter

	// 数值
	valueLabel := canvas.NewText(value, color.White)
	valueLabel.TextSize = 18
	valueLabel.TextStyle = fyne.TextStyle{Bold: true}
	valueLabel.Alignment = fyne.TextAlignCenter

	// 布局
	content := container.NewVBox(
		container.NewCenter(titleLabel),
		container.NewCenter(valueLabel),
	)

	return container.NewStack(bg, container.NewPadded(content))
}

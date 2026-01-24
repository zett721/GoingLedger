package main

import (
	"fmt"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// 构建查阅分析页面
func makeAnalysisTab() fyne.CanvasObject {
	statLabel := widget.NewLabel("")
	statLabel.TextStyle = fyne.TextStyle{Bold: true}

	searchEntry := widget.NewEntry()
	searchEntry.PlaceHolder = "🔍 搜索 备注/分类..."

	var tableData []Record
	table := widget.NewTable(
		func() (int, int) {
			return len(tableData) + 1, 6
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("Cell Content")
		},
		func(i widget.TableCellID, o fyne.CanvasObject) {
			label := o.(*widget.Label)
			label.TextStyle = fyne.TextStyle{}
			label.Alignment = fyne.TextAlignLeading

			if i.Row == 0 {
				headers := []string{"日期", "类型", "金额", "一级", "二级", "备注"}
				if i.Col < len(headers) {
					label.SetText(headers[i.Col])
					label.TextStyle = fyne.TextStyle{Bold: true}
					if i.Col == 2 {
						label.Alignment = fyne.TextAlignTrailing
					} else if i.Col < 5 {
						label.Alignment = fyne.TextAlignCenter
					}
				}
				return
			}
			if i.Row-1 >= len(tableData) {
				return
			}
			r := tableData[i.Row-1]
			switch i.Col {
			case 0:
				label.SetText(r.Date)
				label.Alignment = fyne.TextAlignCenter
			case 1:
				label.SetText(r.Type)
				label.Alignment = fyne.TextAlignCenter
			case 2:
				label.SetText(fmt.Sprintf("%.2f", r.Amount))
				label.Alignment = fyne.TextAlignTrailing
			case 3:
				label.SetText(r.Category)
				label.Alignment = fyne.TextAlignLeading
			case 4:
				label.SetText(r.SubCategory)
				label.Alignment = fyne.TextAlignLeading
			case 5:
				label.SetText(r.Note)
				label.Alignment = fyne.TextAlignLeading
			}
		},
	)
	table.SetColumnWidth(0, 120)
	table.SetColumnWidth(1, 50)
	table.SetColumnWidth(2, 90)
	table.SetColumnWidth(3, 100)
	table.SetColumnWidth(4, 100)
	table.SetColumnWidth(5, 300)

	refreshAnalysisTable = func() {
		allRecords, err := LoadRecords()
		if err == nil {
			query := strings.ToLower(searchEntry.Text)
			var filtered []Record

			var totalIn, totalOut float64
			for _, r := range allRecords {
				if query == "" ||
					strings.Contains(strings.ToLower(r.Note), query) ||
					strings.Contains(strings.ToLower(r.Category), query) ||
					strings.Contains(strings.ToLower(r.SubCategory), query) {

					filtered = append(filtered, r)

					if r.Type == "收入" {
						totalIn += r.Amount
					} else {
						totalOut += r.Amount
					}
				}
			}

			statLabel.SetText(fmt.Sprintf("💰 收入: ¥%.2f   💸 支出: ¥%.2f   (共 %d 条)", totalIn, totalOut, len(filtered)))

			sort.SliceStable(filtered, func(i, j int) bool {
				if filtered[i].Date != filtered[j].Date {
					return filtered[i].Date > filtered[j].Date
				}
				return filtered[i].ID > filtered[j].ID
			})
			tableData = filtered
			table.Refresh()
		}
	}

	searchEntry.OnChanged = func(s string) {
		refreshAnalysisTable()
	}

	topBox := container.NewVBox(
		widget.NewLabelWithStyle("📊 全量流水查阅", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		container.NewPadded(searchEntry),
		container.NewCenter(statLabel),
		widget.NewSeparator(),
	)

	return container.NewBorder(topBox, nil, nil, nil, table)
}

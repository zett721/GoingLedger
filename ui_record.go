package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// 构建记账页面
func makeRecordTab() fyne.CanvasObject {
	// ===========================
	// 组件初始化
	// ===========================

	dateEntry = widget.NewEntry()
	// UI上只显示日期部分 YYYY-MM-DD，方便过滤
	dateEntry.SetText(time.Now().Format("2006-01-02"))
	dateEntry.PlaceHolder = "YYYY-MM-DD"

	// 回车键：日期加一天
	dateEntry.OnSubmitted = func(s string) {
		currentDate, err := time.Parse("2006-01-02", s)
		if err != nil {
			// 如果解析失败，使用今天
			currentDate = time.Now()
		}
		// 加一天
		newDate := currentDate.AddDate(0, 0, 1)
		dateEntry.SetText(newDate.Format("2006-01-02"))
	}

	dateEntry.OnChanged = func(s string) {
		if refreshRecordTable != nil {
			refreshRecordTable()
		}
	}

	// 标志位：防止代码更新触发自动逻辑
	var isProgrammaticUpdate bool

	typeSelect = widget.NewSelect([]string{"支出", "收入"}, nil)
	typeSelect.SetSelected("支出")

	catSelect = widget.NewSelect([]string{}, nil)
	subCatSelect = widget.NewSelect([]string{}, nil)

	// 更新分类逻辑
	updateCategories := func() {
		currentType := typeSelect.Selected
		var options []string
		if currentType == "支出" {
			options = GetMapKeys(ExpenseCategories)
		} else {
			options = GetMapKeys(IncomeCategories)
		}
		sort.Strings(options)
		catSelect.Options = options
		catSelect.Refresh()

		isProgrammaticUpdate = true
		if len(options) > 0 {
			catSelect.SetSelected(options[0])
		} else {
			catSelect.SetSelected("")
		}
		isProgrammaticUpdate = false
	}

	updateSubCategories := func() {
		currentCat := catSelect.Selected
		var subOptions []string
		var ok bool

		if typeSelect.Selected == "支出" {
			subOptions, ok = ExpenseCategories[currentCat]
		} else {
			subOptions, ok = IncomeCategories[currentCat]
		}

		if !ok {
			subOptions = []string{}
		}

		subCatSelect.Options = subOptions
		subCatSelect.Refresh()

		// 强制不自动选择子分类，让用户手动选择以触发 OnChanged
		subCatSelect.Selected = ""
		subCatSelect.Refresh()
	}

	typeSelect.OnChanged = func(s string) { updateCategories() }

	catSelect.OnChanged = func(s string) {
		updateSubCategories()
		// 手动选择一级分类后，自动跳转焦点到二级分类
		if !isProgrammaticUpdate {
			myWindow.Canvas().Focus(subCatSelect)
		}
	}

	// 延迟初始化分类，确保UI构建完成
	updateCategories()

	amountEntry = widget.NewEntry()
	amountEntry.PlaceHolder = "金额 (回车提交)"
	noteEntry = widget.NewEntry()
	noteEntry.PlaceHolder = "输入备注 (智能匹配)"
	accountEntry = widget.NewEntry()
	accountEntry.PlaceHolder = "账户"
	bookEntry = widget.NewEntry()
	bookEntry.PlaceHolder = "账本"

	// ===========================
	// 表格逻辑 (当日流水)
	// ===========================
	var tableData []Record
	table := widget.NewTable(
		func() (int, int) {
			return len(tableData) + 1, 7 // +1 for header, +1 for delete btn
		},
		func() fyne.CanvasObject {
			label := widget.NewLabel("")
			entry := widget.NewEntry()
			btn := widget.NewButtonWithIcon("", theme.DeleteIcon(), nil)
			return container.NewStack(label, entry, btn)
		},
		func(i widget.TableCellID, o fyne.CanvasObject) {
			stack := o.(*fyne.Container)
			label := stack.Objects[0].(*widget.Label)
			entry := stack.Objects[1].(*widget.Entry)
			btn := stack.Objects[2].(*widget.Button)

			label.Hide()
			entry.Hide()
			btn.Hide()
			// 重置基础样式，防止回收污染
			label.TextStyle = fyne.TextStyle{}
			label.Alignment = fyne.TextAlignLeading

			if i.Row == 0 {
				label.Show()
				headers := []string{"日期", "类型", "金额", "一级", "二级", "备注", "操作"}
				if i.Col < len(headers) {
					label.SetText(headers[i.Col])
					label.TextStyle = fyne.TextStyle{Bold: true}
					if i.Col == 2 {
						label.Alignment = fyne.TextAlignTrailing
					} else if i.Col < 5 || i.Col == 6 {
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
				label.Show()
				label.SetText(r.Date)
				label.Alignment = fyne.TextAlignCenter
			case 1:
				label.Show()
				label.SetText(r.Type)
				label.Alignment = fyne.TextAlignCenter
			case 2: // 金额 (可编辑)
				entry.Show()
				entry.SetText(fmt.Sprintf("%.2f", r.Amount))
				entry.OnSubmitted = func(s string) {
					val, err := strconv.ParseFloat(s, 64)
					if err != nil {
						return
					}
					val = func(x float64) float64 {
						if x < 0 {
							return -x
						}
						return x
					}(val)
					r.Amount = val
					if err := UpdateRecord(r.ID, r); err != nil {
						dialog.ShowError(err, myWindow)
					}
					refreshRecordTable()
				}
			case 3:
				label.Show()
				label.SetText(r.Category)
				label.Alignment = fyne.TextAlignCenter
			case 4:
				label.Show()
				label.SetText(r.SubCategory)
				label.Alignment = fyne.TextAlignCenter
			case 5: // 备注 (可编辑)
				entry.Show()
				entry.SetText(r.Note)
				entry.OnSubmitted = func(s string) {
					r.Note = s
					if err := UpdateRecord(r.ID, r); err != nil {
						dialog.ShowError(err, myWindow)
					}
					refreshRecordTable()
				}
			case 6:
				btn.Show()
				btn.OnTapped = func() {
					dialog.ShowConfirm("删除确认", fmt.Sprintf("确定要删除这条 %s 的记录吗？", r.Note), func(b bool) {
						if b {
							if err := DeleteRecord(r.ID); err != nil {
								dialog.ShowError(err, myWindow)
							} else {
								refreshRecordTable()
							}
						}
					}, myWindow)
				}
			}
		},
	)
	table.SetColumnWidth(0, 110)
	table.SetColumnWidth(1, 45)
	table.SetColumnWidth(2, 85)
	table.SetColumnWidth(3, 85)
	table.SetColumnWidth(4, 85)
	table.SetColumnWidth(5, 200)
	table.SetColumnWidth(6, 40)

	// 当日统计标签
	dailyStatLabel := widget.NewLabel("")

	refreshRecordTable = func() {
		allRecords, err := LoadRecords()
		if err == nil {
			currentDate := dateEntry.Text
			var filtered []Record
			var dailyIncome, dailyExpense float64

			for _, r := range allRecords {
				if strings.HasPrefix(r.Date, currentDate) {
					filtered = append(filtered, r)
					// 统计当日收支
					if r.Type == "收入" {
						dailyIncome += r.Amount
					} else {
						dailyExpense += -r.Amount // 支出是负数，转为正数
					}
				}
			}
			sort.SliceStable(filtered, func(i, j int) bool {
				if filtered[i].Date != filtered[j].Date {
					return filtered[i].Date > filtered[j].Date
				}
				return filtered[i].ID > filtered[j].ID
			})
			tableData = filtered
			table.Refresh()

			// 更新统计标签
			dailyBalance := dailyIncome - dailyExpense
			balanceColor := "📊"
			if dailyBalance > 0 {
				balanceColor = "💰"
			} else if dailyBalance < 0 {
				balanceColor = "💸"
			}
			dailyStatLabel.SetText(fmt.Sprintf("%s 收入: ¥%.2f  |  支出: ¥%.2f  |  结余: ¥%.2f",
				balanceColor, dailyIncome, dailyExpense, dailyBalance))
		}
	}

	// ===========================
	// 提交逻辑
	// ===========================
	submitRecord := func() {
		amtStr := amountEntry.Text
		if amtStr == "" {
			return
		}
		amt, err := strconv.ParseFloat(amtStr, 64)
		if err != nil {
			dialog.ShowError(fmt.Errorf("请输入有效金额"), myWindow)
			return
		}

		rec := Record{
			Date:        dateEntry.Text,
			Type:        typeSelect.Selected,
			Amount:      amt,
			Category:    catSelect.Selected,
			SubCategory: subCatSelect.Selected,
			Account:     accountEntry.Text,
			Book:        bookEntry.Text,
			Note:        noteEntry.Text,
		}

		if err := AddRecord(rec); err != nil {
			dialog.ShowError(err, myWindow)
		} else {
			amountEntry.SetText("")
			noteEntry.SetText("")
			refreshRecordTable()
			myWindow.Canvas().Focus(noteEntry)
		}
	}

	amountEntry.OnSubmitted = func(s string) { submitRecord() }
	submitBtn := widget.NewButtonWithIcon("提交记录", theme.DocumentSaveIcon(), submitRecord)
	submitBtn.Importance = widget.HighImportance

	subCatSelect.OnChanged = func(s string) {
		if s == "" {
			return
		}
		if !isProgrammaticUpdate {
			if amountEntry.Text != "" {
				submitRecord()
			} else {
				myWindow.Canvas().Focus(amountEntry)
			}
		}
	}

	// 备注框变更逻辑
	noteEntry.OnChanged = func(text string) {
		if isProgrammaticUpdate {
			return
		}

		// 1. 数字快捷键跳转 (仅当输入第一个字符且为 1-9 时触发)
		// 使用 strings.TrimSpace 确保没有隐藏干扰
		if len(text) == 1 && text[0] >= '1' && text[0] <= '9' {
			idx := int(text[0] - '1')
			if idx < len(allQuickEntryWidgets) {
				isProgrammaticUpdate = true
				noteEntry.SetText("") // 立即清除
				isProgrammaticUpdate = false

				myWindow.Canvas().Focus(allQuickEntryWidgets[idx])
				return
			}
		}

		// 2. 空白检查，确保占位符显示 (如果全是空格，重置为空字符)
		if text != "" && strings.TrimSpace(text) == "" {
			isProgrammaticUpdate = true
			noteEntry.SetText("")
			isProgrammaticUpdate = false
			return
		}

		if text == "" {
			return
		}

		// 3. 智能匹配逻辑
		cat, sub, tp, found := SmartMatch(text)
		if found {
			isProgrammaticUpdate = true
			typeSelect.SetSelected(tp)
			catSelect.SetSelected(cat)
			updateSubCategories()
			subCatSelect.SetSelected(sub)
			isProgrammaticUpdate = false
		}
	}

	// ===========================
	// 布局构建
	// ===========================

	quickContainer := container.NewVBox(
		widget.NewLabelWithStyle("⚡ 快速录入", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewSeparator(),
	)

	// 刷新快捷录入按钮
	refreshQuickEntries = func() {
		// 清空容器，保留标题 and 分隔符
		quickContainer.Objects = quickContainer.Objects[:2]

		// 重置全局引用列表
		allQuickEntryWidgets = nil

		// 1. 先创建所有输入框并存入列表，以便实现焦点跳转
		type entryWithInfo struct {
			entry *widget.Entry
			item  QuickEntry
		}
		var entries []entryWithInfo
		for _, q := range QuickEntriesConfig {
			e := widget.NewEntry()
			e.PlaceHolder = "金额"
			entries = append(entries, entryWithInfo{entry: e, item: q})

			// 同步到全局列表
			allQuickEntryWidgets = append(allQuickEntryWidgets, e)
		}

		// 2. 为每个输入框绑定逻辑并添加到容器
		for i := range entries {
			idx := i
			curr := entries[idx]

			curr.entry.OnSubmitted = func(s string) {
				sAmt := curr.entry.Text
				if sAmt == "" {
					return
				}
				amt, err := strconv.ParseFloat(sAmt, 64)
				if err != nil {
					return
				}
				rec := Record{
					Date:        dateEntry.Text,
					Type:        curr.item.Type,
					Amount:      amt,
					Category:    curr.item.Category,
					SubCategory: curr.item.SubCategory,
					Note:        curr.item.Name,
				}
				if err := AddRecord(rec); err == nil {
					curr.entry.SetText("")
					refreshRecordTable()

					// 跳转到下一个焦点
					if idx+1 < len(entries) {
						myWindow.Canvas().Focus(entries[idx+1].entry)
					} else {
						// 最后一个跳转回第一个
						myWindow.Canvas().Focus(entries[0].entry)
					}
				}
			}

			row := container.NewBorder(nil, nil, widget.NewLabel(curr.item.Name), nil, curr.entry)
			quickContainer.Add(row)
			quickContainer.Add(widget.NewSeparator())
		}
		quickContainer.Refresh()
	}

	// 初始化快捷录入按钮
	refreshQuickEntries()

	formGrid := container.NewGridWithColumns(4,
		typeSelect, catSelect, subCatSelect,
	)

	splitInput := container.NewHSplit(noteEntry, amountEntry)
	splitInput.SetOffset(0.70)

	// 日期加减按钮
	prevDayBtn := widget.NewButtonWithIcon("", theme.NavigateBackIcon(), func() {
		currentDate, err := time.Parse("2006-01-02", dateEntry.Text)
		if err != nil {
			currentDate = time.Now()
		}
		newDate := currentDate.AddDate(0, 0, -1) // 减一天
		dateEntry.SetText(newDate.Format("2006-01-02"))
	})

	nextDayBtn := widget.NewButtonWithIcon("", theme.NavigateNextIcon(), func() {
		currentDate, err := time.Parse("2006-01-02", dateEntry.Text)
		if err != nil {
			currentDate = time.Now()
		}
		newDate := currentDate.AddDate(0, 0, 1) // 加一天
		dateEntry.SetText(newDate.Format("2006-01-02"))
	})

	// 今天按钮
	todayBtn := widget.NewButton("今天", func() {
		dateEntry.SetText(time.Now().Format("2006-01-02"))
	})

	// 日期控制区域
	dateControl := container.NewBorder(
		nil, nil,
		widget.NewLabel("日期: "),
		container.NewHBox(prevDayBtn, nextDayBtn, todayBtn),
		dateEntry,
	)

	inputArea := container.NewVBox(
		widget.NewLabelWithStyle("📝 记账操作", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		dateControl,
		splitInput,
		formGrid,
		container.NewGridWithColumns(2, accountEntry, bookEntry),
		submitBtn,
		widget.NewSeparator(),
		widget.NewLabelWithStyle("📅 当日流水", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		dailyStatLabel,
	)

	mainContent := container.NewBorder(inputArea, nil, nil, nil, table)

	split := container.NewHSplit(
		container.NewPadded(quickContainer),
		container.NewPadded(mainContent),
	)
	split.SetOffset(0.20)

	refreshRecordTable()
	return split
}

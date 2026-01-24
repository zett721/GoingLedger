package main

import (
	"fmt"
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// 构建快捷录入配置页面
func makeQuickEntryTab() fyne.CanvasObject {
	// 快捷录入列表容器
	entryList := container.NewVBox()

	// 新增快捷录入表单
	nameEntry := widget.NewEntry()
	nameEntry.PlaceHolder = "按钮名称（如：早餐）"

	typeSel := widget.NewSelect([]string{"支出", "收入"}, nil)
	typeSel.SetSelected("支出")

	catSel := widget.NewSelect([]string{}, nil)
	subCatSel := widget.NewSelect([]string{}, nil)

	// 更新分类选择器
	updateCats := func() {
		var options []string
		if typeSel.Selected == "支出" {
			options = GetMapKeys(ExpenseCategories)
		} else {
			options = GetMapKeys(IncomeCategories)
		}
		sort.Strings(options)
		catSel.Options = options
		if len(options) > 0 {
			catSel.SetSelected(options[0])
		}
		catSel.Refresh()
	}
	typeSel.OnChanged = func(s string) { updateCats() }

	catSel.OnChanged = func(s string) {
		var subOptions []string
		if typeSel.Selected == "支出" {
			subOptions = ExpenseCategories[s]
		} else {
			subOptions = IncomeCategories[s]
		}
		subCatSel.Options = subOptions
		if len(subOptions) > 0 {
			subCatSel.SetSelected(subOptions[0])
		} else {
			subCatSel.SetSelected("")
		}
		subCatSel.Refresh()
	}
	updateCats()

	// 刷新列表
	var refreshList func()
	refreshList = func() {
		entryList.Objects = nil
		entryList.Add(widget.NewLabelWithStyle("⚡ 快捷录入按钮配置", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
		entryList.Add(widget.NewLabel("提示：按钮将按此顺序显示在记账页面"))

		for i, entry := range QuickEntriesConfig {
			idx := i
			e := entry

			// 按钮行
			upBtn := widget.NewButtonWithIcon("", theme.MoveUpIcon(), func() {
				MoveQuickEntryUp(idx)
				SaveQuickEntries()
				refreshList()
				if refreshQuickEntries != nil {
					refreshQuickEntries()
				}
			})
			if idx == 0 {
				upBtn.Disable()
			}

			downBtn := widget.NewButtonWithIcon("", theme.MoveDownIcon(), func() {
				MoveQuickEntryDown(idx)
				SaveQuickEntries()
				refreshList()
				if refreshQuickEntries != nil {
					refreshQuickEntries()
				}
			})
			if idx == len(QuickEntriesConfig)-1 {
				downBtn.Disable()
			}

			delBtn := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
				DeleteQuickEntry(idx)
				SaveQuickEntries()
				refreshList()
				if refreshQuickEntries != nil {
					refreshQuickEntries()
				}
			})

			entryList.Add(container.NewBorder(nil, nil,
				container.NewHBox(upBtn, downBtn),
				delBtn,
				widget.NewLabel(fmt.Sprintf("%d. [%s] %s → %s / %s",
					idx+1, e.Type, e.Name, e.Category, e.SubCategory))))
		}
	}

	// 添加按钮
	addBtn := widget.NewButton("添加快捷录入", func() {
		if nameEntry.Text == "" || catSel.Selected == "" || subCatSel.Selected == "" {
			return
		}
		entry := QuickEntry{
			Name:        nameEntry.Text,
			Category:    catSel.Selected,
			SubCategory: subCatSel.Selected,
			Type:        typeSel.Selected,
		}
		AddQuickEntry(entry)
		SaveQuickEntries()
		nameEntry.SetText("")
		refreshList()
		if refreshQuickEntries != nil {
			refreshQuickEntries()
		}
	})

	refreshList()

	// 布局
	form := container.NewVBox(
		widget.NewLabelWithStyle("➕ 新增快捷录入按钮", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		nameEntry,
		container.NewGridWithColumns(3, typeSel, catSel, subCatSel),
		addBtn,
		widget.NewSeparator(),
	)

	scrollList := container.NewScroll(entryList)
	return container.NewBorder(form, nil, nil, nil, scrollList)
}

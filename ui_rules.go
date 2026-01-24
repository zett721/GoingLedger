package main

import (
	"fmt"
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// 构建智能匹配规则管理页面
func makeRulesTab() fyne.CanvasObject {
	// UI 组件引用
	exactList := container.NewVBox()
	containsList := container.NewVBox()

	// 规则添加表单
	keyEntry := widget.NewEntry()
	keyEntry.PlaceHolder = "关键字"

	typeSel := widget.NewSelect([]string{"支出", "收入"}, nil)
	typeSel.SetSelected("支出")

	catSel := widget.NewSelect([]string{}, nil)
	subCatSel := widget.NewSelect([]string{}, nil)

	// 更新分类逻辑 (复用)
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

	// 刷新列表显示
	var refreshLists func()
	refreshLists = func() {
		exactList.Objects = nil
		containsList.Objects = nil

		// 完全匹配列表
		exactList.Add(widget.NewLabelWithStyle("🔹 完全匹配 (备注完全等于关键字时生效)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
		keys := make([]string, 0, len(ExactRules))
		for k := range ExactRules {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			rule := ExactRules[k]
			rowKey := k
			delBtn := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
				delete(ExactRules, rowKey)
				SaveRules()
				refreshLists()
			})
			exactList.Add(container.NewBorder(nil, nil, nil, delBtn,
				widget.NewLabel(fmt.Sprintf("[%s] %s -> %s / %s", rule[2], rowKey, rule[0], rule[1]))))
		}

		// 包含匹配列表
		containsList.Add(widget.NewLabelWithStyle("🔸 包含匹配 (备注中包含关键字时生效)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
		cKeys := make([]string, 0, len(ContainsRules))
		for k := range ContainsRules {
			cKeys = append(cKeys, k)
		}
		sort.Strings(cKeys)
		for _, k := range cKeys {
			rule := ContainsRules[k]
			rowKey := k
			delBtn := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
				delete(ContainsRules, rowKey)
				SaveRules()
				refreshLists()
			})
			containsList.Add(container.NewBorder(nil, nil, nil, delBtn,
				widget.NewLabel(fmt.Sprintf("[%s] *%s* -> %s / %s", rule[2], rowKey, rule[0], rule[1]))))
		}
	}

	// 添加按钮
	addExactBtn := widget.NewButton("添加为完全匹配", func() {
		if keyEntry.Text == "" {
			return
		}
		ExactRules[keyEntry.Text] = RuleDef{catSel.Selected, subCatSel.Selected, typeSel.Selected}
		SaveRules()
		refreshLists()
	})

	addContainsBtn := widget.NewButton("添加为包含匹配", func() {
		if keyEntry.Text == "" {
			return
		}
		ContainsRules[keyEntry.Text] = RuleDef{catSel.Selected, subCatSel.Selected, typeSel.Selected}
		SaveRules()
		refreshLists()
	})

	refreshLists()

	// 布局
	form := container.NewVBox(
		widget.NewLabelWithStyle("➕ 新增匹配规则", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		keyEntry,
		container.NewGridWithColumns(3, typeSel, catSel, subCatSel),
		container.NewGridWithColumns(2, addExactBtn, addContainsBtn),
		widget.NewSeparator(),
	)

	scrollLists := container.NewScroll(container.NewVBox(exactList, widget.NewSeparator(), containsList))
	return container.NewBorder(form, nil, nil, nil, scrollLists)
}

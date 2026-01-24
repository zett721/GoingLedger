package main

import (
	"fmt"
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// 构建分类管理页面
func makeCategoryTab() fyne.CanvasObject {
	// 分类列表容器
	expenseCatList := container.NewVBox()
	incomeCatList := container.NewVBox()

	// 新增分类表单
	newCatEntry := widget.NewEntry()
	newCatEntry.PlaceHolder = "新分类名称"

	newSubCatEntry := widget.NewEntry()
	newSubCatEntry.PlaceHolder = "新二级分类名称"

	catTypeSel := widget.NewSelect([]string{"支出", "收入"}, nil)
	catTypeSel.SetSelected("支出")

	parentCatSel := widget.NewSelect([]string{}, nil)

	// 更新父分类选择器
	updateParentCats := func() {
		var options []string
		if catTypeSel.Selected == "支出" {
			options = GetMapKeys(ExpenseCategories)
		} else {
			options = GetMapKeys(IncomeCategories)
		}
		sort.Strings(options)
		parentCatSel.Options = options
		if len(options) > 0 {
			parentCatSel.SetSelected(options[0])
		}
		parentCatSel.Refresh()
	}
	catTypeSel.OnChanged = func(s string) { updateParentCats() }

	// 刷新分类列表
	var refreshLists func()
	refreshLists = func() {
		expenseCatList.Objects = nil
		incomeCatList.Objects = nil

		// 支出分类列表
		expenseCatList.Add(widget.NewLabelWithStyle("💸 支出分类", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
		expKeys := GetMapKeys(ExpenseCategories)
		sort.Strings(expKeys)
		for _, cat := range expKeys {
			catName := cat
			subs := ExpenseCategories[cat]

			// 一级分类行
			delCatBtn := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
				// 检查是否有记录
				records, _ := LoadRecords()
				hasRecords := false
				for _, r := range records {
					if r.Category == catName && r.Type == "支出" {
						hasRecords = true
						break
					}
				}

				if hasRecords {
					// 弹出对话框选择目标分类
					targetCatSel := widget.NewSelect(GetMapKeys(ExpenseCategories), nil)
					dialog.ShowCustomConfirm("迁移数据", "确定", "取消",
						container.NewVBox(
							widget.NewLabel(fmt.Sprintf("分类 [%s] 下有记录，请选择目标分类：", catName)),
							targetCatSel,
						),
						func(ok bool) {
							if ok && targetCatSel.Selected != "" && targetCatSel.Selected != catName {
								if err := DeleteCategory("支出", catName, targetCatSel.Selected); err != nil {
									dialog.ShowError(err, myWindow)
								} else {
									refreshLists()
								}
							}
						}, myWindow)
				} else {
					// 直接删除
					if err := DeleteCategory("支出", catName, ""); err != nil {
						dialog.ShowError(err, myWindow)
					} else {
						refreshLists()
					}
				}
			})

			expenseCatList.Add(container.NewBorder(nil, nil, nil, delCatBtn,
				widget.NewLabelWithStyle(fmt.Sprintf("📁 %s (%d个二级分类)", catName, len(subs)), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})))

			// 二级分类
			for _, sub := range subs {
				subName := sub
				delSubBtn := widget.NewButtonWithIcon("", theme.ContentRemoveIcon(), func() {
					// 检查是否有记录
					records, _ := LoadRecords()
					hasRecords := false
					for _, r := range records {
						if r.Category == catName && r.SubCategory == subName && r.Type == "支出" {
							hasRecords = true
							break
						}
					}

					if hasRecords {
						// 弹出对话框选择目标二级分类
						targetSubSel := widget.NewSelect(ExpenseCategories[catName], nil)
						dialog.ShowCustomConfirm("迁移数据", "确定", "取消",
							container.NewVBox(
								widget.NewLabel(fmt.Sprintf("二级分类 [%s/%s] 下有记录，请选择目标二级分类：", catName, subName)),
								targetSubSel,
							),
							func(ok bool) {
								if ok && targetSubSel.Selected != "" && targetSubSel.Selected != subName {
									if err := DeleteSubCategory("支出", catName, subName, targetSubSel.Selected); err != nil {
										dialog.ShowError(err, myWindow)
									} else {
										refreshLists()
									}
								}
							}, myWindow)
					} else {
						// 直接删除
						if err := DeleteSubCategory("支出", catName, subName, ""); err != nil {
							dialog.ShowError(err, myWindow)
						} else {
							refreshLists()
						}
					}
				})
				expenseCatList.Add(container.NewBorder(nil, nil, widget.NewLabel("    "), delSubBtn,
					widget.NewLabel(fmt.Sprintf("└─ %s", subName))))
			}
		}

		// 收入分类列表
		incomeCatList.Add(widget.NewLabelWithStyle("💰 收入分类", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
		incKeys := GetMapKeys(IncomeCategories)
		sort.Strings(incKeys)
		for _, cat := range incKeys {
			catName := cat
			subs := IncomeCategories[cat]

			delCatBtn := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
				records, _ := LoadRecords()
				hasRecords := false
				for _, r := range records {
					if r.Category == catName && r.Type == "收入" {
						hasRecords = true
						break
					}
				}

				if hasRecords {
					targetCatSel := widget.NewSelect(GetMapKeys(IncomeCategories), nil)
					dialog.ShowCustomConfirm("迁移数据", "确定", "取消",
						container.NewVBox(
							widget.NewLabel(fmt.Sprintf("分类 [%s] 下有记录，请选择目标分类：", catName)),
							targetCatSel,
						),
						func(ok bool) {
							if ok && targetCatSel.Selected != "" && targetCatSel.Selected != catName {
								if err := DeleteCategory("收入", catName, targetCatSel.Selected); err != nil {
									dialog.ShowError(err, myWindow)
								} else {
									refreshLists()
								}
							}
						}, myWindow)
				} else {
					if err := DeleteCategory("收入", catName, ""); err != nil {
						dialog.ShowError(err, myWindow)
					} else {
						refreshLists()
					}
				}
			})

			incomeCatList.Add(container.NewBorder(nil, nil, nil, delCatBtn,
				widget.NewLabelWithStyle(fmt.Sprintf("📁 %s (%d个二级分类)", catName, len(subs)), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})))

			for _, sub := range subs {
				subName := sub
				delSubBtn := widget.NewButtonWithIcon("", theme.ContentRemoveIcon(), func() {
					records, _ := LoadRecords()
					hasRecords := false
					for _, r := range records {
						if r.Category == catName && r.SubCategory == subName && r.Type == "收入" {
							hasRecords = true
							break
						}
					}

					if hasRecords {
						targetSubSel := widget.NewSelect(IncomeCategories[catName], nil)
						dialog.ShowCustomConfirm("迁移数据", "确定", "取消",
							container.NewVBox(
								widget.NewLabel(fmt.Sprintf("二级分类 [%s/%s] 下有记录，请选择目标二级分类：", catName, subName)),
								targetSubSel,
							),
							func(ok bool) {
								if ok && targetSubSel.Selected != "" && targetSubSel.Selected != subName {
									if err := DeleteSubCategory("收入", catName, subName, targetSubSel.Selected); err != nil {
										dialog.ShowError(err, myWindow)
									} else {
										refreshLists()
									}
								}
							}, myWindow)
					} else {
						if err := DeleteSubCategory("收入", catName, subName, ""); err != nil {
							dialog.ShowError(err, myWindow)
						} else {
							refreshLists()
						}
					}
				})
				incomeCatList.Add(container.NewBorder(nil, nil, widget.NewLabel("    "), delSubBtn,
					widget.NewLabel(fmt.Sprintf("└─ %s", subName))))
			}
		}
	}

	// 添加一级分类按钮
	addCatBtn := widget.NewButton("添加一级分类", func() {
		if newCatEntry.Text == "" {
			return
		}
		if err := AddCategory(catTypeSel.Selected, newCatEntry.Text); err != nil {
			dialog.ShowError(err, myWindow)
		} else {
			newCatEntry.SetText("")
			refreshLists()
			updateParentCats()
		}
	})

	// 添加二级分类按钮
	addSubCatBtn := widget.NewButton("添加二级分类", func() {
		if newSubCatEntry.Text == "" || parentCatSel.Selected == "" {
			return
		}
		if err := AddSubCategory(catTypeSel.Selected, parentCatSel.Selected, newSubCatEntry.Text); err != nil {
			dialog.ShowError(err, myWindow)
		} else {
			newSubCatEntry.SetText("")
			refreshLists()
		}
	})

	updateParentCats()
	refreshLists()

	// 布局
	form := container.NewVBox(
		widget.NewLabelWithStyle("➕ 新增分类", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		catTypeSel,
		container.NewBorder(nil, nil, widget.NewLabel("一级分类:"), addCatBtn, newCatEntry),
		container.NewBorder(nil, nil, widget.NewLabel("二级分类:"), addSubCatBtn,
			container.NewVBox(
				parentCatSel,
				newSubCatEntry,
			)),
		widget.NewSeparator(),
	)

	scrollLists := container.NewScroll(container.NewVBox(expenseCatList, widget.NewSeparator(), incomeCatList))
	return container.NewBorder(form, nil, nil, nil, scrollLists)
}

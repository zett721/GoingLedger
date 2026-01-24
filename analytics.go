package main

import (
	"sort"
	"time"
)

// 月度统计数据
type MonthlyData struct {
	Month   string
	Income  float64
	Expense float64
	Balance float64
}

// 分类统计数据
type CategoryData struct {
	Category string
	Amount   float64
	Percent  float64
	Color    string
}

// 获取月度统计（最近N个月）
func GetMonthlyStats(records []Record, months int) []MonthlyData {
	monthMap := make(map[string]*MonthlyData)

	for _, r := range records {
		// 解析日期，提取年月
		t, err := time.Parse("2006-01-02", r.Date)
		if err != nil {
			continue
		}
		monthKey := t.Format("2006-01")

		if _, exists := monthMap[monthKey]; !exists {
			monthMap[monthKey] = &MonthlyData{
				Month: monthKey,
			}
		}

		if r.Type == "收入" {
			monthMap[monthKey].Income += r.Amount
		} else {
			monthMap[monthKey].Expense += -r.Amount // 支出是负数，转为正数
		}
	}

	// 转换为切片并排序
	var result []MonthlyData
	for _, data := range monthMap {
		data.Balance = data.Income - data.Expense
		result = append(result, *data)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Month > result[j].Month
	})

	// 只返回最近N个月
	if len(result) > months {
		result = result[len(result)-months:]
	}

	return result
}

// 获取分类支出统计（支出类别）
func GetCategoryStats(records []Record) []CategoryData {
	categoryMap := make(map[string]float64)
	var total float64

	for _, r := range records {
		if r.Type == "支出" {
			amount := -r.Amount // 转为正数
			categoryMap[r.Category] += amount
			total += amount
		}
	}

	// 预定义颜色
	colors := []string{
		"#FF6B6B", "#4ECDC4", "#45B7D1", "#FFA07A",
		"#98D8C8", "#F7DC6F", "#BB8FCE", "#85C1E2",
		"#F8B739", "#52B788",
	}

	var result []CategoryData
	colorIndex := 0
	for cat, amount := range categoryMap {
		percent := 0.0
		if total > 0 {
			percent = (amount / total) * 100
		}
		result = append(result, CategoryData{
			Category: cat,
			Amount:   amount,
			Percent:  percent,
			Color:    colors[colorIndex%len(colors)],
		})
		colorIndex++
	}

	// 按金额降序排序
	sort.Slice(result, func(i, j int) bool {
		return result[i].Amount > result[j].Amount
	})

	return result
}

// 获取最近N天的每日支出
func GetDailyExpense(records []Record, days int) map[string]float64 {
	dailyMap := make(map[string]float64)

	for _, r := range records {
		if r.Type == "支出" {
			dailyMap[r.Date] += -r.Amount
		}
	}

	return dailyMap
}

// 获取统计摘要
func GetSummary(records []Record) map[string]interface{} {
	var totalIncome, totalExpense float64
	var currentMonthIncome, currentMonthExpense float64

	currentMonth := time.Now().Format("2006-01")

	for _, r := range records {
		// 检查日期格式是否有效
		if len(r.Date) < 7 {
			continue
		}

		if r.Type == "收入" {
			totalIncome += r.Amount
			if r.Date[:7] == currentMonth {
				currentMonthIncome += r.Amount
			}
		} else {
			totalExpense += -r.Amount
			if r.Date[:7] == currentMonth {
				currentMonthExpense += -r.Amount
			}
		}
	}

	return map[string]interface{}{
		"totalIncome":         totalIncome,
		"totalExpense":        totalExpense,
		"currentMonthIncome":  currentMonthIncome,
		"currentMonthExpense": currentMonthExpense,
		"balance":             totalIncome - totalExpense,
		"currentMonthBalance": currentMonthIncome - currentMonthExpense,
	}
}

// 获取年度统计
func GetYearlyStats(records []Record) []MonthlyData {
	yearMap := make(map[string]*MonthlyData)

	for _, r := range records {
		// 解析日期，提取年份
		t, err := time.Parse("2006-01-02", r.Date)
		if err != nil {
			continue
		}
		yearKey := t.Format("2006")

		if _, exists := yearMap[yearKey]; !exists {
			yearMap[yearKey] = &MonthlyData{
				Month: yearKey,
			}
		}

		if r.Type == "收入" {
			yearMap[yearKey].Income += r.Amount
		} else {
			yearMap[yearKey].Expense += -r.Amount
		}
	}

	// 转换为切片并排序
	var result []MonthlyData
	for _, data := range yearMap {
		data.Balance = data.Income - data.Expense
		result = append(result, *data)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Month > result[j].Month
	})

	return result
}

// 根据月份数过滤记录
func filterRecordsByMonths(records []Record, months int) []Record {
	if months >= 999 {
		return records
	}

	// 计算截止日期
	cutoffDate := time.Now().AddDate(0, -months, 0)

	var filtered []Record
	for _, r := range records {
		t, err := time.Parse("2006-01-02", r.Date)
		if err != nil {
			continue
		}
		if t.After(cutoffDate) || t.Equal(cutoffDate) {
			filtered = append(filtered, r)
		}
	}

	return filtered
}

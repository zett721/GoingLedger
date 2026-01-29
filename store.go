package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// 常量定义
const LedgerFileName = "old_ledger.csv"

// 获取存储路径
func getStorePath(filename string) string {
	if myApp == nil {
		return filename
	}
	root := myApp.Storage().RootURI().Path()
	// 确保目录存在
	if _, err := os.Stat(root); os.IsNotExist(err) {
		os.MkdirAll(root, 0755)
	}
	return filepath.Join(root, filename)
}

// 账本记录结构体
type Record struct {
	ID          int     // 此字段不存入CSV，仅用于内存中标记行号以便删除
	Date        string  // 日期 YYYY-MM-DD
	Type        string  // 收支类型：支出/收入
	Amount      float64 // 金额
	Category    string  // 一级分类
	SubCategory string  // 二级分类
	Account     string  // 账户
	Book        string  // 账本
	Note        string  // 备注
}

// 初始化 CSV 文件
func InitLedgerFile() error {
	path := getStorePath(LedgerFileName)
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		file, err := os.Create(path)
		if err != nil {
			return err
		}
		defer file.Close()

		// 写入 UTF-8 BOM 防止 Excel 乱码
		file.Write([]byte{0xEF, 0xBB, 0xBF})

		writer := csv.NewWriter(file)
		defer writer.Flush()

		// 写入表头
		header := []string{"日期", "收支类型", "金额", "类别", "二级分类", "账户", "账本", "备注"}
		return writer.Write(header)
	}
	return nil
}

// 添加记录
func AddRecord(r Record) error {
	InitLedgerFile()

	file, err := os.OpenFile(getStorePath(LedgerFileName), os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// 统一日期格式为 YYYY-MM-DD
	finalDate := normalizeDate(strings.TrimSpace(r.Date))
	if len(finalDate) > 10 {
		finalDate = finalDate[:10]
	}

	// 处理金额符号：支出为负
	finalAmount := r.Amount
	if r.Type == "支出" && finalAmount > 0 {
		finalAmount = -finalAmount
	} else if r.Type == "收入" && finalAmount < 0 {
		finalAmount = -finalAmount // 收入为正
	}

	record := []string{
		finalDate,
		r.Type,
		fmt.Sprintf("%.2f", finalAmount),
		r.Category,
		r.SubCategory,
		r.Account,
		r.Book,
		r.Note,
	}

	return writer.Write(record)
}

// 读取所有记录
func LoadRecords() ([]Record, error) {
	InitLedgerFile()

	file, err := os.Open(getStorePath(LedgerFileName))
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	// 读取所有行
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var records []Record
	// 跳过第一行表头
	for i, row := range rows {
		if i == 0 || len(row) < 8 {
			continue
		}
		// 处理金额，清理空格
		amtStr := strings.TrimSpace(row[2])
		amount, _ := strconv.ParseFloat(amtStr, 64)

		// 统一日期格式
		rawDate := strings.TrimSpace(row[0])
		normalizedDate := normalizeDate(rawDate)

		records = append(records, Record{
			ID:          i,
			Date:        normalizedDate,
			Type:        strings.TrimSpace(row[1]),
			Amount:      amount,
			Category:    strings.TrimSpace(row[3]),
			SubCategory: strings.TrimSpace(row[4]),
			Account:     strings.TrimSpace(row[5]),
			Book:        strings.TrimSpace(row[6]),
			Note:        strings.TrimSpace(row[7]),
		})
	}
	return records, nil
}

// 内部工具：日期标准化
func normalizeDate(input string) string {
	formats := []string{
		"2006-01-02 15:04",
		"2006-01-02",
		"2006/1/2 15:04",
		"2006/1/2",
		"2006/01/02 15:04",
		"2006/01/02",
	}

	for _, f := range formats {
		t, err := time.Parse(f, input)
		if err == nil {
			return t.Format("2006-01-02")
		}
	}
	return input
}

// 删除记录
func DeleteRecord(targetID int) error {
	InitLedgerFile()

	file, err := os.Open(getStorePath(LedgerFileName))
	if err != nil {
		return err
	}
	reader := csv.NewReader(file)
	rows, err := reader.ReadAll()
	file.Close()

	if err != nil {
		return err
	}

	if targetID < 0 || targetID >= len(rows) {
		return fmt.Errorf("invalid index")
	}

	rows = append(rows[:targetID], rows[targetID+1:]...)

	file, err = os.Create(getStorePath(LedgerFileName))
	if err != nil {
		return err
	}
	defer file.Close()

	file.Write([]byte{0xEF, 0xBB, 0xBF})
	writer := csv.NewWriter(file)
	defer writer.Flush()

	return writer.WriteAll(rows)
}

// 更新记录
func UpdateRecord(id int, r Record) error {
	InitLedgerFile()

	file, err := os.Open(getStorePath(LedgerFileName))
	if err != nil {
		return err
	}
	reader := csv.NewReader(file)
	rows, err := reader.ReadAll()
	file.Close()

	if err != nil {
		return err
	}

	if id < 0 || id >= len(rows) {
		return fmt.Errorf("invalid index")
	}

	finalDate := normalizeDate(strings.TrimSpace(r.Date))
	if len(finalDate) > 10 {
		finalDate = finalDate[:10]
	}

	finalAmount := r.Amount
	if r.Type == "支出" && finalAmount > 0 {
		finalAmount = -finalAmount
	} else if r.Type == "收入" && finalAmount < 0 {
		finalAmount = -finalAmount
	}

	rows[id] = []string{
		finalDate,
		r.Type,
		fmt.Sprintf("%.2f", finalAmount),
		r.Category,
		r.SubCategory,
		r.Account,
		r.Book,
		r.Note,
	}

	file, err = os.Create(getStorePath(LedgerFileName))
	if err != nil {
		return err
	}
	defer file.Close()

	file.Write([]byte{0xEF, 0xBB, 0xBF})
	writer := csv.NewWriter(file)
	defer writer.Flush()

	return writer.WriteAll(rows)
}

// 智能匹配（优先完全匹配，其次包含匹配）
func SmartMatch(note string) (string, string, string, bool) {
	if note == "" {
		return "", "", "", false
	}

	// 1. 完全匹配（精确匹配）
	cleanNote := strings.TrimSpace(note)
	if v, ok := ExactRules[cleanNote]; ok {
		return v[0], v[1], v[2], true
	}

	// 2. 包含匹配（模糊匹配）
	noteLower := strings.ToLower(cleanNote)
	for k, v := range ContainsRules {
		if strings.Contains(noteLower, strings.ToLower(k)) {
			return v[0], v[1], v[2], true
		}
	}

	return "", "", "", false
}

// 辅助工具
func GetMapKeys(m map[string][]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func GetCurrentDate() string {
	return time.Now().Format("2006-01-02")
}

// 添加一级分类
func AddCategory(categoryType, categoryName string) error {
	if categoryType == "支出" {
		if _, exists := ExpenseCategories[categoryName]; exists {
			return fmt.Errorf("分类已存在")
		}
		ExpenseCategories[categoryName] = []string{}
	} else {
		if _, exists := IncomeCategories[categoryName]; exists {
			return fmt.Errorf("分类已存在")
		}
		IncomeCategories[categoryName] = []string{}
	}
	return nil
}

// 添加二级分类
func AddSubCategory(categoryType, categoryName, subCategoryName string) error {
	if categoryType == "支出" {
		if subs, exists := ExpenseCategories[categoryName]; exists {
			for _, sub := range subs {
				if sub == subCategoryName {
					return fmt.Errorf("二级分类已存在")
				}
			}
			ExpenseCategories[categoryName] = append(subs, subCategoryName)
		} else {
			return fmt.Errorf("一级分类不存在")
		}
	} else {
		if subs, exists := IncomeCategories[categoryName]; exists {
			for _, sub := range subs {
				if sub == subCategoryName {
					return fmt.Errorf("二级分类已存在")
				}
			}
			IncomeCategories[categoryName] = append(subs, subCategoryName)
		} else {
			return fmt.Errorf("一级分类不存在")
		}
	}
	return nil
}

// 删除一级分类（需要迁移数据）
func DeleteCategory(categoryType, categoryName, targetCategory string) error {
	// 先迁移所有使用该分类的记录
	records, err := LoadRecords()
	if err != nil {
		return err
	}

	hasRecords := false
	for _, r := range records {
		if r.Category == categoryName && r.Type == categoryType {
			hasRecords = true
			break
		}
	}

	if hasRecords && targetCategory == "" {
		return fmt.Errorf("该分类下有记录，请选择目标分类")
	}

	// 迁移记录
	if hasRecords {
		for i, r := range records {
			if r.Category == categoryName && r.Type == categoryType {
				r.Category = targetCategory
				r.SubCategory = "" // 清空二级分类
				if err := UpdateRecord(i, r); err != nil {
					return err
				}
			}
		}
	}

	// 删除分类
	if categoryType == "支出" {
		delete(ExpenseCategories, categoryName)
	} else {
		delete(IncomeCategories, categoryName)
	}

	return nil
}

// 删除二级分类（需要迁移数据）
func DeleteSubCategory(categoryType, categoryName, subCategoryName, targetSubCategory string) error {
	// 先检查是否有记录使用该二级分类
	records, err := LoadRecords()
	if err != nil {
		return err
	}

	hasRecords := false
	for _, r := range records {
		if r.Category == categoryName && r.SubCategory == subCategoryName && r.Type == categoryType {
			hasRecords = true
			break
		}
	}

	if hasRecords && targetSubCategory == "" {
		return fmt.Errorf("该二级分类下有记录，请选择目标二级分类")
	}

	// 迁移记录
	if hasRecords {
		for i, r := range records {
			if r.Category == categoryName && r.SubCategory == subCategoryName && r.Type == categoryType {
				r.SubCategory = targetSubCategory
				if err := UpdateRecord(i, r); err != nil {
					return err
				}
			}
		}
	}

	// 删除二级分类
	if categoryType == "支出" {
		if subs, exists := ExpenseCategories[categoryName]; exists {
			newSubs := []string{}
			for _, sub := range subs {
				if sub != subCategoryName {
					newSubs = append(newSubs, sub)
				}
			}
			ExpenseCategories[categoryName] = newSubs
		}
	} else {
		if subs, exists := IncomeCategories[categoryName]; exists {
			newSubs := []string{}
			for _, sub := range subs {
				if sub != subCategoryName {
					newSubs = append(newSubs, sub)
				}
			}
			IncomeCategories[categoryName] = newSubs
		}
	}

	return nil
}

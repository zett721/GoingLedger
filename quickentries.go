package main

import (
	"encoding/json"
	"os"
)

// 快捷录入配置文件
const QuickEntriesFileName = "quickentries.json"

// 快捷录入项
type QuickEntry struct {
	Name        string `json:"name"`
	Category    string `json:"category"`
	SubCategory string `json:"sub_category"`
	Type        string `json:"type"`
}

// 全局快捷录入配置
var QuickEntriesConfig []QuickEntry

// 初始化快捷录入配置
func InitQuickEntries() error {
	path := getStorePath(QuickEntriesFileName)
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		// 使用默认配置
		QuickEntriesConfig = []QuickEntry{
			{"早餐", "食品餐饮", "早餐", "支出"},
			{"午餐", "食品餐饮", "午餐", "支出"},
			{"咖啡", "食品餐饮", "饮料酒水", "支出"},
			{"晚餐", "食品餐饮", "晚餐", "支出"},
			{"夜宵", "食品餐饮", "夜宵", "支出"},
			{"宿舍洗澡", "休闲娱乐", "宿舍洗澡", "支出"},
		}
		return SaveQuickEntries()
	}

	// 从文件加载
	data, err := os.ReadFile(getStorePath(QuickEntriesFileName))
	if err != nil {
		return err
	}

	if err := json.Unmarshal(data, &QuickEntriesConfig); err != nil {
		return err
	}

	return nil
}

// 保存快捷录入配置
func SaveQuickEntries() error {
	data, err := json.MarshalIndent(QuickEntriesConfig, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(getStorePath(QuickEntriesFileName), data, 0644)
}

// 添加快捷录入项
func AddQuickEntry(entry QuickEntry) {
	QuickEntriesConfig = append(QuickEntriesConfig, entry)
}

// 删除快捷录入项
func DeleteQuickEntry(index int) error {
	if index < 0 || index >= len(QuickEntriesConfig) {
		return nil
	}
	QuickEntriesConfig = append(QuickEntriesConfig[:index], QuickEntriesConfig[index+1:]...)
	return nil
}

// 上移快捷录入项
func MoveQuickEntryUp(index int) {
	if index > 0 && index < len(QuickEntriesConfig) {
		QuickEntriesConfig[index], QuickEntriesConfig[index-1] = QuickEntriesConfig[index-1], QuickEntriesConfig[index]
	}
}

// 下移快捷录入项
func MoveQuickEntryDown(index int) {
	if index >= 0 && index < len(QuickEntriesConfig)-1 {
		QuickEntriesConfig[index], QuickEntriesConfig[index+1] = QuickEntriesConfig[index+1], QuickEntriesConfig[index]
	}
}

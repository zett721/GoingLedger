package main

import (
	"encoding/json"
	"os"
)

// 规则文件路径
const RulesFileName = "rules.json"

// 规则存储结构
type RulesStore struct {
	ExactRules    map[string]RuleDef `json:"exact_rules"`
	ContainsRules map[string]RuleDef `json:"contains_rules"`
}

// 初始化规则（从文件加载或使用默认值）
func InitRules() error {
	path := getStorePath(RulesFileName)
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		// 文件不存在，使用默认值
		for k, v := range DefaultExactRules {
			ExactRules[k] = v
		}
		for k, v := range DefaultContainsRules {
			ContainsRules[k] = v
		}
		return SaveRules()
	}

	// 从文件加载
	data, err := os.ReadFile(getStorePath(RulesFileName))
	if err != nil {
		return err
	}

	var store RulesStore
	if err := json.Unmarshal(data, &store); err != nil {
		return err
	}

	ExactRules = store.ExactRules
	ContainsRules = store.ContainsRules
	return nil
}

// 保存规则到文件
func SaveRules() error {
	store := RulesStore{
		ExactRules:    ExactRules,
		ContainsRules: ContainsRules,
	}
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(getStorePath(RulesFileName), data, 0644)
}

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
)

// v6 #14：退役协调——把注册表中同 sunsetVersion 的条目归并为一个退役批次。
//
// 目的（v6 §六迁移与回滚）：防「契约死了实现还活着」。同一 sunsetVersion 的
// 退役项必须按批次原子协调（契约 + 实现 + 门禁同步），不散签。
//
// 本命令只读注册表，输出退役批次计划（含每批的条目、原子性约束、退役顺序）。
// 实际执行（删除实现/改 phase）由运维按计划在对应 release 内完成——释放协调。

// retireEntry 是注册表 DeprecationInfo 的形状（与 schema/deprecations.json 对齐）。
type retireEntry struct {
	Contract   string `json:"contract"`
	Phase      string `json:"phase"`
	Sunset     string `json:"sunsetVersion"`
	Successor  string `json:"successor,omitempty"`
	Reason     string `json:"reason,omitempty"`
	Migration  string `json:"migration,omitempty"`
	Consumers  []string `json:"consumers,omitempty"`
}

// retireBatch 是同一 sunsetVersion 归并出的一个退役批次。
type retireBatch struct {
	Sunset     string       `json:"sunsetVersion"`
	Entries    []retireEntry `json:"entries"`
	Atomic     bool          `json:"atomic"`
	Order      []string      `json:"order"`
}

// runRetire 读取注册表，按 sunsetVersion 归并退役批次，输出计划。
func runRetire(o options) (any, error) {
	regPath := filepath.Join(o.root, "schema", "deprecations.json")
	b, err := os.ReadFile(regPath)
	if err != nil {
		return nil, &releaseError{Code: "retire-load", Hint: "cannot read registry: " + regPath}
	}
	var reg struct {
		Entries []retireEntry `json:"entries"`
	}
	if err := json.Unmarshal(b, &reg); err != nil {
		return nil, &releaseError{Code: "retire-load", Hint: "registry parse error: " + err.Error()}
	}
	if len(reg.Entries) == 0 {
		return nil, &releaseError{Code: "retire-empty", Hint: "registry has no entries; nothing to retire"}
	}

	// 按 sunsetVersion 归并；同一批次内的条目按 contract 排序（稳定原子顺序）。
	buckets := map[string][]retireEntry{}
	order := []string{}
	for _, e := range reg.Entries {
		if _, ok := buckets[e.Sunset]; !ok {
			order = append(order, e.Sunset)
		}
		buckets[e.Sunset] = append(buckets[e.Sunset], e)
	}
	sortedSunset := make([]string, len(order))
	copy(sortedSunset, order)
	sort.Strings(sortedSunset)

	batches := make([]retireBatch, 0, len(sortedSunset))
	for _, sunset := range sortedSunset {
		batch := retireBatch{
			Sunset:  sunset,
			Atomic:  true,
			Order:   make([]string, 0),
		}
		for _, e := range buckets[sunset] {
			batch.Entries = append(batch.Entries, e)
			batch.Order = append(batch.Order, e.Contract)
		}
		sort.Strings(batch.Order)
		batches = append(batches, batch)
	}

	result := map[string]any{
		"mode":        "retire-plan",
		"registryVersion": regVersion,
		"atomic":      "same-sunsetVersion entries retired together",
		"batches":     batches,
		"note":        "execute each batch inside the matching release (contract + impl + gate retired together); restore any entry by reverting its phase back to DEPRECATED in git history.",
	}
	return result, nil
}

// regVersion 是当前注册表版本（与 schema/deprecations.json 的 version 字段对齐）。
var regVersion = "v6.0"

func renderRetire(value any) string {
	b, _ := json.MarshalIndent(value, "", "  ")
	return string(b)
}

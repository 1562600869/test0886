package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	dataDir     = "data"
	itemsFile   = "data/items.json"
	resultsFile = "data/results.json"
	overdueDays = 90
)

type CheckItem struct {
	ID        string `json:"id"`
	System    string `json:"system"`
	Category  string `json:"category"`
	Control   string `json:"control"`
	Level     string `json:"level"`
	CreatedAt string `json:"created_at"`
}

type CheckResult struct {
	ID        string `json:"id"`
	ItemID    string `json:"item_id"`
	Result    string `json:"result"`
	Evidence  string `json:"evidence"`
	Checker   string `json:"checker"`
	CheckedAt string `json:"checked_at"`
}

func loadData(filename string, v interface{}) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, v)
}

func saveData(filename string, v interface{}) error {
	os.MkdirAll(filepath.Dir(filename), 0755)
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func validateItem(item CheckItem) error {
	if !validCategories[item.Category] {
		return fmt.Errorf("检查项 %s 的类别无效: %s", item.ID, item.Category)
	}
	if !validLevels[item.Level] {
		return fmt.Errorf("检查项 %s 的等级无效: %s", item.ID, item.Level)
	}
	return nil
}

func validateResult(r CheckResult) error {
	if !validResults[r.Result] {
		return fmt.Errorf("结果 %s 的检查结果无效: %s", r.ID, r.Result)
	}
	return nil
}

func loadItems() ([]CheckItem, error) {
	var items []CheckItem
	if err := loadData(itemsFile, &items); err != nil {
		return nil, err
	}
	if items == nil {
		items = []CheckItem{}
	}
	for _, item := range items {
		if err := validateItem(item); err != nil {
			return nil, err
		}
	}
	return items, nil
}

func loadResults() ([]CheckResult, error) {
	var results []CheckResult
	if err := loadData(resultsFile, &results); err != nil {
		return nil, err
	}
	if results == nil {
		results = []CheckResult{}
	}
	for _, r := range results {
		if err := validateResult(r); err != nil {
			return nil, err
		}
	}
	return results, nil
}

func nextItemID(items []CheckItem) string {
	maxNum := 0
	for _, item := range items {
		var num int
		fmt.Sscanf(item.ID, "ITEM-%04d", &num)
		if num > maxNum {
			maxNum = num
		}
	}
	return fmt.Sprintf("ITEM-%04d", maxNum+1)
}

func nextResultID(results []CheckResult) string {
	maxNum := 0
	for _, r := range results {
		var num int
		fmt.Sscanf(r.ID, "RES-%04d", &num)
		if num > maxNum {
			maxNum = num
		}
	}
	return fmt.Sprintf("RES-%04d", maxNum+1)
}

type argParser struct {
	args   []string
	values map[string]string
	rest   []string
}

func parseArgs(args []string, knownFlags ...string) *argParser {
	p := &argParser{
		args:   args,
		values: make(map[string]string),
	}
	flagSet := make(map[string]bool, len(knownFlags))
	for _, f := range knownFlags {
		flagSet["--"+f] = true
	}
	for i := 0; i < len(args); i++ {
		if flagSet[args[i]] && i+1 < len(args) {
			p.values[args[i][2:]] = args[i+1]
			i++
		} else if strings.HasPrefix(args[i], "--") && strings.Contains(args[i], "=") {
			parts := strings.SplitN(args[i][2:], "=", 2)
			p.values[parts[0]] = parts[1]
		} else {
			p.rest = append(p.rest, args[i])
		}
	}
	return p
}

func (p *argParser) get(key string) string {
	return p.values[key]
}

func (p *argParser) require(keys ...string) (bool, string) {
	for _, k := range keys {
		if p.values[k] == "" {
			return false, k
		}
	}
	return true, ""
}

var validCategories = map[string]bool{
	"身份鉴别": true,
	"访问控制": true,
	"安全审计": true,
	"入侵防范": true,
	"数据完整性": true,
}

var validLevels = map[string]bool{
	"一级": true,
	"二级": true,
	"三级": true,
}

var validResults = map[string]bool{
	"符合":   true,
	"不符合":  true,
	"不适用":  true,
}

func cmdAddItem(args []string) {
	p := parseArgs(args, "system", "category", "control", "level")

	if ok, missing := p.require("system", "category", "control", "level"); !ok {
		fmt.Printf("错误: 缺少必填参数 --%s\n", missing)
		os.Exit(1)
	}

	category := p.get("category")
	if !validCategories[category] {
		fmt.Println("错误: 类别无效，必须为: 身份鉴别/访问控制/安全审计/入侵防范/数据完整性")
		os.Exit(1)
	}

	level := p.get("level")
	if !validLevels[level] {
		fmt.Println("错误: 等级无效，必须为: 一级/二级/三级")
		os.Exit(1)
	}

	items, err := loadItems()
	if err != nil {
		fmt.Printf("错误: 加载数据失败 - %v\n", err)
		os.Exit(1)
	}

	item := CheckItem{
		ID:        nextItemID(items),
		System:    p.get("system"),
		Category:  category,
		Control:   p.get("control"),
		Level:     level,
		CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}

	items = append(items, item)
	if err := saveData(itemsFile, &items); err != nil {
		fmt.Printf("错误: 保存数据失败 - %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ 检查项已添加: %s\n", item.ID)
	fmt.Printf("  系统: %s | 类别: %s | 等级: %s\n", item.System, item.Category, item.Level)
	fmt.Printf("  控制项: %s\n", item.Control)
}

func cmdCheck(args []string) {
	p := parseArgs(args, "result", "evidence", "checker")

	if len(p.rest) == 0 {
		fmt.Println("错误: 请指定检查项ID (用法: check <ID> --result ... --evidence ... --checker ...)")
		os.Exit(1)
	}
	itemID := p.rest[0]

	if ok, missing := p.require("result", "checker"); !ok {
		fmt.Printf("错误: 缺少必填参数 --%s\n", missing)
		os.Exit(1)
	}

	result := p.get("result")
	if !validResults[result] {
		fmt.Println("错误: 结果无效，必须为: 符合/不符合/不适用")
		os.Exit(1)
	}

	items, err := loadItems()
	if err != nil {
		fmt.Printf("错误: 加载数据失败 - %v\n", err)
		os.Exit(1)
	}

	found := false
	for _, item := range items {
		if item.ID == itemID {
			found = true
			break
		}
	}
	if !found {
		fmt.Printf("错误: 检查项 %s 不存在\n", itemID)
		os.Exit(1)
	}

	results, err := loadResults()
	if err != nil {
		fmt.Printf("错误: 加载数据失败 - %v\n", err)
		os.Exit(1)
	}

	cr := CheckResult{
		ID:        nextResultID(results),
		ItemID:    itemID,
		Result:    result,
		Evidence:  p.get("evidence"),
		Checker:   p.get("checker"),
		CheckedAt: time.Now().Format("2006-01-02 15:04:05"),
	}

	results = append(results, cr)
	if err := saveData(resultsFile, &results); err != nil {
		fmt.Printf("错误: 保存数据失败 - %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ 检查结果已记录: %s\n", cr.ID)
	fmt.Printf("  项目: %s | 结果: %s | 检查人: %s\n", cr.ItemID, cr.Result, cr.Checker)
	if cr.Evidence != "" {
		fmt.Printf("  证据: %s\n", cr.Evidence)
	}
}

func cmdReport(args []string) {
	p := parseArgs(args, "system")

	if ok, missing := p.require("system"); !ok {
		fmt.Printf("错误: 缺少必填参数 --%s\n", missing)
		os.Exit(1)
	}

	system := p.get("system")

	items, err := loadItems()
	if err != nil {
		fmt.Printf("错误: 加载数据失败 - %v\n", err)
		os.Exit(1)
	}

	results, err := loadResults()
	if err != nil {
		fmt.Printf("错误: 加载数据失败 - %v\n", err)
		os.Exit(1)
	}

	var systemItems []CheckItem
	for _, item := range items {
		if item.System == system {
			systemItems = append(systemItems, item)
		}
	}

	if len(systemItems) == 0 {
		fmt.Printf("未找到系统「%s」的检查项\n", system)
		return
	}

	latestResult := make(map[string]CheckResult)
	for _, r := range results {
		existing, ok := latestResult[r.ItemID]
		if !ok || r.CheckedAt > existing.CheckedAt {
			latestResult[r.ItemID] = r
		}
	}

	type catStat struct {
		Total     int
		Pass      int
		Fail      int
		NA        int
		Unchecked int
	}

	categoryOrder := []string{"身份鉴别", "访问控制", "安全审计", "入侵防范", "数据完整性"}
	catStats := make(map[string]*catStat)
	for _, c := range categoryOrder {
		catStats[c] = &catStat{}
	}

	var totalPass, totalFail, totalNA, totalUnchecked int

	for _, item := range systemItems {
		stat, ok := catStats[item.Category]
		if !ok {
			continue
		}
		stat.Total++
		r, hasResult := latestResult[item.ID]
		if !hasResult {
			stat.Unchecked++
			totalUnchecked++
		} else {
			switch r.Result {
			case "符合":
				stat.Pass++
				totalPass++
			case "不符合":
				stat.Fail++
				totalFail++
			case "不适用":
				stat.NA++
				totalNA++
			}
		}
	}

	total := len(systemItems)
	totalChecked := totalPass + totalFail + totalNA
	var passRate float64
	var passRateStr string
	if totalChecked > 0 {
		passRate = float64(totalPass) / float64(totalChecked) * 100
		passRateStr = fmt.Sprintf("%.1f%%", passRate)
	} else {
		passRateStr = "暂无检查记录"
	}

	fmt.Println(strings.Repeat("=", 62))
	fmt.Printf("  等保合规检查报告 - %s\n", system)
	fmt.Printf("  生成时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Println(strings.Repeat("=", 62))

	fmt.Println()
	fmt.Println("【总体概览】")
	fmt.Printf("  检查项总数: %d\n", total)
	fmt.Printf("  已检查:     %d  (符合 %d / 不符合 %d / 不适用 %d)\n", totalChecked, totalPass, totalFail, totalNA)
	fmt.Printf("  未检查:     %d\n", totalUnchecked)
	fmt.Printf("  通过率:     %s\n", passRateStr)

	fmt.Println()
	fmt.Println("【各类别详情】")
	fmt.Printf("  %-10s %4s %4s %4s %4s %4s  %s\n", "类别", "总数", "符合", "不符", "不用", "未查", "通过率")
	fmt.Println("  " + strings.Repeat("-", 54))
	for _, c := range categoryOrder {
		s := catStats[c]
		if s.Total == 0 {
			continue
		}
		checked := s.Pass + s.Fail + s.NA
		var rateStr string
		if checked > 0 {
			rate := float64(s.Pass) / float64(checked) * 100
			rateStr = fmt.Sprintf("%5.1f%%", rate)
		} else {
			rateStr = "暂无检查记录"
		}
		fmt.Printf("  %-10s %4d %4d %4d %4d %4d  %s\n",
			c, s.Total, s.Pass, s.Fail, s.NA, s.Unchecked, rateStr)
	}

	if totalFail > 0 {
		fmt.Println()
		fmt.Println("【不符合项明细】")
		for _, item := range systemItems {
			r, ok := latestResult[item.ID]
			if ok && r.Result == "不符合" {
				fmt.Printf("  %s | %s | %s\n", item.ID, item.Category, item.Control)
				fmt.Printf("    检查人: %s | 时间: %s\n", r.Checker, r.CheckedAt)
				if r.Evidence != "" {
					fmt.Printf("    证据: %s\n", r.Evidence)
				}
			}
		}
	}

	if totalUnchecked > 0 {
		fmt.Println()
		fmt.Println("【未检查项】")
		for _, item := range systemItems {
			if _, ok := latestResult[item.ID]; !ok {
				fmt.Printf("  %s | %s | %s | %s\n", item.ID, item.Category, item.Level, item.Control)
			}
		}
	}

	fmt.Println(strings.Repeat("=", 62))
}

func cmdOverdue() {
	items, err := loadItems()
	if err != nil {
		fmt.Printf("错误: 加载数据失败 - %v\n", err)
		os.Exit(1)
	}

	results, err := loadResults()
	if err != nil {
		fmt.Printf("错误: 加载数据失败 - %v\n", err)
		os.Exit(1)
	}

	latestCheck := make(map[string]string)
	for _, r := range results {
		existing, ok := latestCheck[r.ItemID]
		if !ok || r.CheckedAt > existing {
			latestCheck[r.ItemID] = r.CheckedAt
		}
	}

	cutoff := time.Now().AddDate(0, 0, -overdueDays)

	var overdueItems []CheckItem
	for _, item := range items {
		lastChecked, hasChecked := latestCheck[item.ID]
		if !hasChecked {
			created, err := time.Parse("2006-01-02 15:04:05", item.CreatedAt)
			if err != nil || created.Before(cutoff) {
				overdueItems = append(overdueItems, item)
			}
		} else {
			checkedTime, err := time.Parse("2006-01-02 15:04:05", lastChecked)
			if err != nil || checkedTime.Before(cutoff) {
				overdueItems = append(overdueItems, item)
			}
		}
	}

	if len(overdueItems) == 0 {
		fmt.Printf("✓ 没有超过%d天未检查的项目\n", overdueDays)
		return
	}

	fmt.Printf("【超过%d天未检查的项目】(共%d项)\n\n", overdueDays, len(overdueItems))
	fmt.Printf("%-12s %-14s %-10s %-6s %-24s %-20s\n",
		"ID", "系统", "类别", "等级", "控制项", "上次检查")
	fmt.Println(strings.Repeat("-", 90))
	for _, item := range overdueItems {
		lastChecked := latestCheck[item.ID]
		if lastChecked == "" {
			lastChecked = "从未检查"
		}
		control := item.Control
		if len([]rune(control)) > 12 {
			control = string([]rune(control)[:12]) + "..."
		}
		fmt.Printf("%-12s %-14s %-10s %-6s %-24s %-20s\n",
			item.ID, item.System, item.Category, item.Level, control, lastChecked)
	}
}

func printUsage() {
	fmt.Println(`等保合规检查工具

用法:
  go run main.go add-item  --system <系统> --category <类别> --control <控制项> --level <等级>
  go run main.go check <ID> --result <结果> --evidence <证据> --checker <检查人>
  go run main.go report   --system <系统>
  go run main.go overdue

子命令:
  add-item   添加检查项
  check      记录检查结果
  report     生成系统检查报告
  overdue    列出超期未检查项

参数说明:
  --system   系统名称 (如: 核心业务系统)
  --category 类别: 身份鉴别/访问控制/安全审计/入侵防范/数据完整性
  --control  控制项描述 (如: 口令长度不少于8位)
  --level    等级: 一级/二级/三级
  --result   检查结果: 符合/不符合/不适用
  --evidence 证据 (截图路径等)
  --checker  检查人`)
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "add-item":
		cmdAddItem(os.Args[2:])
	case "check":
		cmdCheck(os.Args[2:])
	case "report":
		cmdReport(os.Args[2:])
	case "overdue":
		cmdOverdue()
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Printf("未知命令: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

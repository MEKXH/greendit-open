// Package main k6性能测试报告生成工具
// 该工具用于解析k6性能测试生成的summary JSON文件，并生成可读的Markdown报告
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// summary k6测试摘要结果结构
// 包含根组和指标映射
type summary struct {
	RootGroup group             `json:"root_group"` // 根测试组
	Metrics   map[string]metric `json:"metrics"`    // 指标映射表
}

// group 测试组结构
// 包含测试组Name、检查项和子组
type group struct {
	Name   string           `json:"name"`   // 测试组名称
	Checks map[string]check `json:"checks"` // 检查项映射
	Groups map[string]group `json:"groups"` // 子组映射
}

// check 检查项结构
// 包含检查项Name、通过数和失败数
type check struct {
	Name   string  `json:"name"`   // 检查项名称
	Passes float64 `json:"passes"` // 通过次数
	Fails  float64 `json:"fails"`  // 失败次数
}

// metric 指标结构
// 包含k6测试的各种性能指标
type metric struct {
	Count      *float64        `json:"count,omitempty"`      // 计数
	Rate       *float64        `json:"rate,omitempty"`       // 速率
	Value      *float64        `json:"value,omitempty"`      // 值
	Passes     *float64        `json:"passes,omitempty"`     // 通过数
	Fails      *float64        `json:"fails,omitempty"`      // 失败数
	Avg        *float64        `json:"avg,omitempty"`        // 平均值
	Min        *float64        `json:"min,omitempty"`        // 最小值
	Med        *float64        `json:"med,omitempty"`        // 中位数
	Max        *float64        `json:"max,omitempty"`        // 最大值
	P90        *float64        `json:"p(90),omitempty"`      // P90百分位
	P95        *float64        `json:"p(95),omitempty"`      // P95百分位
	P99        *float64        `json:"p(99),omitempty"`      // P99百分位
	Thresholds map[string]bool `json:"thresholds,omitempty"` // 阈值检查结果
}

// checkAgg 检查项聚合结构，用于汇总同名检查项的通过/失败计数
type checkAgg struct {
	Name   string
	Passes float64
	Fails  float64
}

// thresholdRow 阈值检查行，用于报告中展示每个指标的阈值及其通过状态
type thresholdRow struct {
	Metric    string
	Threshold string
	Failed    bool
}

// main 是 k6 报告生成工具的入口函数
// 解析命令行参数，读取 k6 summary JSON 文件并生成 Markdown 格式的测试报告
func main() {
	in := flag.String("in", "", "input k6 summary JSON file path")
	out := flag.String("out", "", "output markdown report path")
	title := flag.String("title", "", "report title (optional)")
	flag.Parse()

	if strings.TrimSpace(*in) == "" || strings.TrimSpace(*out) == "" {
		fmt.Fprintln(os.Stderr, "usage: go run ./cmd/k6report -in <summary.json> -out <report.md> [-title <text>]")
		os.Exit(2)
	}

	raw, err := os.ReadFile(*in)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read summary file: %v\n", err)
		os.Exit(1)
	}

	var s summary
	if err := json.Unmarshal(raw, &s); err != nil {
		fmt.Fprintf(os.Stderr, "parse summary JSON: %v\n", err)
		os.Exit(1)
	}

	reportTitle := strings.TrimSpace(*title)
	if reportTitle == "" {
		reportTitle = "k6 Report - " + filepath.Base(*in)
	}

	md := buildMarkdown(reportTitle, *in, &s)
	if err := os.WriteFile(*out, []byte(md), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write markdown report: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("k6 markdown report generated: %s\n", *out)
}

// buildMarkdown 根据解析后的 k6 摘要数据构建完整的 Markdown 报告字符串
// 报告包含关键指标、阈值检查结果和失败的检查项列表
func buildMarkdown(title string, source string, s *summary) string {
	var b strings.Builder

	fmt.Fprintf(&b, "# %s\n\n", title)
	fmt.Fprintf(&b, "- Generated: `%s`\n", time.Now().Format(time.RFC3339))
	fmt.Fprintf(&b, "- Source: `%s`\n\n", source)

	reql := s.Metrics["http_reqs"]
	fail := s.Metrics["http_req_failed"]
	dur := s.Metrics["http_req_duration"]
	ck := s.Metrics["checks"]

	b.WriteString("## Key Metrics\n\n")
	b.WriteString("| Metric | Value |\n")
	b.WriteString("| --- | --- |\n")
	fmt.Fprintf(&b, "| Requests | %s |\n", formatNumber(deref(reql.Count)))
	fmt.Fprintf(&b, "| Throughput (req/s) | %s |\n", formatFloat(deref(reql.Rate), 2))
	fmt.Fprintf(&b, "| HTTP Failure Rate | %s |\n", formatPercent(deref(fail.Value)))
	fmt.Fprintf(&b, "| Checks (pass/fail) | %s / %s |\n", formatNumber(deref(ck.Passes)), formatNumber(deref(ck.Fails)))
	fmt.Fprintf(&b, "| Latency Avg | %s |\n", formatDurationPtr(dur.Avg))
	fmt.Fprintf(&b, "| Latency P95 | %s |\n", formatDurationPtr(dur.P95))
	fmt.Fprintf(&b, "| Latency P99 | %s |\n", formatDurationPtr(dur.P99))
	fmt.Fprintf(&b, "| Latency Max | %s |\n", formatDurationPtr(dur.Max))
	b.WriteString("\n")

	thresholds := collectThresholds(s.Metrics)
	if len(thresholds) > 0 {
		b.WriteString("## Thresholds\n\n")
		b.WriteString("| Metric | Threshold | Status |\n")
		b.WriteString("| --- | --- | --- |\n")
		for _, row := range thresholds {
			status := "PASS"
			if row.Failed {
				status = "FAIL"
			}
			fmt.Fprintf(&b, "| `%s` | `%s` | %s |\n", row.Metric, row.Threshold, status)
		}
		b.WriteString("\n")
	}

	checks := collectChecks(s.RootGroup)
	failedChecks := make([]checkAgg, 0, len(checks))
	for _, c := range checks {
		if c.Fails > 0 {
			failedChecks = append(failedChecks, c)
		}
	}

	b.WriteString("## Failing Checks\n\n")
	if len(failedChecks) == 0 {
		b.WriteString("No failing checks.\n")
		return b.String()
	}

	sort.Slice(failedChecks, func(i, j int) bool {
		if failedChecks[i].Fails == failedChecks[j].Fails {
			return failedChecks[i].Name < failedChecks[j].Name
		}
		return failedChecks[i].Fails > failedChecks[j].Fails
	})

	b.WriteString("| Check | Fails | Passes | Pass Rate |\n")
	b.WriteString("| --- | ---: | ---: | ---: |\n")
	for i, c := range failedChecks {
		if i >= 20 {
			break
		}
		total := c.Passes + c.Fails
		passRate := 0.0
		if total > 0 {
			passRate = c.Passes / total
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s | %s |\n",
			c.Name,
			formatNumber(c.Fails),
			formatNumber(c.Passes),
			formatPercent(passRate),
		)
	}

	return b.String()
}

// collectThresholds 从所有指标中提取阈值检查结果，按指标名排序返回
func collectThresholds(metrics map[string]metric) []thresholdRow {
	rows := make([]thresholdRow, 0)
	metricNames := make([]string, 0, len(metrics))
	for name := range metrics {
		metricNames = append(metricNames, name)
	}
	sort.Strings(metricNames)

	for _, name := range metricNames {
		m := metrics[name]
		if len(m.Thresholds) == 0 {
			continue
		}
		keys := make([]string, 0, len(m.Thresholds))
		for k := range m.Thresholds {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			rows = append(rows, thresholdRow{
				Metric:    name,
				Threshold: k,
				Failed:    m.Thresholds[k],
			})
		}
	}
	return rows
}

// collectChecks 递归遍历测试组树，聚合所有同名检查项的通过/失败计数
func collectChecks(root group) []checkAgg {
	acc := make(map[string]*checkAgg)
	var walk func(g group)
	walk = func(g group) {
		for _, c := range g.Checks {
			name := c.Name
			if name == "" {
				continue
			}
			if _, ok := acc[name]; !ok {
				acc[name] = &checkAgg{Name: name}
			}
			acc[name].Passes += c.Passes
			acc[name].Fails += c.Fails
		}
		for _, child := range g.Groups {
			walk(child)
		}
	}
	walk(root)

	out := make([]checkAgg, 0, len(acc))
	for _, v := range acc {
		out = append(out, *v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// deref 安全解引用 float64 指针，nil 时返回 0
func deref(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}

// formatFloat 将浮点数格式化为指定小数位数的字符串
func formatFloat(v float64, digits int) string {
	return fmt.Sprintf("%.*f", digits, v)
}

// formatNumber 将浮点数格式化为不带小数的整数字符串
func formatNumber(v float64) string {
	return fmt.Sprintf("%.0f", v)
}

// formatPercent 将比率值（0~1）格式化为百分比字符串（如 "95.50%"）
func formatPercent(ratio float64) string {
	return fmt.Sprintf("%.2f%%", ratio*100)
}

// formatDurationPtr 将耗时指针格式化为毫秒字符串，nil 时返回 "N/A"
func formatDurationPtr(v *float64) string {
	if v == nil {
		return "N/A"
	}
	return fmt.Sprintf("%.2f ms", *v)
}

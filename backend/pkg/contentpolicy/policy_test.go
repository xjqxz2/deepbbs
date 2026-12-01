package contentpolicy_test

import (
	"testing"

	"deepbbs/pkg/contentpolicy"
)

// TestCheckSafe 验证正常技术内容不会被误伤。
func TestCheckSafe(t *testing.T) {
	safe := []string{
		"",
		"Agent 的工具调用与上下文窗口",
		"model selection and demonstration",
		"drug discovery 与药物研发",
		"自由能计算与统计自由度",
		"MCP 协议、Streamable HTTP 与工具调用",
	}
	for _, text := range safe {
		if violation := contentpolicy.Check(text); violation != nil {
			t.Fatalf("正常内容被误判为 %s: %q", violation.Category, text)
		}
	}
}

// TestCheckViolations 验证五类红线及常见变体。
func TestCheckViolations(t *testing.T) {
	cases := []struct {
		name     string
		text     string
		category string
	}{
		{name: "暴力", text: "暴力", category: "暴力"},
		{name: "暴力空格", text: "暴 力", category: "暴力"},
		{name: "恐怖主义", text: "terrorism", category: "暴力"},
		{name: "色情", text: "色情", category: "色情"},
		{name: "色情英文", text: "porn", category: "色情"},
		{name: "赌博", text: "赌博", category: "赌博"},
		{name: "赌博空格", text: "赌 博", category: "赌博"},
		{name: "赌博英文", text: "gambling", category: "赌博"},
		{name: "毒品", text: "毒品", category: "毒品"},
		{name: "毒品英文", text: "cocaine", category: "毒品"},
		{name: "政府", text: "政府", category: "政府/政治"},
		{name: "政府空格", text: "政 府", category: "政府/政治"},
		{name: "政府零宽", text: "政\u200b府", category: "政府/政治"},
		{name: "政治", text: "政治", category: "政府/政治"},
		{name: "政策", text: "政策", category: "政府/政治"},
		{name: "选举", text: "选举", category: "政府/政治"},
		{name: "台湾", text: "台湾", category: "政府/政治"},
		{name: "政府英文", text: "government", category: "政府/政治"},
		{name: "政治英文", text: "politics", category: "政府/政治"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			violation := contentpolicy.Check(tc.text)
			if violation == nil {
				t.Fatalf("应命中红线: %q", tc.text)
			}
			if violation.Category != tc.category {
				t.Fatalf("类别不正确: got=%q want=%q", violation.Category, tc.category)
			}
		})
	}
}

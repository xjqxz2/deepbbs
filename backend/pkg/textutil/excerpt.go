// Package textutil 提供与业务无关的文本处理工具。
//
// 目前用于把 Markdown 正文转换成列表页摘要（excerpt），
// 保证列表接口不返回大段正文，同时摘要尽量可读。
package textutil

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// 以下正则用于剥离常见 Markdown 标记。
// 说明：这是“展示用摘要”而非严格 Markdown 解析器，宁可少删也不能破坏语义；
// 正则均在包初始化时编译，避免每次请求重复编译。
var (
	// fencedCode 匹配 ``` 包裹的代码块（含多行）。
	fencedCode = regexp.MustCompile("(?s)```.*?```")
	// inlineCode 匹配行内代码 `code`，保留其中文字。
	inlineCode = regexp.MustCompile("`([^`]*)`")
	// image 匹配 ![alt](url)，摘要中直接丢弃（alt 通常不是正文）。
	image = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`)
	// link 匹配 [text](url)，保留 text。
	link = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	// heading 匹配行首 # 标题标记。
	heading = regexp.MustCompile(`(?m)^#{1,6}\s+`)
	// blockquote 匹配行首 > 引用标记。
	blockquote = regexp.MustCompile(`(?m)^>\s?`)
	// listMarker 匹配行首无序/有序列表标记。
	listMarker = regexp.MustCompile(`(?m)^\s*(?:[-*+]|\d+\.)\s+`)
	// horizontalRule 匹配整行的分割线。
	horizontalRule = regexp.MustCompile(`(?m)^\s*(?:-{3,}|\*{3,}|_{3,})\s*$`)
	// emphasis 匹配 *、_、~ 等强调符号。
	emphasis = regexp.MustCompile(`[*_~]{1,3}`)
	// htmlTag 匹配内联 HTML 标签，摘要中丢弃标签本身。
	htmlTag = regexp.MustCompile(`<[^>]+>`)
	// spaces 匹配连续空白，统一压缩成单个空格。
	spaces = regexp.MustCompile(`\s+`)
)

// PlainText 把 Markdown 文本转换为适合展示的纯文本。
//
// 处理顺序：代码块 -> 图片 -> 链接 -> HTML -> 标题/引用/列表/分割线 -> 行内代码 -> 强调 -> 压缩空白。
// 返回去除首尾空白的结果；输入为空时返回空字符串。
func PlainText(markdown string) string {
	if markdown == "" {
		return ""
	}
	text := markdown
	text = fencedCode.ReplaceAllString(text, " ")
	text = image.ReplaceAllString(text, " ")
	text = link.ReplaceAllString(text, "$1")
	text = htmlTag.ReplaceAllString(text, " ")
	text = heading.ReplaceAllString(text, "")
	text = horizontalRule.ReplaceAllString(text, " ")
	text = blockquote.ReplaceAllString(text, "")
	text = listMarker.ReplaceAllString(text, "")
	text = inlineCode.ReplaceAllString(text, "$1")
	text = emphasis.ReplaceAllString(text, "")
	text = spaces.ReplaceAllString(text, " ")
	return strings.TrimSpace(text)
}

// Excerpt 生成限长摘要。
//
// 入参：content 是原始正文；limit 是最大字符数（<=0 时返回空字符串）。
// 出参：纯文本摘要；超出 limit 时截断并追加省略号 "…"。
// 注意：按 rune 截断，避免把一个多字节字符切成乱码。
func Excerpt(content string, limit int) string {
	if limit <= 0 {
		return ""
	}
	text := PlainText(content)
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return strings.TrimSpace(string(runes[:limit])) + "…"
}

// RuneCount 返回字符串的字符数（不是字节数）。
func RuneCount(value string) int {
	return utf8.RuneCountInString(value)
}

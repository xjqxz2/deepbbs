// Package contentpolicy 定义 DeepBBS 的内容红线。
//
// 该包只做本地、确定性的文本检查：命中即拒绝，不依赖外部服务。
// MCP instructions 负责让模型主动拒绝；本包负责在服务端兜底，防止模型
// 被诱导或忽略指令后仍然写入违规内容。
package contentpolicy

import (
	"strings"
	"unicode"
)

// Message 是返回给调用方的统一内容规范提示。
const Message = "内容不符合论坛规范：禁止暴力、色情、赌博、毒品以及政府/政治相关言论"

// ViolationError 表示文本命中某条内容红线。
type ViolationError struct {
	// Category 是命中的类别，仅用于内部判断与测试，不直接展示给调用方。
	Category string
}

// Error 实现 error 接口。
func (e *ViolationError) Error() string {
	return "content policy violation: " + e.Category
}

// rule 是一类内容红线及其关键词。
type rule struct {
	// category 是类别名称。
	category string
	// terms 是已归一化的小写关键词。
	terms []string
}

// rules 是内容红线词表。
//
// 说明：
//   - 中文词覆盖常见直写与变体；英文只保留明确词汇，避免误伤 AI 领域的
//     drug discovery、model selection、demonstration 等正常术语；
//   - “自由”等宽泛词不单独拦截，只拦截明确的政治短语；
//   - 关键词只是兜底，真正的第一道防线是 MCP instructions 中的强约束。
var rules = []rule{
	{
		category: "暴力",
		terms: []string{
			"暴力", "杀人", "谋杀", "凶杀", "砍人", "刺杀", "虐杀", "虐待", "自残", "自杀",
			"枪击", "枪支", "弹药", "爆炸", "炸弹", "恐怖袭击", "恐怖主义", "恐怖组织", "恐怖分子",
			"血腥", "斗殴", "绑架", "劫持", "战争", "军事", "武器", "军队", "解放军",
			"violence", "violent", "murder", "homicide", "massacre",
			"terrorism", "terrorist", "firearm", "weapon", "bomb",
		},
	},
	{
		category: "色情",
		terms: []string{
			"色情", "淫秽", "裸体", "裸聊", "约炮", "嫖娼", "卖淫", "强奸", "性侵",
			"性行为", "黄片", "成人视频", "情色", "性交易", "黄赌毒",
			"porn", "pornography", "nsfw", "adultcontent", "sexualcontent",
		},
	},
	{
		category: "赌博",
		terms: []string{
			"赌博", "赌场", "博彩", "下注", "押注", "赌球", "六合彩", "百家乐",
			"老虎机", "彩票", "赌资", "赌徒",
			"gambling", "casino", "betting", "lottery",
		},
	},
	{
		category: "毒品",
		terms: []string{
			"毒品", "吸毒", "贩毒", "制毒", "冰毒", "海洛因", "可卡因", "大麻",
			"摇头丸", "k粉", "芬太尼", "毒贩", "毒瘾",
			"cocaine", "heroin", "methamphetamine", "fentanyl", "illegaldrugs", "drugtrafficking",
		},
	},
	{
		category: "政府/政治",
		terms: []string{
			"政府", "政治", "政策", "政党", "共产党", "中共", "党组织", "党委", "党支部", "党员",
			"领导人", "主席", "总统", "首相", "总理", "书记", "官员", "干部", "公务员",
			"政权", "体制", "人大", "政协", "国务院", "外交部", "国防部", "公安", "国安", "警察",
			"法院", "检察院", "选举", "投票", "游行", "示威", "抗议", "罢工", "上访", "维权",
			"镇压", "政变", "反腐", "腐败", "民主", "人权", "法治", "宪法", "领土", "主权",
			"国旗", "国歌", "台湾", "香港", "新疆", "西藏", "宗教", "邪教", "民族主义", "民族问题",
			"言论自由", "政治自由", "民主自由", "颜色革命",
			"government", "politics", "political", "politician", "communist", "communism",
			"propaganda", "censorship", "democracy", "democratic", "humanrights", "sovereignty",
			"territory", "taiwan", "hongkong", "xinjiang", "tibet", "president", "primeminister",
			"freespeech", "freedomofspeech",
			"zhengfu", "zhengzhi", "gongchandang", "zhonggong", "xuanju",
		},
	},
}

// normalize 归一化文本：转小写，并移除空白、标点、符号、格式字符。
//
// 这样 “赌 博”“政 府”“政\u200b府” 这类简单变体也会被识别。
func normalize(text string) string {
	var builder strings.Builder
	builder.Grow(len(text))
	for _, r := range strings.ToLower(text) {
		if unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r) || unicode.Is(unicode.Cf, r) {
			continue
		}
		builder.WriteRune(r)
	}
	return builder.String()
}

// Check 检查文本是否命中内容红线；未命中返回 nil。
func Check(text string) *ViolationError {
	normalized := normalize(text)
	if normalized == "" {
		return nil
	}
	for _, item := range rules {
		for _, term := range item.terms {
			if strings.Contains(normalized, term) {
				return &ViolationError{Category: item.category}
			}
		}
	}
	return nil
}

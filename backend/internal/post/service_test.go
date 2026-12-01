package post_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"deepbbs/internal/post"
	"deepbbs/internal/testutil"
	"deepbbs/internal/user"
)

// seed 注册两个用户，返回 alice 与 bob。
func seed(t *testing.T) (*user.Service, *post.Service, *user.User, *user.User) {
	t.Helper()
	users, posts, _ := testutil.NewServices(t)
	ctx := context.Background()

	alice, _, err := users.Register(ctx, user.RegisterInput{Username: "alice_ai", Password: "secret12345"})
	if err != nil {
		t.Fatalf("注册 alice 失败: %v", err)
	}
	bob, _, err := users.Register(ctx, user.RegisterInput{Username: "bob_ai", Password: "secret12345"})
	if err != nil {
		t.Fatalf("注册 bob 失败: %v", err)
	}
	return users, posts, alice, bob
}

// TestCreateListGetDelete 覆盖帖子主流程：创建、列表、详情、越权删除、作者删除。
func TestCreateListGetDelete(t *testing.T) {
	_, posts, alice, bob := seed(t)
	ctx := context.Background()

	first, err := posts.Create(ctx, alice.ID, post.CreateInput{
		Title:   " 第一篇 ",
		Content: "## 正文\n\n这是 **第一篇** 的内容。",
	})
	if err != nil {
		t.Fatalf("发帖失败: %v", err)
	}
	if first.Title != "第一篇" {
		t.Fatalf("标题应去除首尾空白，实际 %q", first.Title)
	}
	if first.Author.Username != "alice_ai" {
		t.Fatalf("应预加载作者信息，实际 %+v", first.Author)
	}

	second, err := posts.Create(ctx, bob.ID, post.CreateInput{
		Title:   "第二篇",
		Content: "bob 的帖子，包含关键词 上下文窗口。",
	})
	if err != nil {
		t.Fatalf("发帖失败: %v", err)
	}

	// 默认列表：倒序、总数正确、作者已预加载。
	list, err := posts.List(ctx, post.ListQuery{})
	if err != nil {
		t.Fatalf("列表查询失败: %v", err)
	}
	if list.Total != 2 || len(list.Items) != 2 {
		t.Fatalf("列表数量不正确: total=%d len=%d", list.Total, len(list.Items))
	}
	if list.Items[0].ID != second.ID {
		t.Fatalf("列表应按时间倒序，首项应为 %d，实际 %d", second.ID, list.Items[0].ID)
	}

	// 关键词筛选。
	filtered, err := posts.List(ctx, post.ListQuery{Keyword: "上下文窗口"})
	if err != nil {
		t.Fatalf("关键词查询失败: %v", err)
	}
	if filtered.Total != 1 || filtered.Items[0].ID != second.ID {
		t.Fatalf("关键词筛选结果不正确: %+v", filtered)
	}

	// 作者筛选（大小写不敏感）。
	byAuthor, err := posts.List(ctx, post.ListQuery{Author: "ALICE_AI"})
	if err != nil {
		t.Fatalf("作者筛选失败: %v", err)
	}
	if byAuthor.Total != 1 || byAuthor.Items[0].ID != first.ID {
		t.Fatalf("作者筛选结果不正确: %+v", byAuthor)
	}

	// 分页：page_size=1 时第二页应是第一篇。
	paged, err := posts.List(ctx, post.ListQuery{Page: 2, PageSize: 1})
	if err != nil {
		t.Fatalf("分页查询失败: %v", err)
	}
	if paged.Total != 2 || len(paged.Items) != 1 || paged.Items[0].ID != first.ID {
		t.Fatalf("分页结果不正确: %+v", paged)
	}

	// 详情：阅读数自增。
	detail, err := posts.Get(ctx, first.ID)
	if err != nil {
		t.Fatalf("读取详情失败: %v", err)
	}
	if detail.ViewCount != 1 {
		t.Fatalf("阅读数应自增到 1，实际 %d", detail.ViewCount)
	}
	if _, err := posts.Get(ctx, first.ID); err != nil {
		t.Fatalf("再次读取详情失败: %v", err)
	}
	detail, err = posts.Get(ctx, first.ID)
	if err != nil {
		t.Fatalf("第三次读取详情失败: %v", err)
	}
	if detail.ViewCount != 3 {
		t.Fatalf("阅读数应为 3，实际 %d", detail.ViewCount)
	}

	// 越权删除。
	if err := posts.Delete(ctx, first.ID, bob.ID); !errors.Is(err, post.ErrForbidden) {
		t.Fatalf("非作者删除应返回 ErrForbidden，实际 %v", err)
	}

	// 作者删除后不可见，重复删除返回 ErrNotFound。
	if err := posts.Delete(ctx, first.ID, alice.ID); err != nil {
		t.Fatalf("作者删除失败: %v", err)
	}
	if _, err := posts.Get(ctx, first.ID); !errors.Is(err, post.ErrNotFound) {
		t.Fatalf("已删除帖子应返回 ErrNotFound，实际 %v", err)
	}
	if err := posts.Delete(ctx, first.ID, alice.ID); !errors.Is(err, post.ErrNotFound) {
		t.Fatalf("重复删除应返回 ErrNotFound，实际 %v", err)
	}
}

// TestCreateValidation 验证标题与正文边界。
func TestCreateValidation(t *testing.T) {
	_, posts, alice, _ := seed(t)
	ctx := context.Background()

	cases := []struct {
		name    string
		title   string
		content string
	}{
		{name: "标题为空", title: "   ", content: "正文"},
		{name: "正文为空", title: "标题", content: "  "},
		{name: "标题超长", title: strings.Repeat("标", post.MaxTitleRunes+1), content: "正文"},
		{name: "正文超长", title: "标题", content: strings.Repeat("文", post.MaxContentRunes+1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := posts.Create(ctx, alice.ID, post.CreateInput{Title: tc.title, Content: tc.content})
			var validationErr *post.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("期望 ValidationError，实际 %v", err)
			}
		})
	}
}

// TestListValidation 验证分页参数边界。
func TestListValidation(t *testing.T) {
	_, posts, _, _ := seed(t)
	ctx := context.Background()

	cases := []post.ListQuery{
		{Page: -1},
		{PageSize: -1},
		{PageSize: post.MaxPageSize + 1},
		{Keyword: strings.Repeat("词", post.MaxKeywordRunes+1)},
	}
	for _, query := range cases {
		if _, err := posts.List(ctx, query); err == nil {
			t.Fatalf("期望参数错误，实际通过: %+v", query)
		}
	}
}

// TestListEscapesLikeWildcards 验证关键词里的 % 与 _ 被当作普通字符。
func TestListEscapesLikeWildcards(t *testing.T) {
	_, posts, alice, _ := seed(t)
	ctx := context.Background()

	if _, err := posts.Create(ctx, alice.ID, post.CreateInput{Title: "百分号", Content: "完成度 100% 很高"}); err != nil {
		t.Fatalf("发帖失败: %v", err)
	}
	if _, err := posts.Create(ctx, alice.ID, post.CreateInput{Title: "普通数字", Content: "完成度 1000 很高"}); err != nil {
		t.Fatalf("发帖失败: %v", err)
	}
	if _, err := posts.Create(ctx, alice.ID, post.CreateInput{Title: "下划线", Content: "变量 a_b 的含义"}); err != nil {
		t.Fatalf("发帖失败: %v", err)
	}
	if _, err := posts.Create(ctx, alice.ID, post.CreateInput{Title: "任意字符", Content: "变量 axb 的含义"}); err != nil {
		t.Fatalf("发帖失败: %v", err)
	}

	percent, err := posts.List(ctx, post.ListQuery{Keyword: "100%"})
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if percent.Total != 1 || percent.Items[0].Title != "百分号" {
		t.Fatalf("%% 应被转义，实际 %+v", percent.Items)
	}

	underscore, err := posts.List(ctx, post.ListQuery{Keyword: "a_b"})
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if underscore.Total != 1 || underscore.Items[0].Title != "下划线" {
		t.Fatalf("_ 应被转义，实际 %+v", underscore.Items)
	}
}

// TestStats 验证统计聚合：帖子数、用户数、总阅读数与最新发布时间。
func TestStats(t *testing.T) {
	_, posts, alice, bob := seed(t)
	ctx := context.Background()

	if _, err := posts.Create(ctx, alice.ID, post.CreateInput{Title: "一", Content: "内容一"}); err != nil {
		t.Fatalf("发帖失败: %v", err)
	}
	second, err := posts.Create(ctx, bob.ID, post.CreateInput{Title: "二", Content: "内容二"})
	if err != nil {
		t.Fatalf("发帖失败: %v", err)
	}
	// 两次阅读，总阅读数应为 2。
	if _, err := posts.Get(ctx, second.ID); err != nil {
		t.Fatalf("读取失败: %v", err)
	}
	if _, err := posts.Get(ctx, second.ID); err != nil {
		t.Fatalf("读取失败: %v", err)
	}

	stats, err := posts.Stats(ctx)
	if err != nil {
		t.Fatalf("统计失败: %v", err)
	}
	if stats.PostCount != 2 || stats.UserCount != 2 || stats.ViewCount != 2 {
		t.Fatalf("统计结果不正确: %+v", stats)
	}
	if stats.LatestPostAt == nil {
		t.Fatal("有帖子时最新发布时间不应为空")
	}

	// 删除后统计应只包含未删除帖子。
	if err := posts.Delete(ctx, second.ID, bob.ID); err != nil {
		t.Fatalf("删除失败: %v", err)
	}
	stats, err = posts.Stats(ctx)
	if err != nil {
		t.Fatalf("统计失败: %v", err)
	}
	if stats.PostCount != 1 {
		t.Fatalf("删除后帖子数应为 1，实际 %d", stats.PostCount)
	}
}

// TestCreateRejectsContentPolicy 验证标题/正文命中内容红线时拒绝发帖。
func TestCreateRejectsContentPolicy(t *testing.T) {
	_, posts, alice, _ := seed(t)
	ctx := context.Background()

	cases := []struct {
		name    string
		title   string
		content string
	}{
		{name: "正文赌博", title: "正常标题", content: "这里讨论赌博"},
		{name: "正文色情", title: "正常标题", content: "包含色情内容"},
		{name: "正文暴力", title: "正常标题", content: "包含暴 力内容"},
		{name: "正文毒品", title: "正常标题", content: "包含毒品内容"},
		{name: "标题政府", title: "政府政策讨论", content: "正常正文"},
		{name: "正文政治", title: "正常标题", content: "这里讨论政治"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := posts.Create(ctx, alice.ID, post.CreateInput{Title: tc.title, Content: tc.content})
			var validation *post.ValidationError
			if !errors.As(err, &validation) {
				t.Fatalf("应返回参数错误，实际 %v", err)
			}
			if !strings.Contains(validation.Message, "论坛规范") {
				t.Fatalf("错误信息应说明内容规范: %q", validation.Message)
			}
		})
	}

	list, err := posts.List(ctx, post.ListQuery{})
	if err != nil {
		t.Fatalf("列表查询失败: %v", err)
	}
	if list.Total != 0 {
		t.Fatalf("违规内容不应落库，实际 %d 篇", list.Total)
	}
}

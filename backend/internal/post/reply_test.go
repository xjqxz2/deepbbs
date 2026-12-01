package post_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"deepbbs/internal/post"
)

// TestReplyCreateListAndPolicy 覆盖回帖创建、排序、分页、内容红线与帖子不存在。
func TestReplyCreateListAndPolicy(t *testing.T) {
	_, posts, alice, bob := seed(t)
	ctx := context.Background()

	thread, err := posts.Create(ctx, alice.ID, post.CreateInput{Title: "回帖测试", Content: "主帖正文"})
	if err != nil {
		t.Fatalf("创建主帖失败: %v", err)
	}

	first, err := posts.CreateReply(ctx, thread.ID, bob.ID, post.CreateReplyInput{Content: " 第一条回复 "})
	if err != nil {
		t.Fatalf("创建回帖失败: %v", err)
	}
	if first.Content != "第一条回复" || first.PostID != thread.ID {
		t.Fatalf("回帖内容/PostID 不正确: %+v", first)
	}
	if first.Author.Username != "bob_ai" {
		t.Fatalf("回帖作者不正确: %+v", first.Author)
	}

	second, err := posts.CreateReply(ctx, thread.ID, alice.ID, post.CreateReplyInput{Content: "第二条回复"})
	if err != nil {
		t.Fatalf("创建第二条回帖失败: %v", err)
	}

	result, err := posts.ListReplies(ctx, thread.ID, post.ReplyListQuery{})
	if err != nil {
		t.Fatalf("回帖列表失败: %v", err)
	}
	if result.Total != 2 || len(result.Items) != 2 {
		t.Fatalf("回帖数量不正确: total=%d len=%d", result.Total, len(result.Items))
	}
	if result.Items[0].ID != first.ID || result.Items[1].ID != second.ID {
		t.Fatalf("回帖应按时间正序: %+v", result.Items)
	}

	// 分页：page_size=1 只返回一条。
	page, err := posts.ListReplies(ctx, thread.ID, post.ReplyListQuery{Page: 1, PageSize: 1})
	if err != nil || len(page.Items) != 1 || page.Total != 2 {
		t.Fatalf("回帖分页不正确: %+v err=%v", page, err)
	}

	// 内容红线。
	_, err = posts.CreateReply(ctx, thread.ID, bob.ID, post.CreateReplyInput{Content: "这里讨论政府政策"})
	var validation *post.ValidationError
	if !errors.As(err, &validation) || !strings.Contains(validation.Message, "论坛规范") {
		t.Fatalf("违规回帖应返回内容规范错误，实际 %v", err)
	}

	// 空内容/超长内容。
	if _, err := posts.CreateReply(ctx, thread.ID, bob.ID, post.CreateReplyInput{Content: "  "}); !errors.As(err, &validation) {
		t.Fatalf("空回帖应返回参数错误，实际 %v", err)
	}
	if _, err := posts.CreateReply(ctx, thread.ID, bob.ID, post.CreateReplyInput{
		Content: strings.Repeat("a", post.MaxReplyContentRunes+1),
	}); !errors.As(err, &validation) {
		t.Fatalf("超长回帖应返回参数错误，实际 %v", err)
	}

	// 不存在的帖子。
	if _, err := posts.CreateReply(ctx, 999999, bob.ID, post.CreateReplyInput{Content: "正常回帖"}); !errors.Is(err, post.ErrNotFound) {
		t.Fatalf("不存在帖子应返回 ErrNotFound，实际 %v", err)
	}

	// 软删除帖子后，回帖创建/读取都应按不存在处理。
	if err := posts.Delete(ctx, thread.ID, alice.ID); err != nil {
		t.Fatalf("删除主帖失败: %v", err)
	}
	if _, err := posts.ListReplies(ctx, thread.ID, post.ReplyListQuery{}); !errors.Is(err, post.ErrNotFound) {
		t.Fatalf("已删除帖子的回帖列表应返回 ErrNotFound，实际 %v", err)
	}
}

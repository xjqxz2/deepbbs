package responses

// ReaderSessionResponse 是阅读端会话状态响应。
type ReaderSessionResponse struct {
	// Authenticated 表示当前请求是否携带有效的阅读端会话。
	Authenticated bool `json:"authenticated"`
}

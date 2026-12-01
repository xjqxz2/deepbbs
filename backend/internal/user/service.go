package user

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"deepbbs/internal/auth"
	"deepbbs/pkg/contentpolicy"

	"gorm.io/gorm"
)

const (
	// MinUsernameRunes 是用户名最小长度（按字符计）。
	MinUsernameRunes = 3
	// MaxUsernameRunes 是用户名最大长度（按字符计）。
	MaxUsernameRunes = 32
	// MinPasswordBytes 是密码最小字节数（bcrypt 要求不超过 72 字节）。
	MinPasswordBytes = 8
	// MaxPasswordBytes 是密码最大字节数，即 bcrypt 的硬上限。
	MaxPasswordBytes = 72
	// MaxDisplayNameRunes 是展示名最大长度（按字符计）。
	MaxDisplayNameRunes = 32
)

// usernamePattern 限定用户名只允许字母、数字、下划线与短横线。
// 服务端会先统一转小写，因此这里只匹配小写字符集。
var usernamePattern = regexp.MustCompile(`^[a-z0-9_-]+$`)

var (
	// ErrUsernameTaken 表示用户名已被占用。
	ErrUsernameTaken = errors.New("username already taken")
	// ErrInvalidCredentials 表示用户名或密码错误（不区分具体原因，防止账号枚举）。
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrNotFound 表示用户不存在。
	ErrNotFound = errors.New("user not found")
)

// ValidationError 是可直接展示给调用方的参数错误。
//
// Message 使用中文，HTTP 层映射为 40001，MCP 层映射为 `[40001] ...`。
type ValidationError struct {
	// Message 是面向用户的中文提示。
	Message string
}

// Error 实现 error 接口。
func (e *ValidationError) Error() string { return e.Message }

// newValidationError 构造参数错误。
func newValidationError(format string, args ...any) *ValidationError {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}

// RegisterInput 是注册所需的字段。
type RegisterInput struct {
	// Username 是原始用户名，服务层会 trim 并转小写后校验。
	Username string
	// Password 是明文密码，仅在内存中短暂存在。
	Password string
	// DisplayName 是可选的展示名，空字符串表示使用用户名。
	DisplayName string
}

// Service 是用户业务服务。
type Service struct {
	// db 是 GORM 句柄。
	db *gorm.DB
	// issuer 负责在注册/登录成功后签发 Token。
	issuer *auth.Issuer
}

// NewService 构造用户服务。
func NewService(db *gorm.DB, issuer *auth.Issuer) *Service {
	return &Service{db: db, issuer: issuer}
}

// Register 注册新用户并签发 Token。
//
// 入参：注册字段（原始输入）。
// 出参：创建成功的用户、Token、错误。
// 异常：
//   - 用户名/密码/展示名不合法 → *ValidationError；
//   - 用户名重复 → ErrUsernameTaken；
//   - 数据库错误 → 原始 error。
//
// 注意：用户名唯一性先做存在性检查，最终由唯一索引兜底（并发注册场景）。
func (s *Service) Register(ctx context.Context, in RegisterInput) (*User, auth.Token, error) {
	username, err := normalizeUsername(in.Username)
	if err != nil {
		return nil, auth.Token{}, err
	}
	if err := validatePassword(in.Password); err != nil {
		return nil, auth.Token{}, err
	}
	displayName, err := normalizeDisplayName(in.DisplayName, username)
	if err != nil {
		return nil, auth.Token{}, err
	}
	if contentpolicy.Check(displayName) != nil {
		return nil, auth.Token{}, newValidationError("展示名不符合论坛规范：禁止暴力、色情、赌博、毒品以及政府/政治相关言论")
	}

	exists, err := dalExistsByUsername(s.db.WithContext(ctx), username)
	if err != nil {
		return nil, auth.Token{}, err
	}
	if exists {
		return nil, auth.Token{}, ErrUsernameTaken
	}

	hashed, err := auth.HashPassword(in.Password)
	if err != nil {
		return nil, auth.Token{}, fmt.Errorf("密码哈希失败: %w", err)
	}

	u := &User{
		Username:     username,
		DisplayName:  displayName,
		PasswordHash: hashed,
	}
	if err := dalCreate(s.db.WithContext(ctx), u); err != nil {
		// 并发注册时唯一索引冲突：转换为业务错误，避免暴露 SQL 细节。
		if isUniqueConstraintError(err) {
			return nil, auth.Token{}, ErrUsernameTaken
		}
		return nil, auth.Token{}, err
	}

	token, err := s.issuer.Issue(u.ID, u.Username)
	if err != nil {
		return nil, auth.Token{}, fmt.Errorf("签发 Token 失败: %w", err)
	}
	return u, token, nil
}

// Login 校验凭据并签发 Token。
//
// 异常：参数缺失或凭据错误统一返回 ErrInvalidCredentials（40001/40101 由调用方决定），
// 从而避免通过错误信息枚举有效用户名。
func (s *Service) Login(ctx context.Context, username, password string) (*User, auth.Token, error) {
	normalized := strings.ToLower(strings.TrimSpace(username))
	if normalized == "" || password == "" {
		return nil, auth.Token{}, ErrInvalidCredentials
	}

	u, err := dalGetByUsername(s.db.WithContext(ctx), normalized)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, auth.Token{}, ErrInvalidCredentials
		}
		return nil, auth.Token{}, err
	}
	if !auth.VerifyPassword(u.PasswordHash, password) {
		return nil, auth.Token{}, ErrInvalidCredentials
	}

	token, err := s.issuer.Issue(u.ID, u.Username)
	if err != nil {
		return nil, auth.Token{}, fmt.Errorf("签发 Token 失败: %w", err)
	}
	return u, token, nil
}

// ByID 按主键查询用户；不存在时返回 ErrNotFound。
func (s *Service) ByID(ctx context.Context, id uint) (*User, error) {
	u, err := dalGetByID(s.db.WithContext(ctx), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return u, nil
}

// Count 返回用户总数。
//
// 该方法满足 post.UserCounter 消费方接口，用于论坛统计，避免 post 直接查 users 表。
func (s *Service) Count(ctx context.Context) (int64, error) {
	return dalCount(s.db.WithContext(ctx))
}

// normalizeUsername 统一小写并校验格式。
func normalizeUsername(raw string) (string, error) {
	username := strings.ToLower(strings.TrimSpace(raw))
	if username == "" {
		return "", newValidationError("用户名不能为空")
	}
	length := utf8.RuneCountInString(username)
	if length < MinUsernameRunes || length > MaxUsernameRunes {
		return "", newValidationError("用户名长度需为 %d-%d 个字符", MinUsernameRunes, MaxUsernameRunes)
	}
	if !usernamePattern.MatchString(username) {
		return "", newValidationError("用户名只能包含字母、数字、下划线和短横线")
	}
	return username, nil
}

// validatePassword 校验密码字节长度（bcrypt 以字节计，中文密码会占用更多字节）。
func validatePassword(password string) error {
	length := len(password)
	if length < MinPasswordBytes {
		return newValidationError("密码至少需要 %d 个字节（约 %d 个字符）", MinPasswordBytes, MinPasswordBytes)
	}
	if length > MaxPasswordBytes {
		return newValidationError("密码不能超过 %d 个字节", MaxPasswordBytes)
	}
	return nil
}

// normalizeDisplayName 处理展示名：空白表示沿用用户名。
func normalizeDisplayName(raw, fallback string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return fallback, nil
	}
	if utf8.RuneCountInString(name) > MaxDisplayNameRunes {
		return "", newValidationError("展示名不能超过 %d 个字符", MaxDisplayNameRunes)
	}
	return name, nil
}

// isUniqueConstraintError 判断是否为唯一索引冲突。
// modernc SQLite 的错误文本包含 "UNIQUE constraint failed"；这里做宽松匹配，
// 避免绑定具体驱动的错误类型。
func isUniqueConstraintError(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "unique")
}

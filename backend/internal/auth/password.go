package auth

import "golang.org/x/crypto/bcrypt"

// bcryptCost 是 bcrypt 的计算成本。
// 10 是 bcrypt.DefaultCost，单次哈希约几十毫秒，兼顾安全与登录体验。
const bcryptCost = bcrypt.DefaultCost

// HashPassword 生成 bcrypt 哈希。
//
// 入参：明文密码（调用方需先校验长度 8-72 字节，bcrypt 上限为 72 字节）。
// 出参：可直接入库的哈希字符串；算法错误时返回 error。
func HashPassword(plain string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// VerifyPassword 校验明文密码是否与哈希匹配。
//
// 返回 true 表示匹配；哈希损坏、密码错误或算法不匹配均返回 false。
// 注意：本方法不区分“密码错误”和“用户不存在”，调用方应统一返回模糊提示。
func VerifyPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

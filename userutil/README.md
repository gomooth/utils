# userutil 用户相关处理工具

## 密码

基于 `bcrypt` 实现的密码加密与校验。

- `userutil.Sum(password string) (string, error)` 加密密码，返回 bcrypt 哈希值
- `userutil.Check(input, hash string) bool` 检查明文密码是否与哈希值匹配，无法区分密码错误和哈希格式损坏
- `userutil.CheckWithError(input, hash string) (bool, error)` 检查明文密码是否与哈希值匹配，并返回详细错误
  - `(true, nil)` 匹配，`(false, nil)` 密码不匹配，`(false, err)` 哈希格式损坏或其他错误

注意事项：

- 密码前后空白字符会被自动忽略
- 空密码会被拒绝（`Sum` 返回错误，`Check` 返回 false）
- bcrypt 仅使用密码的前 72 字节，超过 72 字节会返回 `ErrPasswordTooLong` 错误

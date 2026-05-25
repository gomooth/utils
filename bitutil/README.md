# bitutil 位处理工具

所有函数均支持泛型无符号整数类型：`uint`、`uint8`、`uint16`、`uint32`、`uint64`、`uintptr`

## 位操作

- `bitutil.HasBitAt[T](n T, pos uint) bool` 检查无符号整数中从右数第 pos 位是否为 1（pos 0-based），超出类型位宽返回 false
- `bitutil.SetBit[T](n T, pos uint) T` 将无符号整数中从右数第 pos 位设置为 1（pos 0-based），超出类型位宽返回原值
- `bitutil.ClearBit[T](n T, pos uint) T` 将无符号整数中从右数第 pos 位设置为 0（pos 0-based），超出类型位宽返回原值
- `bitutil.ToggleBit[T](n T, pos uint) T` 将无符号整数中从右数第 pos 位取反（pos 0-based），超出类型位宽返回原值

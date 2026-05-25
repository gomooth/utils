# valutil 值处理工具

## 断言

- `valutil.IsNil[T](v T) bool` 判断任意类型的值是否为 `nil`。支持指针、slice、map、channel、func、interface 和 unsafe.Pointer 类型

## 类型强制转换

### Boolean

- `valutil.Bool[T](value T) bool` 将任意值转成 `bool`，转换失败则返回 false
- `valutil.BoolWith[T](value T, defaulted bool) bool` 将任意值转成 `bool`，转换失败则返回 defaulted
- `valutil.MustBool[T](value T) (bool, error)` 将任意值转成 `bool`，转换失败则返回错误

转换规则如下：

1. 如果传入值是 boolean，直接强制转换返回；
2. 如果传入值是 string，则按以下规则转换：

    - "true, yes, y" -> true
    - "false, no, n" -> false
    - "" -> false
    - "0.0···001 ... 1 ... ∞" -> true
    - "-∞ ... -1 ... -0.1 ... 0" -> false
    - "NaN, Inf" -> ERROR
    - "other word" -> ERROR

3. 如果传入值是 数字，大于零返回 true，否则返回 false

    - 0.0···001 ... 1 ... ∞ -> true
    - -∞ ... -1 ... -0.1 ... 0 -> false
    - NaN, Inf -> ERROR

4. 如果传入值是其他类型，则返回 ERROR

### Integer

- `valutil.Int[T](value T) int` 将任意值转成整数，转换失败则返回 0
- `valutil.IntWith[T](value T, defaulted int) int` 将任意值转成整数，转换失败则返回 defaulted
- `valutil.MustInt[T](value T) (int, error)` 将任意值转成整数，转换失败则返回错误

规则如下：

1. 如果输入值是 数字，则直接转换（浮点数截断小数部分，溢出返回 `ErrOverflow`）；
2. 如果输入值是 `boolean`，则 `true` 转为 1；`false` 转为 0；
3. 如果输入值是 `string`，则按字符串转换规则：

    - 支持十进制数字字符串
    - 支持十六进制（`0x`/`0X` 前缀）和八进制（`0o`/`0O` 前缀）
    - 支持浮点数字符串（截断小数部分）
    - "true", "yes", "y" --> 1
    - "false", "no", "n" --> 0

4. 如果输入值是其他类型，则返回 ERROR

## 值和指针转换

- `valutil.Ptr[T](v T) *T` 返回值的指针
- `valutil.Val[T](p *T) T` 返回指针的值，指针为 nil 则返回类型零值
- `valutil.SlicePtr[T](s []T) []*T` 将值切片转换为指针切片（返回的指针指向原切片底层数组）
- `valutil.SliceVal[T](s []*T) []T` 将指针切片转换为值切片（nil 指针转为类型零值）

## 随机数

所有随机数函数均支持泛型数字类型（`int`、`int8`~`int64`、`uint`、`uint8`~`uint64`、`float32`、`float64`）。

- `valutil.Rand[T](min, max T) T` 生成 `[min, max)` 范围内的随机数；`max <= min` 时返回 `min`；float 类型 NaN/Inf 输入返回零值
- `valutil.SecureRand[T](min, max T) (T, error)` 生成 `[min, max)` 范围内的加密安全随机数；`min > max` 返回 `ErrInvalidRange`
- `valutil.RandAlphanum(n int) string` 生成 n 长度的随机字符串（字母+数字），n <= 0 返回空字符串
- `valutil.RandSafeAlphanum(n int) string` 生成 n 长度的随机易辨识字符串。排除易混淆字符（如 `0/O`、`1/l/I`、`2/Z`），适合用于验证码、密码等需要人工识别的场景

## 错误变量

| 变量 | 说明 |
|------|------|
| `ErrInvalidIntString` | 无效的整数字符串 |
| `ErrInvalidBoolString` | 无效的布尔字符串 |
| `ErrUnsupportedType` | 不支持的转换类型 |
| `ErrOverflow` | 转换时值溢出 |
| `ErrInvalidRange` | 无效范围（min > max） |

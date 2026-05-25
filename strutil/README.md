# strutil 字符串处理工具

## 格式转换

- `strutil.Snake(s string) string` 驼峰转蛇形字符串
  - XxYy --> xx_yy
  - AaBB --> aa_bb
  - HTMLElement --> html_element
  - 支持已有分隔符（`_`、`-`、`.`）后不重复插入下划线
- `strutil.Camel(s string) string` 蛇形转驼峰字符串（PascalCase，每个单词首字母大写）
  - xx_yy --> XxYy
  - XML_http_request --> XMLHttpRequest
  - 支持 `_` 和 `-` 作为单词分隔符

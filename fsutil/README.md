# fsutil 文件处理工具

## 大文件处理

- `fsutil.BlockRead(fileName string, handle func([]byte) error) error` 分块读取大文件，每次最多读取 4KB 内容
  - `handle` 接收的 `[]byte` 在下次迭代时会被复用，不要保存该切片的引用；如需保留数据，请在 `handle` 内复制

## 文件下载

- `fsutil.Download(filename, remoteUrl string) error` 下载远程文件，默认超时 30 秒，仅支持 http/https 协议
  - 写入临时文件成功后再原子替换，避免下载失败时丢失已有文件
  - 禁止 HTTPS → HTTP 降级重定向
- `fsutil.DownloadWithTimeout(filename, remoteUrl string, timeout time.Duration) error` 下载远程文件，支持自定义超时

## 文件及目录处理

- `fsutil.Exist(filename string) bool` 判断文件是否存在
- `fsutil.PathExist(path string) bool` 判断路径/目录是否存在
- `fsutil.IsDir(path string) bool` 判断所给路径是否为文件夹

- `fsutil.Clear(filePath string, opts ...ClearOptionFunc) error` 清理路径：若为文件则删除文件，若为目录则删除目录下所有内容但保留目录本身
  - `fsutil.WithFollowSymlink()` 清理时跟随符号链接（默认不跟随，只删除链接本身）

- `fsutil.Copy(src, dst string) (int64, error)` 复制文件，自动创建不存在的目录，文件已存在则原子覆盖
- `fsutil.CopyFile(src, dst string, overwrite bool) (int64, error)` 复制文件，自动创建不存在的目录
  - `overwrite=true` 时写入临时文件后原子替换，避免覆盖失败时丢失已有文件
  - `overwrite=false` 时使用 `O_EXCL` 原子创建，避免 TOCTOU 竞态
- `fsutil.CopyPath(src, dst string) error` 递归复制目录，自动创建不存在的目录，文件已存在则覆盖
  - 自动检测并阻止 dst 为 src 子目录时的递归复制
  - 失败时自动清理已复制的部分

## Base64 编码

- `fsutil.Read2Base64(path string) (string, error)` 读文件并返回内容的 `base64` 编码，一般用在图片处理时。大文件建议使用 `Read2Base64Writer`
- `fsutil.Read2Base64Writer(dst io.Writer, path string) error` 读文件并将 `base64` 编码写入 `dst`，适用于大文件场景

## Hash

- `fsutil.QiNiuFileHash(filepath string) (string, error)` 获得文件内容的 hash
- `fsutil.QiNiuHash(f io.Reader, fsize int64) (string, error)` 获得指定长度内容的 hash

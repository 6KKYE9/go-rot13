# go-rot13

零依赖的 ROT13 替换密码工具。ROT13 编解码是同一个操作（13+13=26）。

## 功能

- 文本/管道转换
- 文件转换（`-f`）

## 用法

```bash
go run . "Hello, World!"     # Uryyb, Jbeyq!
echo "Hello" | go run .
go run . -f secret.txt
```

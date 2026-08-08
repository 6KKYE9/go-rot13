# go-rot13

又在终端里为个编码解码去开浏览器搜网页？别了，一行命令的事。

ROT13 替换密码。编和解是同一个操作（字母移 13 位，26 个一循环）。

```bash
go run . "Hello, World!"     # Uryyb, Jbeyq!
echo "Hello" | go run .
go run . -f secret.txt
go run . -f secret.txt -o secret.rot   # 结果写到文件
go run . -rot 3 "ABC"                  # DEF（凯撒密码，自定义偏移）
```

能处理命令行文本、管道输入，也能用 `-f` 读文件；`-o` 把结果写到文件，`-rot N` 自定义字母偏移（默认 13，即标准 ROT13）。

## 实现要点

- 字母做偏移替换，非字母字符（数字、中文、标点）原样保留。
- 偏移量支持任意整数，内部取模 26 并归一化到 `[0,26)`，所以 `-rot -1` 也正确（A→Z）。
- 标准输入用 `io.ReadAll` 一次性读取，避免 `bufio.Scanner` 默认 64KB 行缓冲截断超长输入。
- 编和解是同一函数：`rot13(rot13(x)) == x`。

## 测试

`main_test.go` 覆盖：基础转换、ROT13 往返还原、非字母保留、自定义偏移与取模（含负偏移）、13 偏移往返。

```bash
go test ./...
```

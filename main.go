// go-rot13 是一个零依赖的 ROT13 替换密码工具（编解码同一函数，因 13+13=26）。
// 用法：
//   go run . <文本>           转换文本
//   go run . -f <文件>        转换文件内容到标准输出
// 例：
//   go run . "Hello, World!"
//   echo "Hello" | go run .
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fileMode := false
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "-f" {
		fileMode = true
		args = args[1:]
	}

	if fileMode {
		if len(args) < 1 {
			fmt.Println("用法: go-rot13 -f <文件>")
			os.Exit(1)
		}
		data, err := os.ReadFile(args[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "读文件失败: %v\n", err)
			os.Exit(1)
		}
		os.Stdout.Write([]byte(rot13(string(data))))
		return
	}

	// 没给参数就从标准输入读（支持管道）。
	if len(args) == 0 {
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			fmt.Println(rot13(sc.Text()))
		}
		return
	}
	fmt.Println(rot13(joinArgs(args)))
}

func joinArgs(a []string) string {
	out := ""
	for i, s := range a {
		if i > 0 {
			out += " "
		}
		out += s
	}
	return out
}

// rot13 对字母做 ROT13 替换，非字母字符原样保留。
func rot13(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			out = append(out, 'a'+((r-'a'+13)%26))
		case r >= 'A' && r <= 'Z':
			out = append(out, 'A'+((r-'A'+13)%26))
		default:
			out = append(out, r)
		}
	}
	return string(out)
}

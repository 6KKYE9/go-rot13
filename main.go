// go-rot13 是 ROT13 替换密码工具（编解码同一函数，因 13+13=26）。
// 用法：
//   go run . <文本>           转换文本
//   echo "Hello" | go run .   从标准输入转换（支持管道）
//   go run . -f <文件>        转换文件内容
//   go run . -o <文件>        把结果写到文件（可配合 -f 或 stdin）
//   go run . -rot 13          自定义偏移量（默认 13，即标准 ROT13；如 3 即凯撒密码）
// 例：
//   go run . "Hello, World!"
//   echo "Hello" | go run .
//   go run . -f secret.txt -o secret.rot
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	inFile := flag.String("f", "", "输入文件（缺省则从参数或标准输入读取）")
	outFile := flag.String("o", "", "输出文件（缺省则输出到标准输出）")
	shift := flag.Int("rot", 13, "字母偏移量（默认 13 = ROT13）")
	flag.Parse()

	var src []byte
	var err error

	if *inFile != "" {
		src, err = os.ReadFile(*inFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "读文件失败: %v\n", err)
			os.Exit(1)
		}
	} else if len(flag.Args()) > 0 {
		src = []byte(joinArgs(flag.Args()))
	} else {
		// 没给参数就从标准输入读（支持管道），用 ReadAll 避免 Scanner 的行缓冲上限截断长输入。
		src, err = io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "读标准输入失败: %v\n", err)
			os.Exit(1)
		}
	}

	out := rotN(string(src), *shift)

	if *outFile != "" {
		if err := os.WriteFile(*outFile, []byte(out), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "写文件失败: %v\n", err)
			os.Exit(1)
		}
		return
	}
	fmt.Print(out)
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

// rotN 对字母做偏移替换，非字母字符（含中文、标点、数字）原样保留。
// shift 可为任意整数；对大小写字母分别按 26 个一循环处理。
func rotN(s string, shift int) string {
	out := make([]rune, 0, len(s))
	shift = shift%26 + 26 // 归一化到 [0,26)
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			out = append(out, 'a'+rune((int(r-'a')+shift)%26))
		case r >= 'A' && r <= 'Z':
			out = append(out, 'A'+rune((int(r-'A')+shift)%26))
		default:
			out = append(out, r)
		}
	}
	return string(out)
}

// rot13 是 rotN 的特例，编解码同一函数（13+13=26）。
func rot13(s string) string {
	return rotN(s, 13)
}

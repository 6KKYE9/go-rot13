package main

import "testing"

func TestRot13Basic(t *testing.T) {
	got := rot13("Hello, World!")
	want := "Uryyb, Jbeyq!"
	if got != want {
		t.Errorf("rot13(%q) = %q, want %q", "Hello, World!", got, want)
	}
}

func TestRot13RoundTrip(t *testing.T) {
	// ROT13 编解码同一函数：两次变换应还原原文。
	src := "The quick brown fox jumps over 13 lazy dogs!"
	if rot13(rot13(src)) != src {
		t.Errorf("rot13(rot13(%q)) != 原文", src)
	}
}

func TestRot13PreservesNonLetters(t *testing.T) {
	// 数字、中文、标点应原样保留。
	src := "123 中文！@#"
	if got := rot13(src); got != src {
		t.Errorf("rot13 非字母应保留: got %q, want %q", got, src)
	}
}

func TestRotNShift(t *testing.T) {
	// shift=3 即凯撒密码：A->D。
	if got := rotN("ABC", 3); got != "DEF" {
		t.Errorf("rotN(ABC,3) = %q, want DEF", got)
	}
	// 负偏移也能正确归一化：A 偏移 -1 -> Z。
	if got := rotN("A", -1); got != "Z" {
		t.Errorf("rotN(A,-1) = %q, want Z", got)
	}
	// 大于 26 的偏移应取模：A 偏移 29 == 偏移 3 -> D。
	if got := rotN("A", 29); got != "D" {
		t.Errorf("rotN(A,29) = %q, want D", got)
	}
}

func TestRotNRoundTrip(t *testing.T) {
	// 仅当 shift*2 能整除 26 时 rotN 才原地还原；13 满足（13+13=26）。
	src := "Mixed Case 123 与中文!"
	if rotN(rotN(src, 13), 13) != src {
		t.Errorf("rotN 13 往返失败")
	}
}

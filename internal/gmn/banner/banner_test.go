package banner

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTextIsFourEqualWidthLines(t *testing.T) {
	lines := strings.Split(strings.TrimSuffix(Text(), "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("7 段のドットを上下 2 段ずつ半角ブロックにまとめると 4 行のはず: got %d 行\n%s", len(lines), Text())
	}
	width := utf8.RuneCountInString(lines[0])
	for i, l := range lines {
		if utf8.RuneCountInString(l) != width {
			t.Errorf("%d 行目の幅が %d で、1 行目の %d と違う", i+1, utf8.RuneCountInString(l), width)
		}
	}
	if width > 60 {
		t.Errorf("幅 %d は 80 桁の端末で窮屈", width)
	}
}

func TestTextUsesOnlyBlockCharacters(t *testing.T) {
	for _, r := range Text() {
		if !strings.ContainsRune(" ▀▄█\n", r) {
			t.Fatalf("ブロック文字と空白以外 %q が入っている(色や制御文字を出さない)", r)
		}
	}
}

func TestTextDrawsThePromptOnTheLeft(t *testing.T) {
	// 「>」の 1 段目(左上の 1 マス)が、1 行目の先頭に上半分のブロックとして出る
	if !strings.HasPrefix(Text(), "▀") {
		t.Fatalf("先頭が「>」の左上のマスになっていない:\n%s", Text())
	}
}

// Package banner は Gmn CLI のロゴ「> GMN CLI」を、端末の半角ブロック文字で描く。
//
// README の冒頭の絵(.github/assets/gmn-wordmark.svg)と同じ 5x7 のドット文字で、I は上下の横棒を残して柱を 2 本にし、
// 双子座の記号(Gemini の名前の元)を兼ねる。7 段のドットを上下 2 段ずつ ▀ ▄ █ にまとめて 4 行にする。
// 色や制御文字は付けない(NO_COLOR やモノクロの端末でもそのまま読める)。
package banner

import "strings"

// glyphs は 5x7 のドット文字。X が点いたマス。
var glyphs = map[rune][7]string{
	'>': {"X...", ".X..", "..X.", "...X", "..X.", ".X..", "X..."},
	'G': {".XXX.", "X...X", "X....", "X.XXX", "X...X", "X...X", ".XXX."},
	'M': {"X...X", "XX.XX", "X.X.X", "X.X.X", "X...X", "X...X", "X...X"},
	'N': {"X...X", "XX..X", "X.X.X", "X..XX", "X...X", "X...X", "X...X"},
	'C': {".XXX.", "X...X", "X....", "X....", "X....", "X...X", ".XXX."},
	'L': {"X....", "X....", "X....", "X....", "X....", "X....", "XXXXX"},
	'I': {"XXXXX", ".X.X.", ".X.X.", ".X.X.", ".X.X.", ".X.X.", "XXXXX"},
	' ': {"..", "..", "..", "..", "..", "..", ".."},
}

// 名前の表記は Gmn CLI だが、ロゴは README の絵と同じく大文字で組む
const word = "> GMN CLI"

// Text は文字組みを 4 行の文字列で返す(末尾に改行を付ける)。
func Text() string {
	var rows [8]string // 7 段に、下の空き 1 段を足して 2 段ずつ組めるようにする
	for i, ch := range word {
		g := glyphs[ch]
		for r := 0; r < 7; r++ {
			if i > 0 {
				rows[r] += "." // 字と字のあいだを 1 マス空ける
			}
			rows[r] += g[r]
		}
	}
	rows[7] = strings.Repeat(".", len(rows[0]))
	var b strings.Builder
	for r := 0; r < 8; r += 2 {
		for c := 0; c < len(rows[r]); c++ {
			top, bottom := rows[r][c] == 'X', rows[r+1][c] == 'X'
			switch {
			case top && bottom:
				b.WriteRune('█')
			case top:
				b.WriteRune('▀')
			case bottom:
				b.WriteRune('▄')
			default:
				b.WriteRune(' ')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

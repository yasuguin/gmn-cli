package configurecmd

import (
	"bytes"
	"testing"

	"github.com/google-gemini/gemini-api-cli/internal/gmn/banner"
	"github.com/google-gemini/gemini-api-cli/internal/interactive"
)

func TestWriteLogoOnlyAboveTheTUIForm(t *testing.T) {
	cases := []struct {
		mode interactive.FormMode
		want string
	}{
		{interactive.FormTUI, banner.Text() + "\n"},
		{interactive.FormAccessible, ""}, // 読み上げではブロック文字が意味をなさない
		{interactive.FormOff, ""},        // フォームを開かない(エージェント・CI・パイプ)ときは出さない
	}
	for _, tc := range cases {
		var b bytes.Buffer
		writeLogo(&b, tc.mode)
		if b.String() != tc.want {
			t.Errorf("mode %v: got %q, want %q", tc.mode, b.String(), tc.want)
		}
	}
}

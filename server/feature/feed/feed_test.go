package feed

import (
	"testing"

	"golang.org/x/text/encoding/japanese"
)

func TestDecodeHTML(t *testing.T) {
	shiftJIS := func(s string) []byte {
		b, err := japanese.ShiftJIS.NewEncoder().Bytes([]byte(s))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	tests := map[string]struct {
		raw         []byte
		contentType string
		want        string
	}{
		"encoding in the meta tag": {
			raw:         shiftJIS(`<meta charset="shift_jis"><title>日本語</title>`),
			contentType: "text/html",
			want:        `<meta charset="shift_jis"><title>日本語</title>`,
		},
		"encoding in the content type": {
			raw:         shiftJIS(`<title>日本語</title>`),
			contentType: "text/html; charset=Shift_JIS",
			want:        `<title>日本語</title>`,
		},
		"no content type": {
			raw:  shiftJIS(`<html><meta charset="shift_jis"><title>日本語</title></html>`),
			want: `<html><meta charset="shift_jis"><title>日本語</title></html>`,
		},
		"invalid bytes in UTF-8": {
			raw:         []byte("<title>a\xffb</title>"),
			contentType: "text/html; charset=utf-8",
			want:        "<title>a�b</title>",
		},
		"XHTML": {
			raw:         []byte("<title>a</title>"),
			contentType: "application/xhtml+xml",
			want:        "<title>a</title>",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := decodeHTML(tt.raw, tt.contentType)
			if err != nil {
				t.Fatalf("got %v, want a nil error", err)
			}
			if string(got) != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("not an HTML page", func(t *testing.T) {
		if _, err := decodeHTML([]byte(`{"title": "a"}`), "application/json"); err == nil {
			t.Error("got a nil error, want an error")
		}
	})
}

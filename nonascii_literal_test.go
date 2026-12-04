package uawk_test

import (
	"strings"
	"testing"

	"github.com/kolkov/uawk"
)

// TestNonASCIIProgramText checks programs whose string literals, regex
// literals and comments contain non-ASCII text. The lexer used to decode each
// UTF-8 character and keep only its low byte, so "я" became "O", and a
// character whose low byte is a quote, slash, newline or NUL ended a string,
// a regex or the whole program early.
//
// Expected values are gawk 5.1.0 output. Cases that depend on byte positions
// (length, substr, index) were run with LC_ALL=C, where gawk counts bytes as
// uawk does; the others with LC_ALL=C.UTF-8.
func TestNonASCIIProgramText(t *testing.T) {
	tests := []struct {
		name    string
		program string
		input   string
		want    string
	}{
		{"print Cyrillic", `BEGIN { print "привет мир" }`, "", "привет мир\n"},
		{"print Latin-1 letters", `BEGIN { print "café", "naïve" }`, "", "café naïve\n"},
		{"print CJK and emoji", `BEGIN { print "日本語", "🎉" }`, "", "日本語 🎉\n"},
		{"printf non-ASCII arguments", `BEGIN { printf "%s|%s\n", "ü", "€" }`, "", "ü|€\n"},
		{"length counts bytes", `BEGIN { print length("привет") }`, "", "12\n"},
		{"substr by bytes", `BEGIN { print substr("яблоко", 3, 4) }`, "", "бл\n"},
		{"index by bytes", `BEGIN { print index("abc日本", "本") }`, "", "7\n"},
		{"literal matches regex literal", `BEGIN { print ("я" ~ /я/), ("café" ~ /^caf.$/) }`, "", "1 1\n"},
		{"literal equality", `BEGIN { print ("я" == "я"), ("ая" == "аб") }`, "", "1 0\n"},
		{"field equals literal", `$1 == "привет" { print "yes" }`, "привет мир", "yes\n"},
		{"literal as replacement", `{ gsub(/o/, "о"); print }`, "foo", "fоо\n"},
		{"literal as dynamic regex", `{ sub("мир", "world"); print }`, "привет мир", "привет world\n"},
		{"rune with low byte quote", `BEGIN { print "aĢb" }`, "", "aĢb\n"},
		{"rune with low byte newline", `BEGIN { print "xĊy" }`, "", "xĊy\n"},
		{"rune with low byte backslash", `BEGIN { print "Ŝ\101" }`, "", "ŜA\n"},
		{"rune with low byte slash in regex", `BEGIN { print ("į" ~ /į/) }`, "", "1\n"},
		{"rune with low byte newline in regex", `BEGIN { print ("Ċ" ~ /^Ċ$/) }`, "", "1\n"},
		{"octal escape after multi-byte", `BEGIN { print "я\101я" }`, "", "яAя\n"},
		{"comment with rune whose low byte is NUL", "BEGIN { print \"x\" } # \u0100\nBEGIN { print \"y\" }", "", "x\ny\n"},
		{"invalid UTF-8 byte kept as is", "BEGIN { print \"caf\xe9\" }", "", "caf\xe9\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := ""
			if tt.input != "" {
				input = tt.input + "\n"
			}
			got, err := uawk.Run(tt.program, strings.NewReader(input), nil)
			if err != nil {
				t.Fatalf("Run(%q) error = %v", tt.program, err)
			}
			if got != tt.want {
				t.Errorf("Run(%q) on %q = %q, want %q", tt.program, tt.input, got, tt.want)
			}
		})
	}
}

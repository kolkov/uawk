package lexer

import (
	"testing"

	"github.com/kolkov/uawk/internal/token"
)

// The lexer used to decode each UTF-8 character and keep only its low byte.
// Several cases use characters whose low byte is AWK syntax:
// Ā U+0100 (NUL, end of input), Ċ U+010A (newline), Ģ U+0122 ("),
// ħ U+0127 ('), į U+012F (/), Ŝ U+015C (\).

func TestScanNonASCIIStrings(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Cyrillic", `"привет"`, "привет"},
		{"Latin-1 letters", `"café"`, "café"},
		{"CJK", `"日本語"`, "日本語"},
		{"emoji", `"🎉"`, "🎉"},
		{"low byte NUL", `"Ā"`, "Ā"},
		{"low byte newline", `"xĊy"`, "xĊy"},
		{"low byte double quote", `"aĢb"`, "aĢb"},
		{"low byte single quote", `'ħ'`, "ħ"},
		{"low byte backslash before escape", `"Ŝ\101"`, "ŜA"},
		{"escapes around multi-byte", `"я\tя\n"`, "я\tя\n"},
		{"unknown escape before multi-byte", `"\я"`, "я"},
		{"invalid UTF-8 byte", "\"caf\xe9\"", "caf\xe9"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewFromString(tt.input)
			tok := l.Scan()
			if tok.Type != token.STRING {
				t.Fatalf("expected STRING for %q, got %v (%q)", tt.input, tok.Type, tok.Value)
			}
			if tok.Value != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, tok.Value)
			}
			if tok := l.Scan(); tok.Type != token.EOF {
				t.Errorf("expected EOF after string, got %v (%q)", tok.Type, tok.Value)
			}
		})
	}
}

func TestScanNonASCIIRegex(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"low byte NUL", `~ /Ā/`, "Ā"},
		{"low byte newline", `~ /Ċ+/`, "Ċ+"},
		{"low byte slash", `~ /į/`, "į"},
		{"low byte backslash", `~ /Ŝ/`, "Ŝ"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewFromString(tt.input)
			l.Scan() // ~
			tok := l.Scan()
			if tok.Type != token.REGEX {
				t.Fatalf("expected REGEX for %q, got %v (%q)", tt.input, tok.Type, tok.Value)
			}
			if tok.Value != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, tok.Value)
			}
			if tok := l.Scan(); tok.Type != token.EOF {
				t.Errorf("expected EOF after regex, got %v (%q)", tok.Type, tok.Value)
			}
		})
	}
}

func TestScanNonASCIIComments(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"low byte NUL", "x # Ā\ny"},
		{"low byte newline", "x # Ċ z\ny"},
	}

	want := []Token{
		{Type: token.NAME, Value: "x"},
		{Type: token.NEWLINE},
		{Type: token.NAME, Value: "y"},
		{Type: token.EOF},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewFromString(tt.input)
			for i, exp := range want {
				tok := l.Scan()
				if tok.Type != exp.Type || tok.Value != exp.Value {
					t.Fatalf("token[%d]: expected %v %q, got %v %q", i, exp.Type, exp.Value, tok.Type, tok.Value)
				}
			}
		})
	}
}

// Non-ASCII characters are not valid outside strings, regexes and comments
// (gawk and mawk reject them too). The ILLEGAL token carries the whole
// character, or \xNN for a byte that isn't valid UTF-8.
func TestScanNonASCIIOutsideLiterals(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Token
	}{
		{"Cyrillic name", "я", []Token{
			{Type: token.ILLEGAL, Value: "я"},
			{Type: token.EOF},
		}},
		{"CJK between names", "x日y", []Token{
			{Type: token.NAME, Value: "x"},
			{Type: token.ILLEGAL, Value: "日"},
			{Type: token.NAME, Value: "y"},
			{Type: token.EOF},
		}},
		{"invalid UTF-8 byte", "\xe9", []Token{
			{Type: token.ILLEGAL, Value: `\xe9`},
			{Type: token.EOF},
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewFromString(tt.input)
			for i, exp := range tt.want {
				tok := l.Scan()
				if tok.Type != exp.Type || tok.Value != exp.Value {
					t.Fatalf("token[%d]: expected %v %q, got %v %q", i, exp.Type, exp.Value, tok.Type, tok.Value)
				}
			}
		})
	}
}

// Columns are byte offsets on the line (token.Position), so a multi-byte
// character advances the column by its length in bytes.
func TestScanNonASCIIPositions(t *testing.T) {
	l := NewFromString("\"я\" x\n# 日本\ny")
	want := []token.Position{
		{Line: 1, Column: 1, Offset: 0},  // "я"
		{Line: 1, Column: 6, Offset: 5},  // x
		{Line: 1, Column: 7, Offset: 6},  // newline
		{Line: 2, Column: 9, Offset: 15}, // newline after comment
		{Line: 3, Column: 1, Offset: 16}, // y
	}
	for i, exp := range want {
		tok := l.Scan()
		if tok.Pos != exp {
			t.Errorf("token[%d] %v %q: expected pos %+v, got %+v", i, tok.Type, tok.Value, exp, tok.Pos)
		}
	}
}

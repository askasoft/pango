package str

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestIsEmpty(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"abacaba", false},
		{"", true},
	}
	for i, c := range cs {
		a := IsEmpty(c.s)
		if a != c.w {
			t.Errorf("[%d] IsEmpty(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestIsNotEmpty(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"abacaba", true},
		{"", false},
	}
	for i, c := range cs {
		a := IsNotEmpty(c.s)
		if a != c.w {
			t.Errorf("[%d] IsEmpty(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestIsASCII(t *testing.T) {
	t.Parallel()

	cs := []struct {
		w bool
		s string
	}{
		{false, ""},
		{false, "ｆｏｏbar"},
		{false, "ｘｙｚ０９８"},
		{false, "１２３456"},
		{false, "ｶﾀｶﾅ"},
		{true, "foobar"},
		{true, "0987654321"},
		{true, "test@example.com"},
		{true, "1234abcDEF"},
		{false, ""},
	}

	for i, c := range cs {
		a := IsASCII(c.s)
		if a != c.w {
			t.Errorf("[%d] IsASCII(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestIsUTFPrintable(t *testing.T) {
	t.Parallel()

	cs := []struct {
		w bool
		s string
	}{
		{false, ""},
		{true, "ｆｏｏbar"},
		{true, "ｘｙｚ０９８"},
		{true, "１２３456"},
		{true, "ｶﾀｶﾅ"},
		{true, "foobar"},
		{true, "0987654321"},
		{true, "test@example.com"},
		{true, "1234abcDEF"},
		{false, "newline\n"},
		{false, "\x19test\x7F"},
	}

	for i, c := range cs {
		a := IsUTFPrintable(c.s)
		if a != c.w {
			t.Errorf("[%d] IsUTFPrintable(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestIsASCIIPrintable(t *testing.T) {
	t.Parallel()

	cs := []struct {
		w bool
		s string
	}{
		{false, ""},
		{false, "ｆｏｏbar"},
		{false, "ｘｙｚ０９８"},
		{false, "１２３456"},
		{false, "ｶﾀｶﾅ"},
		{true, "foobar"},
		{true, "0987654321"},
		{true, "test@example.com"},
		{true, "1234abcDEF"},
		{false, "newline\n"},
		{false, "\x19test\x7F"},
	}

	for i, c := range cs {
		a := IsASCIIPrintable(c.s)
		if a != c.w {
			t.Errorf("[%d] IsASCIIPrintable(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestIsLetter(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"\n", false},
		{"\r", false},
		{"Ⅸ", false},
		{"", false},
		{"   fooo   ", false},
		{"abc!!!", false},
		{"abc1", false},
		{"abc〩", false},
		{"abc", true},
		{"소주", false},
		{"ABC", true},
		{"FoObAr", true},
		{"소aBC", false},
		{"소", false},
		{"달기&Co.", false},
		{"〩Hours", false},
		{"\ufff0", false},
		{"\u0070", true},  //UTF-8(ASCII): p
		{"\u0026", false}, //UTF-8(ASCII): &
		{"\u0030", false}, //UTF-8(ASCII): 0
		{"123", false},
		{"0123", false},
		{"-00123", false},
		{"0", false},
		{"-0", false},
		{"123.123", false},
		{" ", false},
		{".", false},
		{"-1¾", false},
		{"1¾", false},
		{"〥〩", false},
		{"모자", false},
		{"ix", true},
		{"۳۵۶۰", false},
		{"1--", false},
		{"1-1", false},
		{"-", false},
		{"--", false},
		{"1++", false},
		{"1+1", false},
		{"+", false},
		{"++", false},
		{"+1", false},
	}
	for i, c := range cs {
		a := IsLetter(c.s)
		if a != c.w {
			t.Errorf("[%d] IsLetter(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestIsUTFLetter(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"\n", false},
		{"\r", false},
		{"Ⅸ", false},
		{"", false},
		{"   fooo   ", false},
		{"abc!!!", false},
		{"abc1", false},
		{"abc〩", false},
		{"", false},
		{"abc", true},
		{"소주", true},
		{"ABC", true},
		{"FoObAr", true},
		{"소aBC", true},
		{"소", true},
		{"달기&Co.", false},
		{"〩Hours", false},
		{"\ufff0", false},
		{"\u0070", true},  //UTF-8(ASCII): p
		{"\u0026", false}, //UTF-8(ASCII): &
		{"\u0030", false}, //UTF-8(ASCII): 0
		{"123", false},
		{"0123", false},
		{"-00123", false},
		{"0", false},
		{"-0", false},
		{"123.123", false},
		{" ", false},
		{".", false},
		{"-1¾", false},
		{"1¾", false},
		{"〥〩", false},
		{"모자", true},
		{"ix", true},
		{"۳۵۶۰", false},
		{"1--", false},
		{"1-1", false},
		{"-", false},
		{"--", false},
		{"1++", false},
		{"1+1", false},
		{"+", false},
		{"++", false},
		{"+1", false},
	}
	for i, c := range cs {
		a := IsUTFLetter(c.s)
		if a != c.w {
			t.Errorf("[%d] IsUTFLetter(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestIsLetterNumber(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"\n", false},
		{"\r", false},
		{"Ⅸ", false},
		{"", false},
		{"   fooo   ", false},
		{"abc!!!", false},
		{"abc123", true},
		{"ABC111", true},
		{"abc1", true},
		{"abc〩", false},
		{"abc", true},
		{"소주", false},
		{"ABC", true},
		{"FoObAr", true},
		{"소aBC", false},
		{"소", false},
		{"달기&Co.", false},
		{"〩Hours", false},
		{"\ufff0", false},
		{"\u0070", true},  //UTF-8(ASCII): p
		{"\u0026", false}, //UTF-8(ASCII): &
		{"\u0030", true},  //UTF-8(ASCII): 0
		{"123", true},
		{"0123", true},
		{"-00123", false},
		{"0", true},
		{"-0", false},
		{"123.123", false},
		{" ", false},
		{".", false},
		{"-1¾", false},
		{"1¾", false},
		{"〥〩", false},
		{"모자", false},
		{"ix", true},
		{"۳۵۶۰", false},
		{"1--", false},
		{"1-1", false},
		{"-", false},
		{"--", false},
		{"1++", false},
		{"1+1", false},
		{"+", false},
		{"++", false},
		{"+1", false},
	}
	for i, c := range cs {
		a := IsLetterNumber(c.s)
		if a != c.w {
			t.Errorf("[%d] IsLetterNumber(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestIsUTFLetterNumber(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"\n", false},
		{"\r", false},
		{"Ⅸ", true},
		{"", false},
		{"   fooo   ", false},
		{"abc!!!", false},
		{"abc1", true},
		{"abc〩", true},
		{"abc", true},
		{"소주", true},
		{"ABC", true},
		{"FoObAr", true},
		{"소aBC", true},
		{"소", true},
		{"달기&Co.", false},
		{"〩Hours", true},
		{"\ufff0", false},
		{"\u0070", true},  //UTF-8(ASCII): p
		{"\u0026", false}, //UTF-8(ASCII): &
		{"\u0030", true},  //UTF-8(ASCII): 0
		{"123", true},
		{"0123", true},
		{"-00123", false},
		{"0", true},
		{"-0", false},
		{"123.123", false},
		{" ", false},
		{".", false},
		{"-1¾", false},
		{"1¾", true},
		{"〥〩", true},
		{"모자", true},
		{"ix", true},
		{"۳۵۶۰", true},
		{"1--", false},
		{"1-1", false},
		{"-", false},
		{"--", false},
		{"1++", false},
		{"1+1", false},
		{"+", false},
		{"++", false},
		{"+1", false},
	}
	for i, c := range cs {
		a := IsUTFLetterNumber(c.s)
		if a != c.w {
			t.Errorf("[%d] IsUTFLetterNumber(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestIsNumber(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"\n", false},
		{"\r", false},
		{"Ⅸ", false},
		{"", false},
		{"   fooo   ", false},
		{"abc!!!", false},
		{"abc1", false},
		{"abc〩", false},
		{"abc", false},
		{"소주", false},
		{"ABC", false},
		{"FoObAr", false},
		{"소aBC", false},
		{"소", false},
		{"달기&Co.", false},
		{"〩Hours", false},
		{"\ufff0", false},
		{"\u0070", false}, //UTF-8(ASCII): p
		{"\u0026", false}, //UTF-8(ASCII): &
		{"\u0030", true},  //UTF-8(ASCII): 0
		{"123", true},
		{"0123", true},
		{"-00123", false},
		{"+00123", false},
		{"0", true},
		{"-0", false},
		{"123.123", false},
		{" ", false},
		{".", false},
		{"12𐅪3", false},
		{"-1¾", false},
		{"1¾", false},
		{"〥〩", false},
		{"모자", false},
		{"ix", false},
		{"۳۵۶۰", false},
		{"1--", false},
		{"1-1", false},
		{"-", false},
		{"--", false},
		{"1++", false},
		{"1+1", false},
		{"+", false},
		{"++", false},
		{"+1", false},
	}
	for i, c := range cs {
		a := IsNumber(c.s)
		if a != c.w {
			t.Errorf("[%d] IsNumber(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestIsNumeric(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"\n", false},
		{"\r", false},
		{"Ⅸ", false},
		{"", false},
		{"   fooo   ", false},
		{"abc!!!", false},
		{"abc1", false},
		{"abc〩", false},
		{"abc", false},
		{"소주", false},
		{"ABC", false},
		{"FoObAr", false},
		{"소aBC", false},
		{"소", false},
		{"달기&Co.", false},
		{"〩Hours", false},
		{"\ufff0", false},
		{"\u0070", false}, //UTF-8(ASCII): p
		{"\u0026", false}, //UTF-8(ASCII): &
		{"\u0030", true},  //UTF-8(ASCII): 0
		{"123", true},
		{"0123", true},
		{"-00123", true},
		{"+00123", true},
		{"0", true},
		{"-0", true},
		{"123.123", false},
		{" ", false},
		{".", false},
		{"12𐅪3", false},
		{"-1¾", false},
		{"1¾", false},
		{"〥〩", false},
		{"모자", false},
		{"ix", false},
		{"۳۵۶۰", false},
		{"1--", false},
		{"1-1", false},
		{"-", false},
		{"--", false},
		{"1++", false},
		{"1+1", false},
		{"+", false},
		{"++", false},
		{"+1", true},
	}
	for i, c := range cs {
		a := IsNumeric(c.s)
		if a != c.w {
			t.Errorf("[%d] IsNumeric(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestIsDecimal(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"\n", false},
		{"\r", false},
		{"Ⅸ", false},
		{"", false},
		{"   fooo   ", false},
		{"abc!!!", false},
		{"abc1", false},
		{"abc〩", false},
		{"abc", false},
		{"소주", false},
		{"ABC", false},
		{"FoObAr", false},
		{"소aBC", false},
		{"소", false},
		{"달기&Co.", false},
		{"〩Hours", false},
		{"\ufff0", false},
		{"\u0070", false}, //UTF-8(ASCII): p
		{"\u0026", false}, //UTF-8(ASCII): &
		{"\u0030", true},  //UTF-8(ASCII): 0
		{"123", true},
		{"0123", true},
		{"-00123", true},
		{"+00123", true},
		{"0", true},
		{"-0", true},
		{"123.123", true},
		{" ", false},
		{".", false},
		{"1.", false},
		{"12𐅪3", false},
		{"-1¾", false},
		{"1¾", false},
		{"〥〩", false},
		{"모자", false},
		{"ix", false},
		{"۳۵۶۰", false},
		{"1--", false},
		{"1-1", false},
		{"-", false},
		{"--", false},
		{"1++", false},
		{"1+1", false},
		{"+", false},
		{"++", false},
		{"+1", true},
	}
	for i, c := range cs {
		a := IsDecimal(c.s)
		if a != c.w {
			t.Errorf("[%d] IsDecimal(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestIsUTFNumeric(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"\n", false},
		{"\r", false},
		{"Ⅸ", true},
		{"", false},
		{"   fooo   ", false},
		{"abc!!!", false},
		{"abc1", false},
		{"abc〩", false},
		{"abc", false},
		{"소주", false},
		{"ABC", false},
		{"FoObAr", false},
		{"소aBC", false},
		{"소", false},
		{"달기&Co.", false},
		{"〩Hours", false},
		{"\ufff0", false},
		{"\u0070", false}, //UTF-8(ASCII): p
		{"\u0026", false}, //UTF-8(ASCII): &
		{"\u0030", true},  //UTF-8(ASCII): 0
		{"123", true},
		{"0123", true},
		{"-00123", true},
		{"0", true},
		{"-0", true},
		{"--0", false},
		{"-0-", false},
		{"123.123", false},
		{" ", false},
		{".", false},
		{"12𐅪3", true},
		{"-1¾", true},
		{"1¾", true},
		{"〥〩", true},
		{"모자", false},
		{"ix", false},
		{"۳۵۶۰", true},
		{"1++", false},
		{"1+1", false},
		{"+", false},
		{"++", false},
		{"+1", true},
	}
	for i, c := range cs {
		a := IsUTFNumeric(c.s)
		if a != c.w {
			t.Errorf("[%d] IsUTFNumeric(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestIsUTFDigit(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{

		{"\n", false},
		{"\r", false},
		{"Ⅸ", false},
		{"", false},
		{"   fooo   ", false},
		{"abc!!!", false},
		{"abc1", false},
		{"abc〩", false},
		{"abc", false},
		{"소주", false},
		{"ABC", false},
		{"FoObAr", false},
		{"소aBC", false},
		{"소", false},
		{"달기&Co.", false},
		{"〩Hours", false},
		{"\ufff0", false},
		{"\u0070", false}, //UTF-8(ASCII): p
		{"\u0026", false}, //UTF-8(ASCII): &
		{"\u0030", true},  //UTF-8(ASCII): 0
		{"123", true},
		{"0123", true},
		{"-00123", true},
		{"0", true},
		{"-0", true},
		{"--0", false},
		{"-0-", false},
		{"123.123", false},
		{" ", false},
		{".", false},
		{"12𐅪3", false},
		{"1483920", true},
		{"", false},
		{"۳۵۶۰", true},
		{"-29", true},
		{"-1¾", false},
		{"1¾", false},
		{"〥〩", false},
		{"모자", false},
		{"ix", false},
		{"۳۵۶۰", true},
		{"1++", false},
		{"1+1", false},
		{"+", false},
		{"++", false},
		{"+1", true},
	}
	for i, c := range cs {
		a := IsUTFDigit(c.s)
		if a != c.w {
			t.Errorf("[%d] IsUTFDigit(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestIsLowerCase(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"", false},
		{"abc123", true},
		{"abc", true},
		{"a b c", true},
		{"abcß", true},
		{"abcẞ", false},
		{"ABCẞ", false},
		{"tr竪s 端ber", true},
		{"fooBar", false},
		{"123ABC", false},
		{"ABC123", false},
		{"ABC", false},
		{"S T R", false},
		{"fooBar", false},
		{"abacaba123", true},
	}
	for i, c := range cs {
		a := IsLowerCase(c.s)
		if a != c.w {
			t.Errorf("[%d] IsLowerCase(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestIsUpperCase(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"", false},
		{"abc123", false},
		{"abc", false},
		{"a b c", false},
		{"abcß", false},
		{"abcẞ", false},
		{"ABCẞ", true},
		{"tr竪s 端ber", false},
		{"fooBar", false},
		{"123ABC", true},
		{"ABC123", true},
		{"ABC", true},
		{"S T R", true},
		{"fooBar", false},
		{"abacaba123", false},
	}
	for i, c := range cs {
		a := IsUpperCase(c.s)
		if a != c.w {
			t.Errorf("[%d] IsUpperCase(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestHasLowerCase(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"", false},
		{"abc123", true},
		{"abc", true},
		{"a b c", true},
		{"abcß", true},
		{"abcẞ", true},
		{"ABCẞ", false},
		{"tr竪s 端ber", true},
		{"fooBar", true},
		{"123ABC", false},
		{"ABC123", false},
		{"ABC", false},
		{"S T R", false},
		{"fooBar", true},
		{"abacaba123", true},
		{"FÒÔBÀŘ", false},
		{"fòôbàř", true},
		{"fÒÔBÀŘ", true},
	}
	for i, c := range cs {
		a := HasLowerCase(c.s)
		if a != c.w {
			t.Errorf("[%d] HasLowerCase(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestHasUpperCase(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"", false},
		{"abc123", false},
		{"abc", false},
		{"a b c", false},
		{"abcß", false},
		{"abcẞ", true},
		{"ABCẞ", true},
		{"tr竪s 端ber", false},
		{"fooBar", true},
		{"123ABC", true},
		{"ABC123", true},
		{"ABC", true},
		{"S T R", true},
		{"fooBar", true},
		{"abacaba123", false},
		{"FÒÔBÀŘ", true},
		{"fòôbàř", false},
		{"Fòôbàř", true},
	}
	for i, c := range cs {
		a := HasUpperCase(c.s)
		if a != c.w {
			t.Errorf("[%d] HasUpperCase(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestIsHexadecimal(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"abcdefg", false},
		{"", false},
		{"..", false},
		{"0x", false},
		{"0XdeadBEEF", true},
		{"0xff0044", true},
		{"fe0044", true},
		{"fe0x44", false},
	}
	for i, c := range cs {
		a := IsHexadecimal(c.s)
		if a != c.w {
			t.Errorf("[%d] IsHexadecimal(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}
func TestIsWhitespace(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"abacaba", false},
		{"", false},
		{"    ", true},
		{"  \r\n  ", true},
		{"\014\012\011\013\015", true},
		{"\014\012\011\013 abc  \015", false},
		{"\f\n\t\v\r\f", true},
		{"x\n\t\t\t\t", false},
		{"\f\n\t  \n\n\n   \v\r\f", true},
	}
	for i, c := range cs {
		a := IsWhitespace(c.s)
		if a != c.w {
			t.Errorf("[%d] IsWhitespace(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestHasWhitespace(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"abacaba", false},
		{"", false},
		{"    ", true},
		{"  \r\n  ", true},
		{"\014\012\011\013\015", true},
		{"\014\012\011\013 abc  \015", true},
		{"\f\n\t\v\r\f", true},
		{"x\n\t\t\t\t", true},
		{"\f\n\t  \n\n\n   \v\r\f", true},
	}
	for i, c := range cs {
		a := HasWhitespace(c.s)
		if a != c.w {
			t.Errorf("[%d] HasWhitespace(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestHasMultibyte(t *testing.T) {
	t.Parallel()

	cs := []struct {
		s string
		w bool
	}{
		{"abc", false},
		{"123", false},
		{"<>@;.-=", false},
		{"ひらがな・カタカナ、．漢字", true},
		{"あいうえお foobar", true},
		{"test＠example.com", true},
		{"test＠example.com", true},
		{"1234abcDEｘｙｚ", true},
		{"ｶﾀｶﾅ", true},
		{"", false},
	}
	for i, c := range cs {
		a := HasMultibyte(c.s)
		if a != c.w {
			t.Errorf("[%d] HasMultibyte(%q) = %v, want %v", i, c.s, a, c.w)
		}
	}
}

func TestIsBase64(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		urlsafe bool
		strict  bool
		want    bool
	}{
		// --- 1. 正常系（パディングあり・なし両方OK） ---
		{name: "Std with pad 1", input: "SGVsbG8=", urlsafe: false, strict: false, want: true},
		{name: "Std with pad 2", input: "SG==", urlsafe: false, strict: false, want: true},
		{name: "Std no pad needed", input: "SGVsbG8s", urlsafe: false, strict: false, want: true},
		{name: "Std without pad (Raw)", input: "SGVsbG8", urlsafe: false, strict: false, want: true},
		{name: "Std 2 chars without pad", input: "SG", urlsafe: false, strict: false, want: true},
		{name: "URL with pad", input: "a-b_cQ==", urlsafe: true, strict: false, want: true},
		{name: "URL without pad (Raw)", input: "a-b_cQ", urlsafe: true, strict: false, want: true},

		// --- 2. 不正なパディング ---
		{name: "Wrong pad count (length 5)", input: "SGVs=", urlsafe: false, strict: false, want: false},
		{name: "Missing 1 pad (length 3)", input: "SG=", urlsafe: false, strict: false, want: false},
		{name: "Too many pads (3)", input: "S===", urlsafe: false, strict: false, want: false},
		{name: "Only pads", input: "====", urlsafe: false, strict: false, want: false},
		{name: "Pad in middle", input: "SG=sbG8=", urlsafe: false, strict: false, want: false},

		// --- 3. 空文字・長さ異常・不正文字 ---
		{name: "Empty string", input: "", urlsafe: false, strict: false, want: false},
		{name: "Length mod 4 == 1 (1 char)", input: "A", urlsafe: false, strict: false, want: false},
		{name: "Length mod 4 == 1 (5 chars)", input: "YWJjZ", urlsafe: false, strict: false, want: false},
		{name: "URL chars in Std mode", input: "a-b_cQ", urlsafe: false, strict: false, want: false},
		{name: "Std chars in URL mode", input: "a+b/cQ", urlsafe: true, strict: false, want: false},
		{name: "Mixed Std and URL chars", input: "a+b_cQ==", urlsafe: true, strict: false, want: false},
		{name: "Newline included", input: "SGVs\nbG8=", urlsafe: false, strict: false, want: false},
		{name: "Space included", input: "SGVs bG8=", urlsafe: false, strict: false, want: false},

		// --- 4. Strictモード（パディングあり・なし両方で余剰ビット検証） ---
		{name: "Strict padded 1-byte valid", input: "AQ==", urlsafe: false, strict: true, want: true},
		{name: "Strict raw 1-byte valid", input: "AQ", urlsafe: false, strict: true, want: true},
		{name: "Strict padded 1-byte invalid", input: "AB==", urlsafe: false, strict: true, want: false},
		{name: "Strict raw 1-byte invalid", input: "AB", urlsafe: false, strict: true, want: false},
		{name: "Strict padded 2-byte valid", input: "AAE=", urlsafe: false, strict: true, want: true},
		{name: "Strict raw 2-byte invalid", input: "AAB", urlsafe: false, strict: true, want: false},
		{name: "Non-strict raw allows trailing bit", input: "AB", urlsafe: false, strict: false, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsBase64(tt.input, tt.urlsafe, tt.strict)
			if got != tt.want {
				t.Errorf("IsBase64(%q, urlsafe=%v, strict=%v) = %v; want %v",
					tt.input, tt.urlsafe, tt.strict, got, tt.want)
			}

			// 標準ライブラリとのクロスチェック（末尾の '=' 有無に応じて Std/Raw を自動選択）
			if tt.input != "" && !strings.ContainsAny(tt.input, "\r\n") {
				hasPad := strings.HasSuffix(tt.input, "=")
				stdWant := stdLibIsBase64(tt.input, tt.urlsafe, hasPad, tt.strict)
				if got != stdWant {
					t.Errorf("Mismatch with stdlib for %q: got %v, stdlib %v", tt.input, got, stdWant)
				}
			}
		})
	}
}

func stdLibIsBase64(s string, urlsafe, paddedEnc, strict bool) bool {
	var enc *base64.Encoding
	switch {
	case !urlsafe && paddedEnc:
		enc = base64.StdEncoding
	case !urlsafe && !paddedEnc:
		enc = base64.RawStdEncoding
	case urlsafe && paddedEnc:
		enc = base64.URLEncoding
	case urlsafe && !paddedEnc:
		enc = base64.RawURLEncoding
	}
	if strict {
		enc = enc.Strict()
	}
	_, err := enc.DecodeString(s)
	return err == nil
}

// BenchmarkIsBase64 は標準ライブラリとの速度・メモリ比較用ベンチマークです。
func BenchmarkIsBase64(b *testing.B) {
	sample := strings.Repeat("SGVsbG8=", 128)
	b.Run("IsBase64_ZeroAlloc", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = IsBase64(sample, false, true)
		}
	})
	b.Run("StdLib_DecodeString", func(b *testing.B) {
		b.ReportAllocs()
		enc := base64.StdEncoding.Strict()
		for i := 0; i < b.N; i++ {
			_, _ = enc.DecodeString(sample)
		}
	})
}

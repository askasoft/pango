package str

import (
	"unicode"
)

// IsEmpty checks if the string is null.
func IsEmpty(s string) bool {
	return len(s) == 0
}

// IsNotEmpty checks if the string is not null.
func IsNotEmpty(s string) bool {
	return len(s) > 0
}

// IsASCII checks if the string contains ASCII chars only.
func IsASCII(s string) bool {
	if s == "" {
		return false
	}

	l := len(s)
	for i := 0; i < l; i++ {
		if s[i] > unicode.MaxASCII {
			return false
		}
	}
	return true
}

// IsUTFPrintable checks if the string contains printable chars only.
func IsUTFPrintable(s string) bool {
	if s == "" {
		return false
	}

	for _, r := range s {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

// IsASCIIPrintable checks if the string contains printable ASCII chars only.
func IsASCIIPrintable(s string) bool {
	if s == "" {
		return false
	}

	l := len(s)
	for i := 0; i < l; i++ {
		b := s[i]
		if b < ' ' || b > unicode.MaxASCII {
			return false
		}
	}
	return true
}

// IsLetter checks if the string contains only letters (a-zA-Z).
func IsLetter(s string) bool {
	if s == "" {
		return false
	}

	l := len(s)
	for i := 0; i < l; i++ {
		b := s[i]
		if (b < 'a' || b > 'z') && (b < 'A' || b > 'Z') {
			return false
		}
	}
	return true
}

// IsLetterNumber checks if the string contains only letters and numbers.
func IsLetterNumber(s string) bool {
	if s == "" {
		return false
	}

	l := len(s)
	for i := 0; i < l; i++ {
		b := s[i]
		if (b < 'a' || b > 'z') && (b < 'A' || b > 'Z') && (b < '0' || b > '9') {
			return false
		}
	}
	return true
}

// IsUTFLetter checks if the string contains only unicode letter characters.
// Similar to IsLetter but for all languages.
func IsUTFLetter(s string) bool {
	if s == "" {
		return false
	}

	for _, c := range s {
		if !unicode.IsLetter(c) {
			return false
		}
	}
	return true
}

// IsNumber checks if the string contains only numbers.
func IsNumber(s string) bool {
	if s == "" {
		return false
	}

	l := len(s)
	for i := 0; i < l; i++ {
		b := s[i]
		if b < '0' || b > '9' {
			return false
		}
	}
	return true
}

// IsUTFNumber checks if the string contains only unicode number characters.
// Similar to IsNumber but for all languages.
func IsUTFNumber(s string) bool {
	if s == "" {
		return false
	}

	for _, c := range s {
		if !unicode.IsNumber(c) {
			return false
		}
	}
	return true
}

// IsUTFLetterNumber checks if the string contains only unicode letter or number characters.
// Similar to IsLetterNumber but for all languages.
func IsUTFLetterNumber(s string) bool {
	if s == "" {
		return false
	}

	for _, c := range s {
		if !unicode.IsLetter(c) && !unicode.IsNumber(c) { //letters && numbers are ok
			return false
		}
	}
	return true
}

// IsNumeric checks if the string contains only numbers and prefix [+-].
func IsNumeric(s string) bool {
	if s == "" {
		return false
	}

	if len(s) > 1 && (s[0] == '+' || s[0] == '-') {
		s = s[1:]
	}

	l := len(s)
	for i := 0; i < l; i++ {
		b := s[i]
		if b < '0' || b > '9' {
			return false
		}
	}
	return true
}

// IsDecimal checks if the string is a decimal number "^[-+]?[0-9]+(?:\\.[0-9]+)?$".
func IsDecimal(s string) bool {
	if s == "" {
		return false
	}

	if len(s) > 1 && (s[0] == '+' || s[0] == '-') {
		s = s[1:]
	}

	if s[len(s)-1] == '.' {
		return false
	}

	dot, dec := false, false

	l := len(s)
	for i := 0; i < l; i++ {
		b := s[i]
		if b == '.' {
			if dot {
				return false
			}
			dot = true
			continue
		}

		if b < '0' || b > '9' {
			return false
		}

		dec = true
	}

	return dec
}

// IsUTFNumeric checks if the string contains only unicode numbers of any kind.
// Numbers can be 0-9 but also Fractions ¾,Roman Ⅸ and Hangzhou 〩.
// Prefix +- are allowed.
func IsUTFNumeric(s string) bool {
	if s == "" {
		return false
	}

	if len(s) > 1 && (s[0] == '+' || s[0] == '-') {
		s = s[1:]
	}

	for _, c := range s {
		if !unicode.IsNumber(c) {
			return false
		}
	}
	return true

}

// IsUTFDigit checks if the string contains only unicode radix-10 decimal digits.
func IsUTFDigit(s string) bool {
	if s == "" {
		return false
	}

	if len(s) > 1 && (s[0] == '+' || s[0] == '-') {
		s = s[1:]
	}

	for _, c := range s {
		if !unicode.IsDigit(c) {
			return false
		}
	}
	return true
}

// IsHexadecimal checks if the string is a hexadecimal number `^(0[xX])?[0-9a-fA-F]+$`.
func IsHexadecimal(s string) bool {
	if s == "" {
		return false
	}

	if len(s) > 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		s = s[2:]
	}

	l := len(s)
	for i := 0; i < l; i++ {
		b := s[i]
		if (b < 'a' || b > 'f') && (b < 'A' || b > 'F') && (b < '0' || b > '9') {
			return false
		}
	}
	return true
}

// IsLowerCase checks if the string is lowercase.
func IsLowerCase(s string) bool {
	if s == "" {
		return false
	}

	for _, r := range s {
		if unicode.IsUpper(r) {
			return false
		}
	}
	return true
}

// HasLowerCase checks if the string contains at least 1 lowercase.
func HasLowerCase(s string) bool {
	if s == "" {
		return false
	}

	for _, r := range s {
		if unicode.IsLower(r) {
			return true
		}
	}
	return false
}

// IsUpperCase checks if the string is uppercase.
func IsUpperCase(s string) bool {
	if s == "" {
		return false
	}

	for _, r := range s {
		if unicode.IsLower(r) {
			return false
		}
	}
	return true
}

// HasUpperCase checks if the string contains as least 1 uppercase.
func HasUpperCase(s string) bool {
	if s == "" {
		return false
	}

	for _, r := range s {
		if unicode.IsUpper(r) {
			return true
		}
	}
	return false
}

// IsWhitespace checks the string only contains whitespace
func IsWhitespace(s string) bool {
	if s == "" {
		return false
	}

	for _, r := range s {
		if !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// HasWhitespace checks if the string contains any whitespace
func HasWhitespace(s string) bool {
	if s == "" {
		return false
	}

	for _, r := range s {
		if unicode.IsSpace(r) {
			return true
		}
	}
	return false
}

// HasMultibyte checks if the string contains one or more multibyte chars.
func HasMultibyte(s string) bool {
	if s == "" {
		return false
	}

	l := len(s)
	for i := 0; i < l; i++ {
		if s[i] > unicode.MaxASCII {
			return true
		}
	}
	return false
}

func IsBase64Std(s string) bool {
	return IsBase64(s, false, false)
}

func IsBase64URL(s string) bool {
	return IsBase64(s, true, false)
}

// IsBase64 は文字列 s が妥当な Base64 であるかをメモリ確保なし（ゼロアロケーション）で判定します。
// パディング('=')の有無は問わず許容し、パディングが付与されている場合は4の倍数長と個数の整合性を検証します。
//   - urlsafe: true の場合は URLセーフ文字 ('-', '_')、false の場合は標準文字 ('+', '/') を許容します。
//   - strict:  true の場合は末尾文字の未使用ビット（余剰ビット）が 0 であることも厳密に検証します。
func IsBase64(s string, urlsafe, strict bool) bool {
	n := len(s)
	if n == 0 {
		return false
	}

	limit := n

	if s[n-1] == '=' {
		// 末尾に '=' がある場合は4の倍数長が必須
		if n%4 != 0 {
			return false
		}
		pad := 1
		if s[n-2] == '=' {
			pad = 2
		}
		limit = n - pad
		if limit == 0 {
			return false // "====" のようにパディングのみは不正
		}
	} else {
		// パディングがない場合、長さを4で割った余りが1になることは仕様上あり得ない
		if n%4 == 1 {
			return false
		}
	}

	c62, c63 := byte('+'), byte('/')
	if urlsafe {
		c62, c63 = '-', '_'
	}

	// 1. 全有効文字の妥当性チェック（途中に '=' が紛れていればここで弾かれる）
	for i := 0; i < limit; i++ {
		if base64Index(s[i], c62, c63) == 0xff {
			return false
		}
	}

	// 2. Strictモード: 末尾文字の未使用ビット（余剰ビット）が 0 か検証
	if strict {
		switch limit % 4 {
		case 2:
			// 1バイト(8bit)入力時、2文字目の下位4ビット(0x0f)は0である必要がある
			if (base64Index(s[limit-1], c62, c63) & 0x0f) != 0 {
				return false
			}
		case 3:
			// 2バイト(16bit)入力時、3文字目の下位2ビット(0x03)は0である必要がある
			if (base64Index(s[limit-1], c62, c63) & 0x03) != 0 {
				return false
			}
		}
	}

	return true
}

func base64Index(c, c62, c63 byte) byte {
	switch {
	case c >= 'A' && c <= 'Z':
		return c - 'A'
	case c >= 'a' && c <= 'z':
		return c - 'a' + 26
	case c >= '0' && c <= '9':
		return c - '0' + 52
	case c == c62:
		return 62
	case c == c63:
		return 63
	default:
		return 0xff
	}
}

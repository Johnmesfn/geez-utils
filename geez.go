// Package geezutils provides zero-dependency utilities for normalizing and
// inspecting Ge'ez script (Ethiopic) text.
//
// Note on language scope: Homophone normalization is designed for Amharic,
// where characters such as ሀ/ሐ/ኀ, ሰ/ሠ, አ/ዐ, and ጸ/ፀ share the same sound.
// In classical Ge'ez, these characters remain phonemically distinct and carry
// different meanings (for example, ሰረቀ "he stole" vs ሠረቀ "it dawned").
// Use NormalizeForLanguage with LangGeez when processing classical Ge'ez text.
package geezutils

import "strings"

// Language identifies the target language rules for text normalization.
type Language string

const (
	// LangAmharic applies Amharic homophone normalization across all seven Fidel orders.
	LangAmharic Language = "am"
	// LangGeez preserves distinct classical Ge'ez phonemes without homophone merging.
	LangGeez Language = "gez"
)

// NormalizeRune maps Amharic homophone characters across all seven Fidel orders
// (plus 1st/4th-order vowel homophones for ሀ/ሃ and አ/ኣ) to a single canonical
// character for reliable Amharic full-text and database search.
//
// Canonical mappings:
//   - ሐ..ሖ, ኀ..ኆ -> ሀ..ሆ (and ሗ -> ኋ)
//   - ሃ, ሓ, ኃ     -> ሀ
//   - ሠ..ሧ        -> ሰ..ሷ
//   - ዐ..ዖ        -> አ..ኦ
//   - ኣ, ዓ        -> አ
//   - ፀ..ፆ        -> ጸ..ጾ
func NormalizeRune(r rune) rune {
	switch {
	// ሐ (U+1210..U+1216) -> ሀ (U+1200..U+1206)
	case r >= 'ሐ' && r <= 'ሖ':
		mapped := r - ('ሐ' - 'ሀ')
		if mapped == 'ሃ' {
			return 'ሀ'
		}
		return mapped
	// ሗ -> ኋ
	case r == 'ሗ':
		return 'ኋ'
	// ኀ (U+1280..U+1286) -> ሀ (U+1200..U+1206)
	case r >= 'ኀ' && r <= 'ኆ':
		mapped := r - ('ኀ' - 'ሀ')
		if mapped == 'ሃ' {
			return 'ሀ'
		}
		return mapped
	// ሃ -> ሀ
	case r == 'ሃ':
		return 'ሀ'
	// ሠ (U+1220..U+1227) -> ሰ (U+1230..U+1237)
	case r >= 'ሠ' && r <= 'ሧ':
		return r + ('ሰ' - 'ሠ')
	// ዐ (U+12D0..U+12D6) -> አ (U+12A0..U+12A6)
	case r >= 'ዐ' && r <= 'ዖ':
		mapped := r - ('ዐ' - 'አ')
		if mapped == 'ኣ' {
			return 'አ'
		}
		return mapped
	// ኣ -> አ
	case r == 'ኣ':
		return 'አ'
	// ፀ (U+1340..U+1346) -> ጸ (U+1338..U+133E)
	case r >= 'ፀ' && r <= 'ፆ':
		return r - ('ፀ' - 'ጸ')
	default:
		return r
	}
}

// NormalizeAmharic normalizes Amharic homophones in a string.
// Non-Ge'ez characters, Latin casing, and Ethiopic punctuation (such as ፡)
// are preserved untouched.
func NormalizeAmharic(input string) string {
	return strings.Map(NormalizeRune, input)
}

// NormalizeSearch is an alias for NormalizeAmharic kept for backward compatibility.
// For explicit language handling (such as preserving classical Ge'ez distinctions),
// prefer NormalizeAmharic or NormalizeForLanguage.
func NormalizeSearch(input string) string {
	return NormalizeAmharic(input)
}

// NormalizeForLanguage normalizes input according to the specified language rules.
// LangAmharic merges Amharic homophones; LangGeez returns input unchanged to
// preserve distinct classical Ge'ez meanings.
func NormalizeForLanguage(input string, lang Language) string {
	if lang == LangAmharic {
		return NormalizeAmharic(input)
	}
	return input
}

// IsGeez reports whether r is in the Ethiopic Unicode blocks.
func IsGeez(r rune) bool {
	return (r >= 0x1200 && r <= 0x137F) ||
		(r >= 0x1380 && r <= 0x139F) ||
		(r >= 0x2D80 && r <= 0x2DDF)
}

// HasGeez reports whether s contains at least one Ethiopic character.
func HasGeez(s string) bool {
	return strings.ContainsFunc(s, IsGeez)
}

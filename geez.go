// Package geezutils provides utilities for normalizing and inspecting Ge'ez (Ethiopic / Amharic) text.
package geezutils

import "strings"

// NormalizeRune maps Amharic homophones across all seven Fidel orders to a canonical character.
// Non-Ge'ez characters, Latin casing, and Ethiopic punctuation are left unchanged.
func NormalizeRune(r rune) rune {
	switch {
	case r == 'ሃ' || r == 'ሓ' || r == 'ኃ':
		return 'ሀ'
	case r == 'ኣ' || r == 'ዓ':
		return 'አ'
	case r >= 'ሐ' && r <= 'ሖ':
		return r - ('ሐ' - 'ሀ')
	case r == 'ሗ':
		return 'ኋ'
	case r >= 'ኀ' && r <= 'ኆ':
		return r - ('ኀ' - 'ሀ')
	case r >= 'ሠ' && r <= 'ሧ':
		return r + ('ሰ' - 'ሠ')
	case r >= 'ዐ' && r <= 'ዖ':
		return r - ('ዐ' - 'አ')
	case r >= 'ፀ' && r <= 'ፆ':
		return r - ('ፀ' - 'ጸ')
	default:
		return r
	}
}

// NormalizeSearch normalizes Amharic homophones in s for search and indexing.
func NormalizeSearch(s string) string {
	return strings.Map(NormalizeRune, s)
}

// IsGeez reports whether r is in an Ethiopic Unicode block.
func IsGeez(r rune) bool {
	return (r >= 0x1200 && r <= 0x137F) ||
		(r >= 0x1380 && r <= 0x139F) ||
		(r >= 0x2D80 && r <= 0x2DDF)
}

// HasGeez reports whether s contains at least one Ethiopic character.
func HasGeez(s string) bool {
	return strings.ContainsFunc(s, IsGeez)
}

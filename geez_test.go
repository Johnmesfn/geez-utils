package geezutils

import (
	"testing"
	"unicode/utf8"
)

func TestNormalizeSearch(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Ha family (1st order)", "ሐብት ኀይል", "ሀብት ሀይል"},
		{"Ha family (all 7 orders)", "ሐሑሒሓሔሕሖ ኀኁኂኃኄኅኆ", "ሀሁሂሀሄህሆ ሀሁሂሀሄህሆ"},
		{"Ha 4th-order collapse", "ሃገር ሀገር ሓገር ኃገር", "ሀገር ሀገር ሀገር ሀገር"},
		{"Hwa labialized", "ሗላ", "ኋላ"},
		{"Se family (all orders)", "ሠሡሢሣሤሥሦሧ", "ሰሱሲሳሴስሶሷ"},
		{"Se word", "ሠላም", "ሰላም"},
		{"A family (all 7 orders)", "ዐዑዒዓዔዕዖ", "አኡኢአኤእኦ"},
		{"A 4th-order collapse", "ዓለም ኣለም አለም", "አለም አለም አለም"},
		{"A word", "ዐፄ ቴዎድሮስ", "አጼ ቴዎድሮስ"},
		{"Tse family (all 7 orders)", "ፀፁፂፃፄፅፆ", "ጸጹጺጻጼጽጾ"},
		{"Mixed homophones", "ፀሐይ ዓለም ሠራ", "ጸሀይ አለም ሰራ"},
		{"Mixed-case Latin and Ethiopic punctuation", "Addis አበባ፡ዓለም", "Addis አበባ፡አለም"},
		{"Unicode range boundaries", "ሇኇኧ\u12D7ፇ", "ሇኇኧ\u12D7ፇ"},
		{"Already canonical", "ቤት ሰላም", "ቤት ሰላም"},
		{"Empty string", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NormalizeSearch(tt.input)
			if got != tt.expected {
				t.Errorf("NormalizeSearch(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestIsGeezAndHasGeez(t *testing.T) {
	if !IsGeez('ሀ') {
		t.Error("expected IsGeez('ሀ') to be true")
	}
	if IsGeez('A') {
		t.Error("expected IsGeez('A') to be false")
	}
	if !HasGeez("User: ሰላም") {
		t.Error("expected HasGeez(\"User: ሰላም\") to be true")
	}
	if HasGeez("Hello 123") {
		t.Error("expected HasGeez(\"Hello 123\") to be false")
	}
}

func BenchmarkNormalizeSearch_NoChange(b *testing.B) {
	sample := "Hello world ሰላም ቤት"
	b.ReportAllocs()
	for b.Loop() {
		NormalizeSearch(sample)
	}
}

func BenchmarkNormalizeSearch_Replaced(b *testing.B) {
	sample := "ፀሐይ ዓለም ሠላም ሐብት ኀይል"
	b.ReportAllocs()
	for b.Loop() {
		NormalizeSearch(sample)
	}
}

func FuzzNormalizeSearch(f *testing.F) {
	seeds := []string{
		"",
		"Hello 123!",
		"ፀሐይ ዓለም ሠላም ሐብት ኀይል",
		"ሃገር ዓለም ሗላ ዐፄ ቴዎድሮስ",
		"ሰላም፡ዓለም",
		"ሇኇኧ\u12D7ፇ",
		"\xff\xfe\xfd",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := NormalizeSearch(s)
		if NormalizeSearch(out) != out {
			t.Fatalf("NormalizeSearch is not idempotent for %q: %q -> %q", s, out, NormalizeSearch(out))
		}
		if utf8.ValidString(s) && !utf8.ValidString(out) {
			t.Fatalf("NormalizeSearch produced invalid UTF-8 from valid input %q: %q", s, out)
		}
	})
}

func TestNormalizeForLanguage(t *testing.T) {
	if got := NormalizeAmharic("ፀሐይ ዓለም"); got != "ጸሀይ አለም" {
		t.Errorf("NormalizeAmharic = %q, want %q", got, "ጸሀይ አለም")
	}

	if got := NormalizeForLanguage("ፀሐይ ዓለም", LangAmharic); got != "ጸሀይ አለም" {
		t.Errorf("LangAmharic = %q, want %q", got, "ጸሀይ አለም")
	}

	// Classical Ge'ez must preserve phonemic distinctions
	geezPairs := []string{"ሰረቀ", "ሠረቀ", "ሐለየ", "ኀለየ", "ሰነየ", "ሠነየ"}
	for _, word := range geezPairs {
		if got := NormalizeForLanguage(word, LangGeez); got != word {
			t.Errorf("LangGeez(%q) = %q, want unchanged %q", word, got, word)
		}
	}
}

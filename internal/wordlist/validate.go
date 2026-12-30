package wordlist

import (
	"fmt"
	"unicode"
	"unicode/utf8"
)

func asciiLower(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < 'a' || s[i] > 'z' {
			return false
		}
	}
	return true
}

const (
	codeLength       = 4
	chineseRuneCount = 2
)

// validate checks the invariants the generator relies on: enough entries,
// fixed 4-letter lowercase ASCII encodings (two Han characters or a 4-letter
// English word), and unambiguous unique entries.
func validate(words []Word) error {
	if len(words) < MinWords {
		return fmt.Errorf("expected at least %d words, got %d", MinWords, len(words))
	}
	seenWords := make(map[string]struct{}, len(words))
	seenPinyin := make(map[string]struct{}, len(words))
	seenCodes := make(map[string]struct{}, len(words))
	for _, w := range words {
		if !asciiLower(w.Pinyin) || !asciiLower(w.Code) {
			return fmt.Errorf("invalid wordlist entry %q", w.Chinese)
		}
		if asciiLower(w.Chinese) {
			// English words appear verbatim in both the mnemonic and password.
			if len(w.Chinese) != codeLength || w.Pinyin != w.Chinese || w.Code != w.Chinese {
				return fmt.Errorf("invalid English wordlist entry %q", w.Chinese)
			}
		} else {
			if !utf8.ValidString(w.Chinese) || utf8.RuneCountInString(w.Chinese) != chineseRuneCount || len(w.Code) != codeLength {
				return fmt.Errorf("invalid Chinese wordlist entry %q", w.Chinese)
			}
			for _, r := range w.Chinese {
				if !unicode.Is(unicode.Han, r) {
					return fmt.Errorf("invalid Chinese wordlist entry %q", w.Chinese)
				}
			}
		}
		if _, dup := seenWords[w.Chinese]; dup {
			return fmt.Errorf("duplicate word %q in wordlist", w.Chinese)
		}
		if _, dup := seenPinyin[w.Pinyin]; dup {
			return fmt.Errorf("duplicate pinyin %q for wordlist entry %q", w.Pinyin, w.Chinese)
		}
		if _, dup := seenCodes[w.Code]; dup {
			return fmt.Errorf("duplicate code %q for wordlist entry %q", w.Code, w.Chinese)
		}
		seenWords[w.Chinese] = struct{}{}
		seenPinyin[w.Pinyin] = struct{}{}
		seenCodes[w.Code] = struct{}{}
	}
	// All codes are fixed at 4 ASCII letters and distinct, so they are
	// inherently prefix-free (unique decoding in formats 3 and 4) and leak no
	// length information.
	return nil
}

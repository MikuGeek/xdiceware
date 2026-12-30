package wordlist

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fixture = `# example wordlist

阿爸	aba	aaba
arch	arch	arch
哀愁	aichou	aiiz
爱戴	aidai	aidd
`

func TestLoad(t *testing.T) {
	words, err := Load(strings.NewReader(fixture))
	if err != nil {
		t.Fatal(err)
	}
	if len(words) != 4 {
		t.Fatalf("want 4 entries, got %d", len(words))
	}
	if want := (Word{Chinese: "arch", Pinyin: "arch", Code: "arch"}); words[1] != want {
		t.Fatalf("entry 1: got %+v, want %+v", words[1], want)
	}
}

func TestLoadAcceptsMinimumSize(t *testing.T) {
	all, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	if err := validate(all[:MinWords]); err != nil {
		t.Fatalf("minimum-size wordlist rejected: %v", err)
	}
	if err := validate(all[:MinWords-1]); err == nil {
		t.Fatal("wordlist shorter than the minimum accepted")
	}
}

func TestLoadRejectsBadFields(t *testing.T) {
	for _, tc := range []struct{ name, data string }{
		{"two fields", "阿爸\taba\n"},
		{"four fields", "阿爸\taba\taaba\textra\n"},
		{"empty input", ""},
		{"only comments", "# nothing here\n\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Load(strings.NewReader(tc.data)); err == nil {
				t.Fatal("accepted invalid wordlist")
			}
		})
	}
}

func TestLoadErrorReportsLine(t *testing.T) {
	_, err := Load(strings.NewReader("# header\n\n阿爸\taba\n"))
	if err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Fatalf("error must identify the bad line: %v", err)
	}
}

func TestLoadFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "words.txt")
	if err := os.WriteFile(path, []byte(fixture), 0o600); err != nil {
		t.Fatal(err)
	}
	words, err := LoadFile(path)
	if err != nil || len(words) != 4 {
		t.Fatalf("got %d entries, %v", len(words), err)
	}
	if _, err := LoadFile(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Fatal("missing wordlist accepted")
	}
	bad := filepath.Join(t.TempDir(), "bad.txt")
	if err := os.WriteFile(bad, []byte("阿爸\taba\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(bad); err == nil || !strings.Contains(err.Error(), bad) {
		t.Fatalf("error must name the file: %v", err)
	}
}

func TestWordlistValidation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func([]Word) []Word
	}{
		{"too few words", func(words []Word) []Word { return words[:MinWords-1] }},
		{"single character", func(words []Word) []Word {
			words[0] = Word{Chinese: "成", Pinyin: "cheng", Code: "ig"}
			return words
		}},
		{"three character Chinese word", func(words []Word) []Word {
			words[0] = Word{Chinese: "阿富汗", Pinyin: "afuhan", Code: "aafuhj"}
			return words
		}},
		{"fullwidth Q entry", func(words []Word) []Word {
			words[0] = Word{Chinese: "阿Ｑ", Pinyin: "aqiu", Code: "aaqq"}
			return words
		}},
		{"single English letter", func(words []Word) []Word {
			words[0] = Word{Chinese: "a", Pinyin: "a", Code: "a"}
			return words
		}},
		{"three letter English word", func(words []Word) []Word {
			words[0] = Word{Chinese: "cat", Pinyin: "cat", Code: "cat"}
			return words
		}},
		{"five letter English word", func(words []Word) []Word {
			words[0] = Word{Chinese: "apple", Pinyin: "apple", Code: "apple"}
			return words
		}},
		{"invalid characters", func(words []Word) []Word { words[0].Chinese = "阿!"; return words }},
		{"invalid UTF-8", func(words []Word) []Word { words[0].Chinese = "\xff\xff"; return words }},
		{"invalid pinyin", func(words []Word) []Word { words[0].Pinyin = "ABA"; return words }},
		{"invalid code", func(words []Word) []Word { words[0].Code = "aa-ba"; return words }},
		{"wrong code length", func(words []Word) []Word { words[0].Code = "aa"; return words }},
		{"English encoded as Chinese", func(words []Word) []Word {
			words[0] = Word{Chinese: "bird", Pinyin: "bird", Code: "aapp"}
			return words
		}},
		{"English pinyin mismatch", func(words []Word) []Word {
			words[0] = Word{Chinese: "bird", Pinyin: "hawk", Code: "bird"}
			return words
		}},
		{"duplicate word", func(words []Word) []Word {
			words[2].Chinese = words[0].Chinese
			return words
		}},
		{"duplicate pinyin", func(words []Word) []Word {
			words[2].Pinyin = words[0].Pinyin
			return words
		}},
		{"duplicate code", func(words []Word) []Word {
			words[0] = Word{Chinese: "略为", Pinyin: "luewei", Code: "ltww"}
			words[2] = Word{Chinese: "略微", Pinyin: "lvewei", Code: "ltww"}
			return words
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			words, err := Default()
			if err != nil {
				t.Fatal(err)
			}
			if err := validate(tc.mutate(words)); err == nil {
				t.Fatal("accepted invalid wordlist")
			}
		})
	}
}

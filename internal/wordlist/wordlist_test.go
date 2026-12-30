package wordlist

import (
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestDefaultWordlist(t *testing.T) {
	words, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	if len(words) != 7776 {
		t.Fatalf("want 7776 entries, got %d", len(words))
	}
	for index, want := range map[int]Word{
		0:    {Chinese: "阿爸", Pinyin: "aba", Code: "aaba"},
		1:    {Chinese: "arch", Pinyin: "arch", Code: "arch"},
		83:   {Chinese: "atom", Pinyin: "atom", Code: "atom"},
		1545: {Chinese: "方案", Pinyin: "fangan", Code: "fhan"},
		7775: {Chinese: "足足", Pinyin: "zuzu", Code: "zuzu"},
	} {
		if words[index] != want {
			t.Errorf("entry %d: got %+v, want %+v", index, words[index], want)
		}
	}
}

func TestUniformFourLetterWordlist(t *testing.T) {
	words, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	chineseCount := 0
	englishCount := 0
	removed := map[string]bool{
		"阿Ｑ": true, "阿富汗": true, "略为": true, "略微": true,
		"apple": true, "dream": true, "ocean": true, "water": true,
	}
	for _, w := range words {
		if len(w.Code) != 4 {
			t.Errorf("entry %+v does not have a 4-letter code", w)
		}
		if removed[w.Chinese] || w.Code == "ltww" {
			t.Errorf("entry should have been replaced: %+v", w)
		}
		if asciiLower(w.Chinese) {
			englishCount++
			if len(w.Chinese) != 4 || w.Pinyin != w.Chinese || w.Code != w.Chinese {
				t.Errorf("invalid English entry: %+v", w)
			}
			continue
		}
		chineseCount++
		if utf8.RuneCountInString(w.Chinese) != 2 {
			t.Errorf("Chinese entry must have exactly 2 runes: %+v", w)
		}
		for _, r := range w.Chinese {
			if !unicode.Is(unicode.Han, r) {
				t.Errorf("non-Han rune %q in entry %+v", r, w)
			}
		}
	}
	if chineseCount != 7705 || englishCount != 71 {
		t.Fatalf("got %d Chinese and %d English entries; want 7705 and 71", chineseCount, englishCount)
	}
}

func TestDefaultCodesPrefixFree(t *testing.T) {
	words, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	codes := make([]string, len(words))
	for i, w := range words {
		codes[i] = w.Code
	}
	// A prefix sorts immediately before at least one of its extensions.
	slices.Sort(codes)
	for i := 1; i < len(codes); i++ {
		if strings.HasPrefix(codes[i], codes[i-1]) {
			t.Fatalf("code %q starts with code %q", codes[i], codes[i-1])
		}
	}
}

func TestDefaultReturnsIndependentLists(t *testing.T) {
	first, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	original := first[0]
	first[0] = Word{}

	second, err := Default()
	if err != nil || second[0] != original {
		t.Fatalf("each load must return its own list: got %+v, %v", second[0], err)
	}
}

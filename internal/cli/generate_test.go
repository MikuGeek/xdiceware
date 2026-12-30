package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/MikuGeek/xdiceware/internal/wordlist"
)

func TestGenerateFormats(t *testing.T) {
	words := []wordlist.Word{
		{Chinese: "中文", Code: "vswf"},
		{Chinese: "词汇", Code: "cihv"},
		{Chinese: "密码", Code: "mima"},
	}
	for format, want := range map[int]string{
		1: "sk-vswf-cihv-mima",
		2: "sk-vswf-cihv-mima-3X",
		3: "vswfcihvmima",
		4: "vswfcihvmima3X",
	} {
		mnemonic, password, err := generate(bytes.NewReader([]byte{0, 1, 2, 3, 23}), words, options{words: 3, count: 1, format: format})
		if err != nil || mnemonic != "中文 词汇 密码" || password != want {
			t.Errorf("format %d: got %q, %q, %v; want %q", format, mnemonic, password, err, want)
		}
	}
}

func TestGenerateMixedWords(t *testing.T) {
	words := []wordlist.Word{
		{Chinese: "中文", Code: "vswf"},
		{Chinese: "arch", Code: "arch"},
		{Chinese: "dawn", Code: "dawn"},
	}
	for format, want := range map[int]string{
		1: "sk-vswf-arch-dawn",
		2: "sk-vswf-arch-dawn-3X",
		3: "vswfarchdawn",
		4: "vswfarchdawn3X",
	} {
		mnemonic, password, err := generate(bytes.NewReader([]byte{0, 1, 2, 3, 23}), words, options{words: 3, count: 1, format: format})
		if err != nil || mnemonic != "中文 arch dawn" || password != want {
			t.Errorf("format %d: got %q, %q, %v; want %q", format, mnemonic, password, err, want)
		}
	}
}

func TestSecureSelectionRejectsOutOfRange(t *testing.T) {
	// Four bits are needed for 10 outcomes. 15 must be rejected, not reduced
	// modulo 10; the next sample 9 is accepted.
	n, err := randomIndex(bytes.NewReader([]byte{15, 9}), 10)
	if err != nil || n != 9 {
		t.Fatalf("got %d, %v", n, err)
	}
	if _, err := randomIndex(strings.NewReader(""), 10); err == nil {
		t.Fatal("random-source failure was ignored")
	}
	if _, err := randomIndex(strings.NewReader(""), 0); err == nil {
		t.Fatal("empty alphabet accepted")
	}
}

func TestRandomFailurePropagation(t *testing.T) {
	words := []wordlist.Word{{Chinese: "中文", Code: "vswf"}, {Chinese: "密码", Code: "mima"}}
	if _, _, err := generate(strings.NewReader(""), words, options{words: 3, count: 1, format: 1}); err == nil {
		t.Fatal("word selection failure ignored")
	}
	for _, input := range [][]byte{nil, {3}} {
		if _, _, err := generate(bytes.NewReader(input), words[:1], options{words: 3, count: 1, format: 2}); err == nil {
			t.Fatal("suffix selection failure ignored")
		}
	}
}

func TestUniformPasswordLength(t *testing.T) {
	words, err := wordlist.Default()
	if err != nil {
		t.Fatal(err)
	}
	indexByWord := make(map[string]int, len(words))
	for i, w := range words {
		indexByWord[w.Chinese] = i
	}
	selections := [][]string{
		{"离岗", "台词", "手大", "浓密", "方案"},
		{"arch", "atom", "beam", "deck", "dust"},
		{"阿爸", "arch", "方案", "deck", "足足"},
	}
	wantLen := map[int]int{
		formatSK:             5*5 + 2, // sk-xxxx-xxxx-xxxx-xxxx-xxxx
		formatSKComplex:      5*5 + 5, // sk-xxxx-xxxx-xxxx-xxxx-xxxx-9Z
		formatLetters:        5 * 4,   // xxxxxxxxxxxxxxxxxxxx
		formatLettersComplex: 5*4 + 2, // xxxxxxxxxxxxxxxxxxxx9Z
	}
	for format := formatSK; format <= formatLettersComplex; format++ {
		for _, phrase := range selections {
			var input []byte
			for _, text := range phrase {
				index, ok := indexByWord[text]
				if !ok {
					t.Fatalf("word %q missing from default wordlist", text)
				}
				input = append(input, byte(index>>8), byte(index))
			}
			input = append(input, 3, 23)
			_, password, err := generate(bytes.NewReader(input), words, options{words: 5, count: 1, format: format})
			if err != nil {
				t.Fatal(err)
			}
			if len(password) != wantLen[format] {
				t.Errorf("format %d (%v): got len %d (%q), want %d", format, phrase, len(password), password, wantLen[format])
			}
			if format == formatSK || format == formatSKComplex {
				parts := strings.Split(password, "-")
				for _, seg := range parts[1:6] {
					if len(seg) != 4 {
						t.Errorf("format %d (%v): segment %q is not 4 letters", format, phrase, seg)
					}
				}
			}
		}
	}
}

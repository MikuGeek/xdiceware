package wordlist

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	initialLineBuffer = 64 * 1024
	maxLineBytes      = 1024 * 1024
)

// Load reads and validates a wordlist. Each non-empty, non-comment line must
// contain three whitespace-separated fields: word, pinyin, and Xiaohe code.
// Lines are one-based in errors.
func Load(r io.Reader) ([]Word, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, initialLineBuffer), maxLineBytes)
	var words []Word
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		fields := strings.Fields(text)
		if len(fields) != 3 {
			return nil, fmt.Errorf("line %d: expected word, pinyin, and code; got %d fields", line, len(fields))
		}
		words = append(words, Word{Chinese: fields[0], Pinyin: fields[1], Code: fields[2]})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if err := validate(words); err != nil {
		return nil, err
	}
	return words, nil
}

// LoadFile reads and validates a wordlist from path.
func LoadFile(path string) ([]Word, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read wordlist: %w", err)
	}
	defer f.Close()
	words, err := Load(f)
	if err != nil {
		return nil, fmt.Errorf("wordlist %s: %w", path, err)
	}
	return words, nil
}

// Package wordlist loads and validates Chinese Diceware wordlists.
package wordlist

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
	"sync"
)

// MinWords is the smallest wordlist that can be used for generation.
const MinWords = 4

// Word is one mnemonic and its password encoding.
type Word struct {
	// Chinese is the displayed mnemonic, including any English replacements.
	Chinese string
	Pinyin  string
	Code    string
}

//go:embed default.txt
var defaultData string

var (
	defaultOnce  sync.Once
	defaultWords []Word
	defaultErr   error
)

// Default returns a copy of the built-in wordlist. The embedded data is parsed
// and validated once at run time, and each call returns an independent slice.
func Default() ([]Word, error) {
	defaultOnce.Do(func() {
		words, err := Load(strings.NewReader(defaultData))
		if err != nil {
			defaultErr = fmt.Errorf("built-in wordlist: %w", err)
			return
		}
		defaultWords = words
	})
	if defaultErr != nil {
		return nil, defaultErr
	}
	return slices.Clone(defaultWords), nil
}

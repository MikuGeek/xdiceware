package cli

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"math/big"
	"strings"

	"github.com/MikuGeek/xdiceware/internal/wordlist"
)

var (
	digitLimit       = big.NewInt(10)
	upperLetterLimit = big.NewInt(26)
)

// crypto/rand.Int uses rejection sampling, avoiding modulo bias for a list of
// 7776 words, or for the 10 digits and 26 uppercase letters.
func randomIndex(random io.Reader, n int) (int, error) {
	if n <= 0 {
		return 0, errors.New("cannot select from an empty alphabet")
	}
	return randomBelow(random, big.NewInt(int64(n)))
}

func randomBelow(random io.Reader, limit *big.Int) (int, error) {
	x, err := rand.Int(random, limit)
	if err != nil {
		return 0, fmt.Errorf("secure random selection: %w", err)
	}
	return int(x.Int64()), nil
}

func generate(random io.Reader, words []wordlist.Word, o options) (string, string, error) {
	if len(words) == 0 {
		return "", "", errors.New("cannot select from an empty alphabet")
	}
	var prefix, sep string
	if o.format == formatSK || o.format == formatSKComplex {
		prefix = "sk"
		sep = "-"
	}
	withSuffix := o.format == formatSKComplex || o.format == formatLettersComplex
	wordLimit := big.NewInt(int64(len(words)))

	var chinese, codes strings.Builder
	codes.Grow(len(prefix) + o.words*5 + 4)
	if prefix != "" {
		codes.WriteString(prefix)
	}
	for i := range o.words {
		index, err := randomBelow(random, wordLimit)
		if err != nil {
			return "", "", err
		}
		if i > 0 {
			chinese.WriteByte(' ')
		}
		chinese.WriteString(words[index].Chinese)
		codes.WriteString(sep)
		codes.WriteString(words[index].Code)
	}
	if withSuffix {
		digit, err := randomBelow(random, digitLimit)
		if err != nil {
			return "", "", err
		}
		letter, err := randomBelow(random, upperLetterLimit)
		if err != nil {
			return "", "", err
		}
		codes.WriteString(sep)
		codes.WriteByte('0' + byte(digit))
		codes.WriteByte('A' + byte(letter))
	}
	return chinese.String(), codes.String(), nil
}

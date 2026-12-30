package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
)

// WordlistEnv names the environment variable used when --wordlist is omitted.
const WordlistEnv = "XDICEWARE_WORDLIST"

const (
	defaultWords      = 5
	defaultCount      = 1
	defaultFormat     = formatSK
	minWords          = 4
	maxWords          = 100
	minCount          = 1
	maxCount          = 1000
	maxPositionalArgs = 3

	formatSK             = 1
	formatSKComplex      = 2
	formatLetters        = 3
	formatLettersComplex = 4
)

type options struct {
	words, count, format int
	wordlist             string
}

func parseOptions(args []string, defaultWordlist string, stderr io.Writer) (options, error) {
	o := options{
		words:    defaultWords,
		count:    defaultCount,
		format:   defaultFormat,
		wordlist: defaultWordlist,
	}
	fs := flag.NewFlagSet("xdiceware", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.IntVar(&o.words, "word", o.words, fmt.Sprintf("words per passphrase (%d-%d)", minWords, maxWords))
	fs.IntVar(&o.count, "count", o.count, fmt.Sprintf("passphrases to generate (%d-%d)", minCount, maxCount))
	fs.IntVar(&o.format, "format", o.format, "1: sk, 2: sk with digit/uppercase suffix, 3: letters, 4: letters with suffix")
	fs.StringVar(&o.wordlist, "wordlist", o.wordlist, fmt.Sprintf("wordlist file (default: built-in list; env %s)", WordlistEnv))
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: xdiceware [--word=5] [--count=1] [--format=1] [--wordlist=FILE]")
		fmt.Fprintln(stderr, "   or: xdiceware [words [count [format]]]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if fs.NArg() > 0 {
		usedFlags := false
		fs.Visit(func(*flag.Flag) { usedFlags = true })
		if usedFlags || fs.NArg() > maxPositionalArgs {
			return o, errors.New("use up to three positional parameters, or named flags; do not mix them")
		}
		targets := []*int{&o.words, &o.count, &o.format}
		for i, arg := range fs.Args() {
			n, err := strconv.Atoi(arg)
			if err != nil {
				return o, fmt.Errorf("parameter %d must be an integer: %q", i+1, arg)
			}
			*targets[i] = n
		}
	}
	if o.words < minWords || o.words > maxWords {
		return o, fmt.Errorf("words must be between %d and %d", minWords, maxWords)
	}
	if o.count < minCount || o.count > maxCount {
		return o, fmt.Errorf("count must be between %d and %d", minCount, maxCount)
	}
	if o.format < formatSK || o.format > formatLettersComplex {
		return o, errors.New("format must be 1, 2, 3, or 4")
	}
	return o, nil
}

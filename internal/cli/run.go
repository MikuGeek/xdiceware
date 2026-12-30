// Package cli implements the xdiceware command line interface.
package cli

import (
	"crypto/rand"
	"fmt"
	"io"
	"os"

	"github.com/MikuGeek/xdiceware/internal/wordlist"
)

// Run parses args, loads the selected wordlist into memory, and writes the
// requested passphrases. Invalid options fail before the wordlist is read.
func Run(args []string, stdout, stderr io.Writer) error {
	o, err := parseOptions(args, os.Getenv(WordlistEnv), stderr)
	if err != nil {
		return err
	}
	words, err := loadWords(o.wordlist)
	if err != nil {
		return err
	}
	for i := range o.count {
		chinese, password, err := generate(rand.Reader, words, o)
		if err != nil {
			return err
		}
		separator := ""
		if i > 0 {
			separator = "\n"
		}
		if _, err := fmt.Fprintf(stdout, "%s%s\n%s\n", separator, chinese, password); err != nil {
			return fmt.Errorf("write output: %w", err)
		}
	}
	return nil
}

// loadWords loads the chosen wordlist into a slice at run time. An empty path
// selects the embedded default.
func loadWords(path string) ([]wordlist.Word, error) {
	if path == "" {
		return wordlist.Default()
	}
	return wordlist.LoadFile(path)
}

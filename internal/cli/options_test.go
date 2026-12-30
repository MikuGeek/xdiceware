package cli

import (
	"errors"
	"flag"
	"io"
	"testing"
)

func TestOptions(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want options
	}{
		{"defaults", nil, options{words: 5, count: 1, format: 1}},
		{"positional", []string{"4", "2", "4"}, options{words: 4, count: 2, format: 4}},
		{"partial positional", []string{"6"}, options{words: 6, count: 1, format: 1}},
		{"all flags", []string{"--word=6", "--count=1", "--format=2"}, options{words: 6, count: 1, format: 2}},
		{"word only", []string{"--word=4"}, options{words: 4, count: 1, format: 1}},
		{"count only", []string{"--count=2"}, options{words: 5, count: 2, format: 1}},
		{"format only", []string{"--format=4"}, options{words: 5, count: 1, format: 4}},
		{"word and count", []string{"--word=4", "--count=2"}, options{words: 4, count: 2, format: 1}},
		{"word and format", []string{"--format=3", "--word=5"}, options{words: 5, count: 1, format: 3}},
		{"count and format", []string{"--count=1", "--format=2"}, options{words: 5, count: 1, format: 2}},
		{"space separated flags", []string{"--word", "6", "--count", "1", "--format", "2"}, options{words: 6, count: 1, format: 2}},
		{"maximum flags", []string{"--word=100", "--count=1000"}, options{words: 100, count: 1000, format: 1}},
		{"maximum positional", []string{"100", "1000", "4"}, options{words: 100, count: 1000, format: 4}},
		{"wordlist flag", []string{"--wordlist=/tmp/words.txt"}, options{words: 5, count: 1, format: 1, wordlist: "/tmp/words.txt"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseOptions(tc.args, "", io.Discard)
			if err != nil || got != tc.want {
				t.Fatalf("got %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
	for _, args := range [][]string{
		{"3"}, {"2"}, {"0"}, {"4", "0"}, {"4", "-1"},
		{"4", "1", "0"}, {"4", "1", "5"}, {"three"},
		{"4", "1", "1", "extra"}, {"--word=4", "4"},
		{"--wordlist=/tmp/words.txt", "4"},
		{"4", "-count", "1"}, {"-unknown"}, {"-format", "x"},
		{"--word=3"}, {"--word=2"}, {"--word=0"}, {"--word=-1"}, {"--word=three"},
		{"--count=0"}, {"--count=-1"}, {"--count=three"},
		{"--format=0"}, {"--format=5"}, {"--format=x"},
		{"--word=101"}, {"--count=1001"}, {"101"}, {"5", "1001"},
		{"--word=9223372036854775807"}, {"--count=9223372036854775807"},
	} {
		if _, err := parseOptions(args, "", io.Discard); err == nil {
			t.Errorf("accepted invalid arguments %q", args)
		}
	}
	if _, err := parseOptions([]string{"-h"}, "", io.Discard); !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("help: %v", err)
	}
}

func TestWordlistDefaultAndFlag(t *testing.T) {
	got, err := parseOptions(nil, "/from/env.txt", io.Discard)
	if err != nil || got.wordlist != "/from/env.txt" {
		t.Fatalf("default wordlist: got %+v, %v", got, err)
	}
	got, err = parseOptions([]string{"--wordlist=/from/flag.txt"}, "/from/env.txt", io.Discard)
	if err != nil || got.wordlist != "/from/flag.txt" {
		t.Fatalf("flag wordlist: got %+v, %v", got, err)
	}
}

# xdiceware

Generate Chinese Diceware passphrases with fixed 4-letter lowercase Xiaohe
shuangpin (小鹤双拼) encodings. Zero runtime dependencies (Go 1.22+ stdlib,
`crypto/rand`).

## Install

```sh
# Go
go install github.com/MikuGeek/xdiceware/cmd/xdiceware@latest

# Build from source
go build -trimpath -o xdiceware ./cmd/xdiceware
```

Prebuilt binaries and `SHA256SUMS` are published on GitHub Releases.

### Nix / Home Manager

```nix
# flake.nix
inputs.xdiceware.url = "github:MikuGeek/xdiceware";
```

```nix
# Home Manager module (installs binary + fish completion)
imports = [ inputs.xdiceware.homeManagerModules.default ];

programs.xdiceware = {
  enable = true;
  # wordlist = ./words.txt; # optional; sets XDICEWARE_WORDLIST
};
```

Also provides `packages.<system>.default`, `apps.<system>.default`,
`overlays.default`, and `devShells.<system>.default`.

## Usage

```sh
xdiceware                                  # default: --word=5 --count=1 --format=1
xdiceware --word=5 --count=10 --format=4
xdiceware 5 1 1                            # positional: words count format
xdiceware --wordlist=./my-words.txt        # overrides XDICEWARE_WORDLIST; "" uses built-in
```

| Flag | Default | Range |
| --- | --- | --- |
| `--word` | 5 | 4–100 |
| `--count` | 1 | 1–1000 |
| `--format` | 1 | 1–4 |
| `--wordlist` | built-in | any valid file (`XDICEWARE_WORDLIST`) |

Formats (example for `中文 词汇 密码`):

1. `sk-vswf-cihv-mima`
2. `sk-vswf-cihv-mima-3X` (random `0-9` + `A-Z`)
3. `vswfcihvmima`
4. `vswfcihvmima3X`

Fish completion: [`completions/xdiceware.fish`](completions/xdiceware.fish).

## Wordlist

Embedded in [`internal/wordlist/default.txt`](internal/wordlist/default.txt)
(7,776 entries: 7,705 two-Han-character words + 71 four-letter English
replacements). Custom lists use `#` comments and 3 whitespace-separated fields:

```plaintext
word	pinyin	code
阿爸	aba	aaba
arch	arch	arch
```

Rules: ≥ 4 unique entries; unique lowercase ASCII `pinyin` and 4-letter `code`;
either 2 Han chars or a 4-letter English word (`word == pinyin == code`).

## Checks

```sh
go test -race ./...
go vet ./...
fish -n completions/xdiceware.fish
```

## License

[GPL-3.0](LICENSE).

- Built-in wordlist derived from
  [cfbao/chinese-diceware](https://github.com/cfbao/chinese-diceware/blob/master/pinyin.wordlist)
  (GPL-3.0).
- Encodings precomputed offline with
  [mozillazg/pinyin-data](https://github.com/mozillazg/pinyin-data/blob/master/pinyin.txt)
  (MIT, not bundled) and the
  [Rime Xiaohe schema](https://github.com/rime/rime-double-pinyin/blob/master/double_pinyin_flypy.schema.yaml).

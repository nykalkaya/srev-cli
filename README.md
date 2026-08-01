# srev-cli

A small command line tool that reverses text. `--mode words` flips the order of
whitespace separated words, `--mode runes` flips the order of every rune. Go
standard library only.

## Quick start

```
go run . alpha-beta gamma --mode words
```

```
gamma alpha-beta
```

Characters work the same way:

```
$ go run . --mode runes "hello, world"
dlrow ,olleh
```

## How it works

`ReverseWords` splits the input into words and the whitespace that follows each
one. The words are swapped, the separators stay where they are, so runs of
spaces and tabs survive the trip. Leading whitespace is kept as a prefix.

`ReverseRunes` converts the string to a `[]rune` first, so multibyte characters
such as `é` or `日` come out intact instead of turning into broken bytes.

With no text arguments the tool reads standard input and strips one trailing
newline, which makes `printf ... | srev` work.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--mode` | `words` | `words` or `runes`; `word` and `rune` are accepted too |
| `--help` | `false` | print the usage block and exit |

Exit codes: `0` on success, `2` for an unknown mode or a bad flag.

## Examples

Reverse three words:

```
$ srev one two three
three two one
```

Reverse the runes of one word:

```
$ srev --mode runes level
level
```

Read from a pipe:

```
$ printf 'a b c\n' | srev --mode words
c b a
```

## Project layout

```
main.go          flag parsing, stdin handling, exit codes
reverse.go       Reverse, ReverseWords, ReverseRunes, ParseMode
reverse_test.go  table tests for the core functions
main_test.go     table tests for the CLI entry point
```

## Development and tests

```
go vet ./...
go test ./...
```

Both test files are table driven, so a new edge case is usually one more struct
literal.

## Limitations

Word mode treats any run of Unicode whitespace as a separator. Combining marks
are separate runes and are reversed individually, which is correct for storage
but can look odd in a terminal. Output is a single line, the line structure of
stdin input is not preserved.

## License

MIT. See `LICENSE`.

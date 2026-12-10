# seeded-pwgen

A small Go exercise in deterministic password generation. The program maps a
length and seed to a charset preset, then samples characters with a local
math/rand source. The intent is reproducibility and readable code, not
cryptographic strength.

## Behaviour

- `--length` accepts 1..128; values outside the range are rejected.
- `--seed` is an int64 and selects the deterministic random stream.
- `--charset` selects `default`, `alnum`, `alpha`, or `digits`.
- `default` omits visually ambiguous characters such as `l`, `1`, `O`, and `0`.
- Output is one password followed by a newline.
- Unknown flags, extra positional arguments, and bad presets return exit code 2.

## Usage

```sh
go run . --length 20 --seed 3
```

The command prints a 20-character password drawn from the default preset.

## Caveats

- Seeded output is reproducible; do not use it for real account passwords.
- Character sampling is independent per position; there is no guarantee that
  every selected category appears.
- The default preset intentionally excludes ambiguous glyphs.

## Tests

```sh
go test ./...
```

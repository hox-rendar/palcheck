# palcheck
`palcheck` checks palindrome candidates while ignoring case, whitespace, and punctuation. It is a small Go command-line tool with plain-text and JSON output.

## Quick start

```sh
go install github.com/hox-rendar/palcheck@latest
palcheck "A man, a plan, a canal: Panama"
```

Output:

```text
yes A man, a plan, a canal: Panama
```

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-json` | `false` | Print all results as a JSON array. |
| `-quiet` | `false` | Print nothing; use the exit code only. |
| `-stdin` | `false` | Read one candidate per line from standard input. |
| `-version` | `false` | Print the version and exit. |

Flags must appear before the text arguments. Use `--` to check text that starts with a dash.

## Examples

Check several candidates at once:

```sh
palcheck "No lemon, no melon" "not a palindrome"
```

```text
yes No lemon, no melon
no not a palindrome
```

Read candidates from a file and emit JSON:

```sh
printf 'racecar\nmoon\n' | palcheck -stdin -json
```

```json
[
  {
    "input": "racecar",
    "normalized": "racecar",
    "palindrome": true
  },
  {
    "input": "moon",
    "normalized": "moon",
    "palindrome": false
  }
]
```

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Every candidate is a palindrome. |
| `1` | At least one candidate is not a palindrome. |
| `2` | Invalid flags, missing input, or an output error. |

`-quiet` keeps the exit-code contract without printing results.

## Tests

```sh
go test ./...
```

The tests cover normalization, Unicode letters, punctuation, stdin input, JSON output, and exit codes.

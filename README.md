# palcheck-cli

A small command-line palindrome checker for Go. It ignores case and punctuation so candidates such as `A man, a plan, a canal: Panama` can be tested without cleaning the input by hand.

## Behavior
- Normalizes letters and digits only.
- Lowercases letters before comparison.
- Treats empty and punctuation-only input as not a palindrome.
- Checks every argument and reports each result.
- Exits 0 when all candidates pass, 1 when any fail, 2 on usage errors.

## Usage
```
go build -o palcheck .
./palcheck a-man-a-plan
a-man-a-plan: not a palindrome
```
A positive example:
```
./palcheck "A man, a plan, a canal: Panama"
A man, a plan, a canal: Panama: palindrome
```

## Notes
- Unicode letters and digits are supported through the standard library.
- Punctuation, spaces, and symbols are ignored during normalization.
- The checker does not read from stdin; pass one candidate per argument.
- There is no config file or network access.

## Tests
```
go test ./...
```

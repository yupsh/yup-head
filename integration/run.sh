#!/bin/sh
# Integration checks for yup-head, run inside a Debian (GNU coreutils) container.
#
# parity_stdin INPUT ARGS...  — yup-head reading stdin must match GNU `head`.
# parity_file  ARGS...        — yup-head reading file operands must match GNU.
# assert WANT  ARGS...        — yup-head must produce WANT exactly (used where
#                               yup-head diverges from GNU by design; see
#                               cmd-head COMPATIBILITY.md).
set -o errexit -o nounset

fails=0
sample='1
2
3
4
5
6
7
8
9
10
11
12'

parity_stdin() {
  in=$1
  shift
  ours=$(printf '%s\n' "$in" | yup-head "$@" 2>/dev/null || true)
  gnu=$(printf '%s\n' "$in" | head "$@" 2>/dev/null || true)
  if [ "$ours" = "$gnu" ]; then
    printf 'ok    parity  head %s < stdin\n' "$*"
  else
    printf 'FAIL  parity  head %s < stdin\n        gnu:  %s\n        ours: %s\n' "$*" "$gnu" "$ours"
    fails=$((fails + 1))
  fi
}

parity_file() {
  ours=$(yup-head "$@" 2>/dev/null || true)
  gnu=$(head "$@" 2>/dev/null || true)
  if [ "$ours" = "$gnu" ]; then
    printf 'ok    parity  head %s\n' "$*"
  else
    printf 'FAIL  parity  head %s\n        gnu:  %s\n        ours: %s\n' "$*" "$gnu" "$ours"
    fails=$((fails + 1))
  fi
}

assert() {
  want=$1
  shift
  got=$(yup-head "$@" 2>/dev/null || true)
  if [ "$got" = "$want" ]; then
    printf 'ok    assert  head %s\n' "$*"
  else
    printf 'FAIL  assert  head %s\n        want: %s\n        got:  %s\n' "$*" "$want" "$got"
    fails=$((fails + 1))
  fi
}

# Default: first 10 lines. Line mode matches GNU byte-for-byte.
parity_stdin "$sample"
# -n: explicit line counts, including more lines than the input has.
parity_stdin "$sample" -n 3
parity_stdin "$sample" -n 1
parity_stdin "$sample" -n 100

# Single file operand: matches GNU (no header for a lone file).
printf '%s\n' "$sample" >/tmp/a.txt
printf 'one\ntwo\nthree\n' >/tmp/b.txt
parity_file -n 2 /tmp/a.txt

# Documented divergence: the output is lines, so -c gives a last newline that GNU
# does not write. A command substitution removes it.
parity_stdin 'hello world' -c 5

# Documented divergence: with more than one file GNU writes a header before each
# file. yup-head writes the lines only.
assert "$(printf '1\n2\none\ntwo')" -n 2 /tmp/a.txt /tmp/b.txt

if [ "$fails" -ne 0 ]; then
  printf '\n%s check(s) failed\n' "$fails"
  exit 1
fi
printf '\nall checks passed\n'

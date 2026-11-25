package hookvm

import (
	"bytes"
	"regexp"
	"strings"
)

// Lamplighter: bounded replacements (audit D-5).
//
// strings.ReplaceAll, bytes.ReplaceAll and regexp.ReplaceAllString built the
// whole result before the hook's memory budget was charged. Within the 4 MiB
// budget, ReplaceAll(Repeat("a", 2e6), "a", Repeat("b", 1e6)) asked Go for
// about 2 TB, a fatal out-of-memory that recover cannot catch, which ended the
// server and every running task; one dry-run API call was enough. These
// checks work out the result's size, or a bound on it, first and stop the hook
// when it would not fit.

func (e *vm) lamplighterFits(n int64) {
	if n > 0 && (n > e.memLimit || e.memUsed+n > e.memLimit) {
		e.fail(ErrMemoryLimit)
	}
}

func (e *vm) lamplighterCheckReplaceString(s, old, repl string) {
	e.lamplighterFits(int64(len(s)) + int64(strings.Count(s, old))*int64(len(repl)-len(old)))
}

func (e *vm) lamplighterCheckReplaceBytes(s, old, repl []byte) {
	e.lamplighterFits(int64(len(s)) + int64(bytes.Count(s, old))*int64(len(repl)-len(old)))
}

// lamplighterCheckReplaceRegexp bounds the result: each match adds at most the
// template, with every $ in it expanded to the whole input.
func (e *vm) lamplighterCheckReplaceRegexp(re *regexp.Regexp, s, repl string) {
	matches := int64(len(re.FindAllStringIndex(s, -1)))
	if matches == 0 {
		return
	}
	perMatch := int64(len(repl)) + int64(strings.Count(repl, "$"))*int64(len(s))
	e.lamplighterFits(int64(len(s)) + matches*perMatch)
}

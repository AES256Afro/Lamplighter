package db

import "strings"

// Lamplighter: the asset filter says what it does not understand (audit D-14).

// lamplighterLooksLikeField reports whether the word that ends at i is
// followed by a filter operator. ARTEX read an unknown "field=value"
// (hostname=x, a typo) as free text and returned no assets without a word; now
// it parses as a field, and the builder answers "unknown field". Text with an
// operator in it can still be searched in quotes.
func lamplighterLooksLikeField(s string, i int) bool {
	if i >= len(s) {
		return false
	}
	switch s[i] {
	case '=', '>', '<':
		return true
	case '!':
		return i+1 < len(s) && s[i+1] == '='
	}
	return false
}

// lamplighterLikeEscape makes a value match itself in an ILIKE pattern: % and
// _ in what the operator typed are characters, not wildcards.
func lamplighterLikeEscape(v string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(v)
}

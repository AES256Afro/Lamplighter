package db

import "strings"

// NormalizeSeverity returns the stored form of a severity a model or a caller
// wrote. ARTEX stored the agent's text as written, and every reader matched it
// case-sensitively: "High" sorted as critical in the report, fell out of the
// export's counts and out of every notification filter (audit F-1). Known
// spellings map to the four levels; anything else, informational included, is
// low, the least severe level there is.
func NormalizeSeverity(s string) string {
	v := strings.ToLower(strings.TrimSpace(s))
	switch v {
	case SeverityCritical, SeverityHigh, SeverityMedium, SeverityLow:
		return v
	case "crit", "severe", "p0", "p1":
		return SeverityCritical
	case "hi", "important", "p2":
		return SeverityHigh
	case "med", "moderate", "p3":
		return SeverityMedium
	}
	return SeverityLow
}

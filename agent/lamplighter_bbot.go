package agent

// Lamplighter: bounded bbot ingest (audit C-10).
//
// ingest_bbot recorded every out-of-scope event as its own fact node, one at
// a time, with no file-size or item cap; an ordinary large bbot run flooded the
// graph and the overview. ingest_scan_output already capped its input.

const (
	lamplighterMaxIntelFacts = 200 // out-of-scope events recorded as facts per call
	lamplighterMaxFactErrors = 20  // fact errors reported per call
)

// lamplighterCapIntel returns the intel events to record and, when some are
// left out, says how many in out.
func lamplighterCapIntel(intel []bbotEvent, out map[string]any) []bbotEvent {
	if len(intel) <= lamplighterMaxIntelFacts {
		return intel
	}
	out["intel_not_recorded"] = len(intel) - lamplighterMaxIntelFacts
	out["intel_note"] = "only the first 200 out-of-scope events were recorded as facts; the rest are in the bbot output file"
	return intel[:lamplighterMaxIntelFacts]
}

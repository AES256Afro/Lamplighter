package egress

import "time"

// lamplighterIdleAfter is how long a host may go unused before the governor
// forgets it. ARTEX kept every host it ever paced, so a long recon run over
// many hosts grew the map without end.
const lamplighterIdleAfter = 10 * time.Minute

// lamplighterIdleHost reports whether h can be forgotten: nothing in flight,
// no slot held, no backoff running, and no request for lamplighterIdleAfter.
// Called with g.mu held.
func lamplighterIdleHost(h *hostState) bool {
	now := time.Now()
	return h.inflight == 0 && len(h.slots) == 0 && now.After(h.notBefore) && now.Sub(h.last) > lamplighterIdleAfter
}

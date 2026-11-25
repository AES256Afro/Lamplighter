package egress

import (
	"testing"
	"time"
)

func TestLamplighterForgetsIdleHosts(t *testing.T) {
	g := &Governor{hosts: map[string]*hostState{
		"old":     {slots: make(chan struct{}, 1), last: time.Now().Add(-time.Hour)},
		"recent":  {slots: make(chan struct{}, 1), last: time.Now()},
		"busy":    {slots: make(chan struct{}, 1), last: time.Now().Add(-time.Hour), inflight: 1},
		"backoff": {slots: make(chan struct{}, 1), last: time.Now().Add(-time.Hour), notBefore: time.Now().Add(time.Minute)},
	}}
	g.report()
	for key, want := range map[string]bool{"old": false, "recent": true, "busy": true, "backoff": true} {
		if _, ok := g.hosts[key]; ok != want {
			t.Errorf("%s kept = %v, want %v", key, ok, want)
		}
	}
}

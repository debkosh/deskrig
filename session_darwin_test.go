package main

import (
	"testing"
	"time"
)

// A job not seen as it starts, that runs for a minute and is then seen gone just before its exit
// code is read, has not been gone for a minute.
func TestGoneForStartsAgainOnceTheJobRuns(t *testing.T) {
	var g goneFor
	at := time.Now()
	g.look(false, at)
	g.look(true, at.Add(30*time.Millisecond))
	if got := g.look(false, at.Add(time.Minute)); got != 0 {
		t.Errorf("just gone, but counted %v", got)
	}
	if got := g.look(false, at.Add(time.Minute+2*time.Second)); got != 2*time.Second {
		t.Errorf("gone for 2s, but counted %v", got)
	}
}

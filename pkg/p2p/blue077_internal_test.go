package p2p

import (
	"testing"
	"time"
)

// RED-185 (D297): the chase's roll steps a second. Rolls within the rate
// add up; past it one is refused until the next second; one larger than
// the whole rate passes in a second with nothing else spent, so any depth
// gets through; a roll of no steps always passes. The setting takes its
// default and is held to its ceiling.
func TestBlue077TheChasePaysItsRollsFromOneBudget(t *testing.T) {
	var c chaseSteps
	now := time.Now()
	if !c.spend(600, 1000, now) || !c.spend(400, 1000, now) {
		t.Fatal("rolls within the rate were refused")
	}
	if c.spend(1, 1000, now.Add(500*time.Millisecond)) {
		t.Fatal("a roll past the rate passed in the same second")
	}
	if !c.spend(0, 1000, now) {
		t.Fatal("a roll of no steps was refused")
	}
	next := now.Add(time.Second)
	if !c.spend(1_000_000, 1000, next) {
		t.Fatal("a roll larger than the whole rate did not pass in a second with nothing spent")
	}
	if c.spend(1, 1000, next.Add(10*time.Millisecond)) {
		t.Fatal("a roll passed in the second a larger-than-rate roll took")
	}
	if !c.spend(1, 1000, next.Add(time.Second)) {
		t.Fatal("a roll was refused in the next second")
	}
	for _, v := range []struct{ in, want int }{{0, DefaultChaseStepRate}, {-1, DefaultChaseStepRate}, {5, 5}, {MaxChaseStepRate + 1, MaxChaseStepRate}} {
		if got := chaseStepRate(v.in); got != v.want {
			t.Fatalf("chaseStepRate(%d) = %d, want %d", v.in, got, v.want)
		}
	}
}

// Package rules holds the rules of the game. It uses no graphics or sound, so it can be tested without a screen.
//
// You keep running around a ring, and switch between inside and outside to avoid spikes and collect stars.
package rules

import (
	"math"
	"math/rand/v2"
)

const (
	View = 5.2  // how far ahead you can see, in radians. Less than a full turn (2π), so that it doesn't overlap what's behind
	gap  = 0.75 // the distance between spikes. There's only one in each place, so you can always avoid it
	hit  = 0.09 // how close counts as touching
)

// Event is what happened in one frame.
type Event int

const (
	None   Event = iota
	Got          // took a star
	Missed       // hit a spike
)

// Item is a star or a spike on the ring.
type Item struct {
	At     float64 // distance from the start, in radians
	Inside bool
	Spike  bool
}

// World is the state of a run.
type World struct {
	At     float64 // distance so far, in radians
	Inside bool
	Items  []Item
	Score  int
	next   float64
	rnd    *rand.Rand
}

// New starts a new run. The same seed gives the same layout.
func New(seed uint64) *World {
	w := &World{next: 2, rnd: rand.New(rand.NewPCG(seed, 1))}
	w.fill()
	return w
}

// Flip switches between the inside and the outside of the ring.
func (w *World) Flip() { w.Inside = !w.Inside }

// Step moves time forward by dt seconds.
func (w *World) Step(dt float64) Event {
	w.At += math.Min(1.6+0.04*float64(w.Score), 3) * dt
	event := None
	keep := w.Items[:0]
	for _, it := range w.Items {
		switch touch := it.Inside == w.Inside && math.Abs(it.At-w.At) < hit; {
		case touch && it.Spike:
			return Missed
		case touch:
			w.Score++
			event = Got
		case it.At > w.At-0.5:
			keep = append(keep, it)
		}
	}
	w.Items = keep
	w.fill()
	return event
}

// fill places spikes and stars as far ahead as you can see.
func (w *World) fill() {
	for ; w.next < w.At+View; w.next += gap {
		inside := w.rnd.IntN(2) == 0
		w.Items = append(w.Items, Item{At: w.next, Inside: inside, Spike: true})
		if w.rnd.IntN(3) > 0 {
			w.Items = append(w.Items, Item{At: w.next, Inside: !inside})
		}
	}
}

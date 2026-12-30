// Package rules はゲームのルールです。描画も音も使わないので、画面なしでテストできます。
//
// 輪の上を走り続け、内側と外側を切り替えて、トゲをよけながら星を集めます。
package rules

import (
	"math"
	"math/rand/v2"
)

const (
	View = 5.2  // 何ラジアン先まで見えるか。1 周 (2π) より短くして、後ろと重ならないようにする
	gap  = 0.75 // トゲとトゲの間隔。1 か所に 1 本だけなので、必ずよけられる
	hit  = 0.09 // 触れたとみなす距離
)

// Event は 1 フレームに起きたことです。
type Event int

const (
	None   Event = iota
	Got          // 星を取った
	Missed       // トゲに当たった
)

// Item は輪の上に置かれた星かトゲです。
type Item struct {
	At     float64 // 走り始めからの距離 (ラジアン)
	Inside bool
	Spike  bool
}

// World は遊んでいる間の状態です。
type World struct {
	At     float64 // 走った距離 (ラジアン)
	Inside bool
	Items  []Item
	Score  int
	next   float64
	rnd    *rand.Rand
}

// New は新しいゲームを始めます。seed が同じなら、同じ配置になります。
func New(seed uint64) *World {
	w := &World{next: 2, rnd: rand.New(rand.NewPCG(seed, 1))}
	w.fill()
	return w
}

// Flip は輪の内側と外側を切り替えます。
func (w *World) Flip() { w.Inside = !w.Inside }

// Step は時間を dt 秒だけ進めます。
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

// fill は見える範囲の先まで、トゲと星を置きます。
func (w *World) fill() {
	for ; w.next < w.At+View; w.next += gap {
		inside := w.rnd.IntN(2) == 0
		w.Items = append(w.Items, Item{At: w.next, Inside: inside, Spike: true})
		if w.rnd.IntN(3) > 0 {
			w.Items = append(w.Items, Item{At: w.next, Inside: !inside})
		}
	}
}

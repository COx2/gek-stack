// Package sound makes the sound effects in code and plays them. There are no sound files.
package sound

import (
	"encoding/binary"
	"math"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const rate = 48000

// Player plays the sound effects.
type Player struct {
	ctx             *audio.Context // nil when there is no sound
	flip, got, miss []byte
}

// New makes the sound effects. On a computer that can't play sound, the game goes on in silence.
func New() *Player {
	p := &Player{
		flip: tone(0.06, 0.20, 440, 660),
		got:  tone(0.16, 0.30, 880, 1320),
		miss: tone(0.45, 0.35, 330, 70),
	}
	if hasDevice() {
		p.ctx = audio.NewContext(rate)
	}
	return p
}

func (p *Player) Flip() { p.play(p.flip) }
func (p *Player) Got()  { p.play(p.got) }
func (p *Player) Miss() { p.play(p.miss) }

func (p *Player) play(pcm []byte) {
	if p.ctx != nil {
		p.ctx.NewPlayerFromBytes(pcm).Play()
	}
}

// tone makes a sound that slides from one pitch to another (in Hz) as it fades away.
func tone(seconds, volume, from, to float64) []byte {
	n := int(seconds * rate)
	pcm := make([]byte, 0, n*4)
	phase := 0.0
	for i := range n {
		t := float64(i) / float64(n)
		phase += 2 * math.Pi * (from + (to-from)*t) / rate
		wave := math.Sin(phase) + 0.3*math.Sin(2*phase)
		v := uint16(int16(wave * volume * (1 - t) * math.MaxInt16 / 1.3))
		pcm = binary.LittleEndian.AppendUint16(pcm, v) // left
		pcm = binary.LittleEndian.AppendUint16(pcm, v) // right
	}
	return pcm
}

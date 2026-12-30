// Package game takes care of the screen, the input and saving the best score. The rules are in internal/rules.
package game

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gobold"

	"yourgame/internal/rules"
	"yourgame/internal/sound"
)

// Width and Height are the size the game is drawn at. It's scaled to fit the window.
const (
	Width  = 960
	Height = 640

	centerX, centerY = Width / 2, Height / 2
	radius           = 200
	lane             = 24 // distance from the ring to where you run
)

var (
	back  = color.RGBA{0x15, 0x18, 0x1b, 0xff}
	ink   = color.RGBA{0xf1, 0xf1, 0xef, 0xff}
	muted = color.RGBA{0x8a, 0x8f, 0x94, 0xff}
	gold  = color.RGBA{0xff, 0xc8, 0x3d, 0xff}
	red   = color.RGBA{0xf0, 0x4e, 0x3e, 0xff}
)

type scene int

const (
	title scene = iota
	playing
	over
)

// Game implements ebiten.Game.
type Game struct {
	dir   string // where the best score is saved. If it's empty, nothing is saved
	scene scene
	wait  int // ignores a press right after the end of a run
	best  int
	world *rules.World
	sound *sound.Player
	font  *text.GoTextFaceSource
}

// New makes a game that saves the best score in dir.
func New(dir string) *Game {
	font, err := text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		panic(err) // the font is built in, so this doesn't happen
	}
	g := &Game{dir: dir, world: rules.New(rand.Uint64()), sound: sound.New(), font: font}
	if b, err := os.ReadFile(g.save()); err == nil {
		g.best, _ = strconv.Atoi(strings.TrimSpace(string(b)))
	}
	return g
}

func (g *Game) save() string { return filepath.Join(g.dir, "best.txt") }

// Layout returns the size of the screen.
func (g *Game) Layout(int, int) (int, int) { return Width, Height }

// Update is called 60 times a second.
func (g *Game) Update() error {
	pressed := button()
	if g.scene != playing {
		if g.wait--; pressed && g.wait <= 0 {
			g.world = rules.New(rand.Uint64())
			g.scene = playing
		}
		return nil
	}
	if pressed {
		g.world.Flip()
		g.sound.Flip()
	}
	switch g.world.Step(1.0 / ebiten.DefaultTPS) {
	case rules.Got:
		g.sound.Got()
	case rules.Missed:
		g.sound.Miss()
		g.scene, g.wait = over, 30
		if g.world.Score > g.best {
			g.best = g.world.Score
			// The game goes on even if the score can't be saved
			if g.dir != "" && os.MkdirAll(g.dir, 0o755) == nil {
				_ = os.WriteFile(g.save(), []byte(strconv.Itoa(g.best)+"\n"), 0o644)
			}
		}
	}
	return nil
}

// button reports whether the space key, the mouse button or the gamepad button was just pressed.
func button() bool {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return true
	}
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightBottom) {
			return true
		}
	}
	return false
}

// Draw draws the screen.
func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(back)
	vector.StrokeCircle(screen, centerX, centerY, radius, 6, ink, true)
	w := g.world
	for _, it := range w.Items {
		// Things far ahead are small, and grow to full size as they come closer
		size := float32(math.Min(1, (rules.View-(it.At-w.At))*2))
		x, y := place(it.At, it.Inside)
		if it.Spike {
			spike(screen, it, size)
		} else {
			vector.FillCircle(screen, x, y, 8*size, gold, true)
		}
	}
	x, y := place(w.At, w.Inside)
	c := ink
	if g.scene == over {
		c = red
	}
	vector.FillCircle(screen, x, y, 15, c, true)

	g.text(screen, strconv.Itoa(w.Score), 88, centerY-14, ink)
	switch g.scene {
	case title:
		g.text(screen, "Press Space", 24, centerY+52, gold)
	case over:
		g.text(screen, "Try again: Space", 20, centerY+52, gold)
	}
	if g.best > 0 {
		g.text(screen, fmt.Sprint("Best ", g.best), 20, centerY+84, muted)
	}
}

// place turns a distance along the ring into a position on the screen.
func place(at float64, inside bool) (x, y float32) {
	r := float64(radius + lane)
	if inside {
		r = radius - lane
	}
	sin, cos := math.Sincos(at - math.Pi/2)
	return float32(centerX + r*cos), float32(centerY + r*sin)
}

// spike draws a triangle that grows out of the ring.
func spike(screen *ebiten.Image, it rules.Item, size float32) {
	sin, cos := math.Sincos(it.At - math.Pi/2)
	out := float64(38 * size)
	if it.Inside {
		out = -out
	}
	at := func(r, side float64) (float32, float32) {
		return float32(centerX + r*cos - side*sin), float32(centerY + r*sin + side*cos)
	}
	var p vector.Path
	p.MoveTo(at(radius, -12))
	p.LineTo(at(radius, 12))
	p.LineTo(at(radius+out, 0))
	p.Close()
	var op vector.DrawPathOptions
	op.AntiAlias = true
	op.ColorScale.ScaleWithColor(red)
	vector.FillPath(screen, &p, nil, &op)
}

func (g *Game) text(screen *ebiten.Image, s string, size, y float64, c color.Color) {
	var op text.DrawOptions
	op.GeoM.Translate(centerX, y)
	op.ColorScale.ScaleWithColor(c)
	op.PrimaryAlign, op.SecondaryAlign = text.AlignCenter, text.AlignCenter
	text.Draw(screen, s, &text.GoTextFace{Source: g.font, Size: size}, &op)
}

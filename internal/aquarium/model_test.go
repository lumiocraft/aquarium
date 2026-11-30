package aquarium

import (
	"github.com/lumiocraft/lumio-aquarium/internal/beat"
	"math"
	"testing"
)

func TestBounds(t *testing.T) {
	m := New(1, 18)
	m.Feed(100)
	for i := 0; i < 20000; i++ {
		m.Update(.05)
		for _, f := range m.Fish {
			if math.IsNaN(f.X) || math.IsNaN(f.Y) || f.X < 24 || f.X > 296 || f.Y < 24 || f.Y > 170 {
				t.Fatal(f)
			}
		}
	}
	if len(m.Food) != 0 || len(m.Sparks) != 0 {
		t.Fatal("effects not reclaimed")
	}
}
func TestFeed(t *testing.T) {
	m := New(2, 1)
	m.Fish[0].X = 160
	m.Fish[0].Y = 25
	if !m.Feed(160) || m.Feed(160) {
		t.Fatal("cooldown")
	}
	for i := 0; i < 400; i++ {
		m.Update(.05)
	}
	if m.Meals < 1 {
		t.Fatal("fish did not eat")
	}
	if len(m.Food) > 24 {
		t.Fatal("unbounded food")
	}
}
func TestPause(t *testing.T) {
	m := New(3, 6)
	m.Paused = true
	before := m.Fish[0]
	m.Update(.05)
	if m.Fish[0] != before || m.T != 0 {
		t.Fatal("pause moved fish")
	}
}
func TestRenderer(t *testing.T) {
	for theme := 0; theme < len(themes); theme++ {
		m := New(4, 18)
		m.Theme = theme
		for scale := 1; scale <= 4; scale++ {
			r := NewRenderer(scale)
			im := r.Render(m)
			if im.Bounds().Dx() != 320*scale || im.Bounds().Dy() != 200*scale {
				t.Fatal("wrong size")
			}
			for i := 3; i < len(im.Pix); i += 4 {
				if im.Pix[i] != 255 {
					t.Fatal("unexpected alpha")
				}
			}
		}
	}
}

func TestScalePixelsMatch(t *testing.T) {
	m := New(3, 12)
	m.Feed(140)
	m.Update(.05)
	one := NewRenderer(1).Render(m)
	four := NewRenderer(4).Render(m)
	for y := 0; y < 200; y++ {
		for x := 0; x < 320; x++ {
			if one.RGBAAt(x, y) != four.RGBAAt(x*4+2, y*4+2) {
				t.Fatal("scale pixels differ")
			}
		}
	}
}

func BenchmarkRenderSmall(b *testing.B) {
	m := New(1, 12)
	r := NewRenderer(2)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		m.Update(.033)
		r.Render(m)
	}
}
func BenchmarkRenderLarge(b *testing.B) {
	m := New(1, 18)
	r := NewRenderer(4)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		m.Update(.033)
		r.Render(m)
	}
}

func TestInvalidInput(t *testing.T) {
	m := New(1, 8)
	before := m.Fish[0]
	for _, dt := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		m.Update(dt)
	}
	if m.Fish[0] != before || m.Feed(math.NaN()) || m.Feed(math.Inf(1)) {
		t.Fatal("invalid input affected tank")
	}
	m.Paused = true
	if m.Feed(160) {
		t.Fatal("feeding while paused")
	}
}

func TestMusicReaction(t *testing.T) {
	m := New(1, 8)
	m.MusicOn = true
	for i := 0; i < 20; i++ {
		m.React(.05, beat.Output{Level: .9, Playing: true, Beat: i%10 == 0})
	}
	if m.Energy < .7 {
		t.Fatal("no reaction")
	}
	m.Reduced = true
	m.Pulse = 0
	m.React(.05, beat.Output{Level: .9, Playing: true, Beat: true})
	if m.Pulse != 0 {
		t.Fatal("reduced mode flashes")
	}
	m.MusicOn = false
	for i := 0; i < 60; i++ {
		m.React(.05, beat.Output{Level: 1, Playing: true, Beat: true})
	}
	if m.Energy > .01 {
		t.Fatal("music off still reacts")
	}
}

// Package aquarium is an original, deterministic tiny aquarium simulation.
package aquarium

import (
	"github.com/lumiocraft/lumio-aquarium/internal/beat"
	"math"
	"math/rand"
)

type Fish struct {
	X, Y, VX, VY, TargetX, TargetY, Phase float64
	Kind                                  int
	Fed                                   float64
}
type Food struct{ X, Y, Age float64 }
type Bubble struct{ X, Y, R, Speed float64 }
type Spark struct{ X, Y, Age float64 }
type Model struct {
	Energy, Pulse    float64
	MusicOn, Reduced bool

	Fish         []Fish
	Food         []Food
	Bubbles      []Bubble
	Sparks       []Spark
	T            float64
	Theme        int
	Paused       bool
	rng          *rand.Rand
	feedCooldown float64
	Meals        int
	Effects      bool
}

var ThemeNames = []string{"Coral dawn", "Ember night", "Meadow pond", "Peach soda", "Deep ember"}
var FishNames = []string{"Clownfish", "Tang", "Goldfish", "Guppy", "Puffer", "Betta"}

func New(seed int64, count int) *Model {
	if count < 1 {
		count = 1
	}
	if count > 18 {
		count = 18
	}
	m := &Model{rng: rand.New(rand.NewSource(seed)), Effects: true}
	for i := 0; i < count; i++ {
		f := Fish{X: 25 + m.rng.Float64()*270, Y: 30 + m.rng.Float64()*130, VX: (m.rng.Float64()*2 - 1) * 22, Kind: i % 6, Phase: m.rng.Float64() * 6.28}
		m.Fish = append(m.Fish, f)
	}
	for i := 0; i < 14; i++ {
		m.Bubbles = append(m.Bubbles, Bubble{m.rng.Float64() * 320, m.rng.Float64() * 200, 1 + m.rng.Float64()*2, 6 + m.rng.Float64()*13})
	}
	return m
}
func (m *Model) Feed(x float64) bool {
	if math.IsNaN(x) || math.IsInf(x, 0) || m.Paused {
		return false
	}
	if m.feedCooldown > 0 || len(m.Food) >= 24 {
		return false
	}
	m.feedCooldown = .5
	for i := 0; i < 8; i++ {
		m.Food = append(m.Food, Food{math.Max(12, math.Min(308, x+(m.rng.Float64()-.5)*45)), 15, 0})
	}
	return true
}
func (m *Model) Update(dt float64) {
	if m.Paused {
		return
	}
	if dt <= 0 || math.IsNaN(dt) || math.IsInf(dt, 0) {
		return
	}
	if dt > .1 {
		dt = .1
	}
	m.T += dt
	m.feedCooldown = math.Max(0, m.feedCooldown-dt)
	for i := range m.Fish {
		f := &m.Fish[i]
		tx, ty := f.X+f.VX*2, 80+math.Sin(m.T*.4+f.Phase)*48
		closest := 1e10
		food := -1
		for j, p := range m.Food {
			d := math.Hypot(p.X-f.X, p.Y-f.Y)
			if d < closest {
				closest = d
				food = j
				tx, ty = p.X, p.Y
			}
		}
		if food >= 0 && closest < 11 {
			m.Food = append(m.Food[:food], m.Food[food+1:]...)
			m.Meals++
			f.Fed = 1.6
			m.Sparks = append(m.Sparks, Spark{f.X, f.Y, 0})
		}
		if f.X < 28 {
			tx = 80
		}
		if f.X > 292 {
			tx = 240
		}
		if tx > f.X {
			f.VX += dt * 12
		} else {
			f.VX -= dt * 12
		}
		speed := 27.0
		if m.MusicOn && !m.Reduced {
			speed += m.Energy * 14
		}
		f.VX = math.Max(-speed, math.Min(speed, f.VX))
		// Gentle separation keeps a dense tank from collapsing into one stack.
		sep := 0.0
		for j := range m.Fish {
			if j == i {
				continue
			}
			other := m.Fish[j]
			dx, dy := f.X-other.X, f.Y-other.Y
			dist := math.Hypot(dx, dy)
			if dist > 0 && dist < 19 {
				if dy >= 0 {
					sep += (19 - dist) * 1.8
				} else {
					sep -= (19 - dist) * 1.8
				}
			}
		}
		f.VY = math.Max(-18, math.Min(18, (ty-f.Y)*.7+sep))
		f.X = math.Max(24, math.Min(296, f.X+f.VX*dt*(1+m.Energy*.45)))
		f.Y = math.Max(24, math.Min(170, f.Y+f.VY*dt))
		f.Fed = math.Max(0, f.Fed-dt)
	}
	n := 0
	for _, p := range m.Food {
		p.Age += dt
		p.Y += dt * 12
		if p.Y < 182 && p.Age < 18 {
			m.Food[n] = p
			n++
		}
	}
	m.Food = m.Food[:n]
	for i := range m.Bubbles {
		b := &m.Bubbles[i]
		b.Y -= b.Speed * dt * (1 + m.Energy*.9)
		if b.Y < 12 {
			b.Y = 187
			b.X = m.rng.Float64() * 320
		}
	}
	n = 0
	for _, s := range m.Sparks {
		s.Age += dt
		s.Y -= dt * 16
		if s.Age < 1.1 {
			m.Sparks[n] = s
			n++
		}
	}
	m.Sparks = m.Sparks[:n]
}

// React consumes loudness-derived beat information, never raw audio.
func (m *Model) React(dt float64, in beat.Output) {
	if dt <= 0 || dt > .5 || math.IsNaN(dt) || math.IsInf(dt, 0) {
		return
	}
	target := 0.0
	if m.MusicOn && in.Playing && !math.IsNaN(in.Level) && !math.IsInf(in.Level, 0) {
		target = math.Max(0, math.Min(1, in.Level))
	}
	m.Energy += (target - m.Energy) * (1 - math.Exp(-dt/.22))
	m.Pulse = math.Max(0, m.Pulse-dt*3)
	if m.MusicOn && in.Beat && !m.Reduced {
		m.Pulse = 1
	}
}

package beat

import (
	"math"
	"testing"
)

// kick makes a synthetic loudness stream: a decaying thump on every beat over a quiet bed.
func kick(bpm float64, seconds float64, bed float64) (peaks []float64) {
	const fps = 60.0
	period := 60 / bpm
	for i := 0; i < int(seconds*fps); i++ {
		t := float64(i) / fps
		ph := math.Mod(t, period)
		peaks = append(peaks, math.Min(1, bed+0.7*math.Exp(-ph/0.09)))
	}
	return
}

func run(peaks []float64) (beats int, last Output) {
	d := New()
	for _, p := range peaks {
		o := d.Feed(p, 1.0/60)
		if o.Beat {
			beats++
		}
		last = o
	}
	return
}

func TestTempoLocks(t *testing.T) {
	for _, bpm := range []float64{80, 100, 120, 128, 140} {
		beats, o := run(kick(bpm, 20, 0.12))
		want := int(20 * bpm / 60)
		if beats < want*8/10 || beats > want*12/10 {
			t.Errorf("%v bpm: %d beats, want about %d", bpm, beats, want)
		}
		if math.Abs(o.BPM-bpm) > bpm*0.05 {
			t.Errorf("%v bpm: estimated %.1f", bpm, o.BPM)
		}
	}
}

func TestSilenceIsNotMusic(t *testing.T) {
	beats, o := run(make([]float64, 600))
	if beats != 0 || o.Playing || o.BPM != 0 {
		t.Fatalf("silence gave beats=%d playing=%v bpm=%v", beats, o.Playing, o.BPM)
	}
}

func TestSteadyToneHasNoBeats(t *testing.T) {
	p := make([]float64, 1200)
	for i := range p {
		p[i] = 0.4
	}
	beats, o := run(p)
	if beats > 4 || !o.Playing {
		t.Fatalf("steady tone: beats=%d playing=%v", beats, o.Playing)
	}
}

func TestForgetsTempoAfterStop(t *testing.T) {
	d := New()
	for _, p := range kick(120, 10, 0.1) {
		d.Feed(p, 1.0/60)
	}
	var o Output
	for i := 0; i < 60*4; i++ {
		o = d.Feed(0, 1.0/60)
	}
	if o.BPM != 0 || o.Playing {
		t.Fatalf("after stop: bpm=%v playing=%v", o.BPM, o.Playing)
	}
}

func TestInvalidReadingsDoNotPoisonDetector(t *testing.T) {
	d := New()
	for _, p := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), -20, 50} {
		for _, dt := range []float64{math.NaN(), math.Inf(1), -2, 0, 2} {
			o := d.Feed(p, dt)
			if math.IsNaN(o.Level) || math.IsNaN(o.BPM) || math.IsInf(o.Level, 0) {
				t.Fatal(o)
			}
		}
	}
	d.Reset()
	for _, p := range kick(120, 20, .1) {
		d.Feed(p, 1.0/60)
	}
	if math.Abs(d.bpm-120) > 6 {
		t.Fatal("could not recover", d.bpm)
	}
}

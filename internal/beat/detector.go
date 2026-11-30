// Package beat finds the rhythm in a stream of loudness readings.
//
// The Windows overlay reads the peak level of the default speakers (about 60
// times a second). That is only a loudness number, never the audio itself, so
// nothing about what you listen to is recorded or analysed beyond "how loud is
// it right now". The detector turns that number into beats and a tempo.
package beat

import (
	"math"
	"sort"
)

// Output is what the detector reports after each reading.
type Output struct {
	Level   float64 // smoothed loudness 0..1 (music energy)
	Playing bool    // sound has been audible recently
	Beat    bool    // a beat landed on this reading
	Strong  bool    // the beat was a big one (kick / drop)
	BPM     float64 // tempo estimate, 0 when unknown
	Silence float64 // seconds since the last audible sound
}

// Detector is not safe for concurrent use.
type Detector struct {
	fast, slow, level float64
	t, lastBeat       float64
	silence           float64
	gaps              []float64
	bpm               float64
	prevFast          float64
	peakRef           float64
}

const (
	audible   = 0.012 // below this the output is treated as silence
	minGap    = 0.24  // seconds, caps the tempo at 250 BPM
	maxGap    = 1.25  // slower than ~48 BPM is not a pulse
	thresh    = 1.22  // a beat is a reading this much above the recent average
	floorGain = 0.03
)

// New returns a detector.
func New() *Detector { return &Detector{silence: 99, peakRef: 0.2} }

// Reset forgets the tempo (a new song started or playback stopped).
func (d *Detector) Reset() {
	*d = Detector{silence: d.silence, peakRef: 0.2}
}

// Feed adds one reading (peak 0..1) taken dt seconds after the previous one.
func (d *Detector) Feed(peak, dt float64) Output {
	if math.IsNaN(dt) || math.IsInf(dt, 0) || dt <= 0 || dt > 1 {
		dt = 1.0 / 60
	}
	if math.IsNaN(peak) || math.IsInf(peak, 0) {
		peak = 0
	}
	if peak < 0 {
		peak = 0
	}
	if peak > 1 {
		peak = 1
	}
	d.t += dt
	if peak > audible {
		d.silence = 0
	} else {
		d.silence += dt
	}
	d.fast += (peak - d.fast) * (1 - math.Exp(-dt/0.035))
	d.slow += (peak - d.slow) * (1 - math.Exp(-dt/0.55))
	d.level += (peak - d.level) * (1 - math.Exp(-dt/0.18))
	d.peakRef = math.Max(d.peakRef*math.Exp(-dt/6), peak)

	out := Output{Level: math.Min(1, d.level/math.Max(d.peakRef, 0.08)), Playing: d.silence < 1.5, Silence: d.silence}
	rising := d.fast > d.prevFast
	d.prevFast = d.fast
	if d.silence > 2.5 {
		// The song stopped: forget the tempo so the next one starts fresh.
		d.gaps = d.gaps[:0]
		d.bpm = 0
	}
	if rising && d.fast > d.slow*thresh+floorGain*d.peakRef && d.fast > audible*2 && d.t-d.lastBeat >= minGap {
		gap := d.t - d.lastBeat
		if d.lastBeat > 0 && gap <= maxGap {
			d.gaps = append(d.gaps, gap)
			if len(d.gaps) > 24 {
				d.gaps = d.gaps[1:]
			}
			d.updateBPM()
		} else if gap > maxGap {
			d.gaps = d.gaps[:0]
		}
		d.lastBeat = d.t
		out.Beat = true
		out.Strong = d.fast > d.slow*1.7+0.04*d.peakRef
	}
	out.BPM = d.bpm
	return out
}

// updateBPM takes the most common gap (folding half and double tempo into the
// 70..170 range) so a stray off-beat does not throw the estimate around.
func (d *Detector) updateBPM() {
	if len(d.gaps) < 4 {
		return
	}
	bpms := make([]float64, 0, len(d.gaps))
	for _, g := range d.gaps {
		b := 60 / g
		for b < 70 {
			b *= 2
		}
		for b > 170 {
			b /= 2
		}
		bpms = append(bpms, b)
	}
	// Densest cluster: the value with the most neighbours within 6%.
	sort.Float64s(bpms)
	best, bestN := bpms[len(bpms)/2], 0
	for _, c := range bpms {
		n := 0
		sum := 0.0
		for _, o := range bpms {
			if math.Abs(o-c)/c < 0.06 {
				n++
				sum += o
			}
		}
		if n > bestN {
			bestN, best = n, sum/float64(n)
		}
	}
	if d.bpm == 0 {
		d.bpm = best
	} else {
		d.bpm += (best - d.bpm) * 0.3
	}
}

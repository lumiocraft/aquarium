package aquarium

import (
	"image"
	"image/color"
	"math"
)

type Palette struct{ Top, Bottom, Sand, Edge, Plant, Rock color.RGBA }

func rgba(x uint32) color.RGBA { return color.RGBA{uint8(x >> 16), uint8(x >> 8), uint8(x), 255} }

// Warm palette: no blue, violet or cyan hues, solid fills only.
// Top is the surface splash tone, Bottom the solid water fill.
var themes = []Palette{
	{rgba(0xffd9a8), rgba(0xe8956b), rgba(0xf5d9a2), rgba(0x6b4a3a), rgba(0x5d9b53), rgba(0xa08570)},
	{rgba(0x8a5a3a), rgba(0x33251f), rgba(0xd9b98a), rgba(0x241a15), rgba(0x7a9b4d), rgba(0x6a5a48)},
	{rgba(0xe4f0c0), rgba(0xa8c97a), rgba(0xeee2bc), rgba(0x4a5230), rgba(0x4e9e6e), rgba(0x95a184)},
	{rgba(0xffe1bc), rgba(0xf5b8a0), rgba(0xffe8c8), rgba(0x8a5a48), rgba(0x6bb37a), rgba(0xc09a88)},
	{rgba(0xb36a4a), rgba(0x4a2c22), rgba(0xcaa678), rgba(0x2b1a14), rgba(0x6a8b4d), rgba(0x7a6252)},
}

type Renderer struct {
	W, H  int
	Scale int
	im    *image.RGBA
	small *image.RGBA
}

func NewRenderer(scale int) *Renderer {
	if scale < 1 {
		scale = 1
	}
	if scale > 4 {
		scale = 4
	}
	return &Renderer{320 * scale, 200 * scale, scale, image.NewRGBA(image.Rect(0, 0, 320*scale, 200*scale)), image.NewRGBA(image.Rect(0, 0, 320, 200))}
}
func (r *Renderer) rect(x, y, w, h int, c color.RGBA) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			r.small.SetRGBA(xx, yy, c)
		}
	}
}
func (r *Renderer) px(x, y int, c color.RGBA) { r.small.SetRGBA(x, y, c) }
func (r *Renderer) ellipse(x, y, w, h int, c color.RGBA) {
	for yy := -h; yy <= h; yy++ {
		for xx := -w; xx <= w; xx++ {
			if float64(xx*xx)/float64(w*w)+float64(yy*yy)/float64(h*h) <= 1 {
				r.px(x+xx, y+yy, c)
			}
		}
	}
}
func mix(a, b color.RGBA, f float64) color.RGBA {
	return color.RGBA{uint8(float64(a.R)*(1-f) + float64(b.R)*f), uint8(float64(a.G)*(1-f) + float64(b.G)*f), uint8(float64(a.B)*(1-f) + float64(b.B)*f), 255}
}
func (r *Renderer) Render(m *Model) *image.RGBA {
	p := themes[m.Theme%len(themes)]
	// Solid water fill; the surface gets one lighter splash band.
	water := p.Bottom
	if m.MusicOn && !m.Reduced {
		water = mix(water, p.Top, m.Pulse*.1)
	}
	r.rect(0, 0, 320, 181, water)
	r.rect(5, 6, 310, 2, mix(p.Top, p.Bottom, .5))
	r.rect(0, 181, 320, 19, p.Sand)
	for i := 0; i < 42; i++ {
		x, y := (i*71)%316, 184+(i*17)%14
		r.rect(x, y, 2, 1, mix(p.Sand, p.Edge, .22))
	}
	for _, x := range []int{20, 38, 278, 295} {
		for j := 0; j < 8; j++ {
			dy := j * 5
			xx := x + int(math.Sin(m.T*.8+float64(j)*.4+float64(x))*3)
			r.rect(xx, 178-dy, 3, 7, p.Plant)
			r.rect(xx-5*(j%2), 179-dy, 8, 3, mix(p.Plant, p.Top, .15))
		}
	}
	r.ellipse(55, 181, 19, 8, p.Rock)
	r.ellipse(260, 184, 24, 6, p.Rock)
	for _, b := range m.Bubbles {
		if m.Effects {
			x, y := int(b.X), int(b.Y)
			r.ellipse(x, y, int(b.R)+1, int(b.R)+1, mix(p.Top, color.RGBA{255, 255, 255, 255}, .4))
			r.ellipse(x, y, int(b.R), int(b.R), water)
			r.px(x-1, y-1, rgba(0xfffef2))
		}
	}
	for _, f := range m.Fish {
		r.fish(f, m.T, p.Edge, m.Pulse, m.Reduced)
	}
	for _, f := range m.Food {
		r.rect(int(f.X), int(f.Y), 2, 2, rgba(0x9c693f))
	}
	for _, s := range m.Sparks {
		x, y := int(s.X), int(s.Y)
		c := rgba(0xff8eac)
		r.rect(x-3, y, 3, 2, c)
		r.rect(x+1, y, 3, 2, c)
		r.rect(x-3, y+2, 7, 2, c)
		r.rect(x-1, y+4, 3, 2, c)
		r.px(x, y+6, c)
	}
	if m.MusicOn {
		for i := 0; i < 12; i++ {
			h := 2 + int(m.Energy*9*(.5+.5*math.Abs(math.Sin(m.T*3+float64(i)*.7))))
			if m.Reduced {
				h = 2 + int(m.Energy*4)
			}
			r.rect(122+i*6, 189-h, 4, h, mix(p.Plant, p.Top, .4))
		}
	}
	// chunky glass border, highlights and feet
	r.rect(0, 0, 320, 5, p.Edge)
	r.rect(0, 0, 5, 195, p.Edge)
	r.rect(315, 0, 5, 195, p.Edge)
	r.rect(0, 192, 320, 5, p.Edge)
	r.rect(5, 5, 310, 2, mix(p.Top, color.RGBA{255, 255, 255, 255}, .5))
	r.rect(9, 13, 2, 28, mix(p.Top, color.RGBA{255, 255, 255, 255}, .6))
	r.rect(13, 13, 2, 15, mix(p.Top, color.RGBA{255, 255, 255, 255}, .3))
	r.rect(16, 197, 24, 3, p.Edge)
	r.rect(280, 197, 24, 3, p.Edge)
	// Integer nearest-neighbor scaling, copy repeated rows rather than per-pixel API calls.
	for y := 0; y < 200; y++ {
		dst := r.im.Pix[(y*r.Scale)*r.im.Stride:]
		src := r.small.Pix[y*r.small.Stride:]
		for x := 0; x < 320; x++ {
			for k := 0; k < r.Scale; k++ {
				copy(dst[(x*r.Scale+k)*4:(x*r.Scale+k+1)*4], src[x*4:x*4+4])
			}
		}
		row := dst[:r.im.Stride]
		for k := 1; k < r.Scale; k++ {
			copy(r.im.Pix[(y*r.Scale+k)*r.im.Stride:], row)
		}
	}
	return r.im
}
func (r *Renderer) fish(f Fish, t float64, edge color.RGBA, pulse float64, reduced bool) {
	x, y := int(f.X), int(f.Y)
	if !reduced {
		y -= int(pulse * 3)
	}
	flip := 1
	if f.VX < 0 {
		flip = -1
	}
	col := []color.RGBA{rgba(0xffa644), rgba(0xe07856), rgba(0xffcf65), rgba(0x5d9b53), rgba(0xd5dc8d), rgba(0xff748e)}[f.Kind%6]
	w, h := 10, 6
	if f.Kind == 4 {
		w, h = 8, 8
	}
	if f.Kind == 5 {
		w, h = 12, 5
	}
	tail := int(math.Sin(t*8+f.Phase) * 2)
	// Fan-shaped tail touches the body; its tip flicks as the fish swims.
	for j := -5; j <= 5; j++ {
		extent := 6 - int(math.Abs(float64(j))*.65)
		for k := 0; k < extent; k++ {
			xx := x - flip*(w+4-k) + tail
			r.px(xx, y+j, edge)
			if j > -5 && j < 5 && k > 0 {
				r.px(xx, y+j, col)
			}
		}
	}
	r.ellipse(x, y, w+1, h+1, edge)
	r.ellipse(x, y, w, h, col)
	if f.Kind == 0 {
		for _, xx := range []int{-5, 2} {
			r.rect(x+xx, y-h+1, 3, h*2-1, rgba(0xfff8e4))
		}
	}
	if f.Kind == 1 {
		r.rect(x-4, y-3, 9, 2, rgba(0x8a4a2e))
		r.rect(x-1, y+1, 7, 2, rgba(0x8a4a2e))
	}
	if f.Kind == 2 || f.Kind == 3 {
		r.rect(x-4, y-h-3, 6, 3, col)
	}
	if f.Kind == 4 {
		for _, dx := range []int{-4, 1, 5} {
			r.px(x+dx, y-2, edge)
			r.px(x+dx-1, y+3, edge)
		}
	}
	r.rect(x+flip*4-1, y-3, 3, 3, rgba(0xffffee))
	r.rect(x+flip*5-1, y-2, 2, 2, edge)
	r.px(x+flip*(w-1), y+2, edge)
	r.rect(x-2, y+2, 3, 2, mix(col, edge, .18))
	if f.Fed > 0 {
		r.px(x+flip*7, y+3, rgba(0xff92ae))
	}
}

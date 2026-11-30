package aquarium

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"io"
	"sort"
)

func WriteGIF(w io.Writer, frames []*image.RGBA, delayCS int) error {
	counts := map[uint16]int{}
	for _, f := range frames {
		for i := 0; i+3 < len(f.Pix); i += 4 {
			k := uint16(f.Pix[i]>>4)<<8 | uint16(f.Pix[i+1]>>4)<<4 | uint16(f.Pix[i+2]>>4)
			counts[k]++
		}
	}
	keys := make([]uint16, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return counts[keys[i]] > counts[keys[j]] })
	if len(keys) > 255 {
		keys = keys[:255]
	}
	pal := color.Palette{}
	for _, k := range keys {
		pal = append(pal, color.RGBA{uint8(k>>8&15)*17 + 0, uint8(k>>4&15) * 17, uint8(k&15) * 17, 255})
	}
	g := &gif.GIF{LoopCount: 0}
	for _, f := range frames {
		p := image.NewPaletted(f.Bounds(), pal)
		draw.Draw(p, p.Bounds(), f, image.Point{}, draw.Src)
		g.Image = append(g.Image, p)
		g.Delay = append(g.Delay, delayCS)
	}
	return gif.EncodeAll(w, g)
}

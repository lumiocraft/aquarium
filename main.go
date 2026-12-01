// Lumio Aquarium, a tiny original pixel fish tank for Windows.
package main

import (
	"flag"
	"fmt"
	"github.com/lumiocraft/lumio-aquarium/internal/aquarium"
	"github.com/lumiocraft/lumio-aquarium/internal/beat"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
)

var version = "1.0.1"

func main() {
	gif := flag.String("export-gif", "", "export demo GIF")
	sheet := flag.String("export-sheet", "", "export all theme previews")
	scale := flag.Int("scale", 0, "pixel scale, 1-4")
	self := flag.Bool("selftest", false, "short automatic window test")
	ver := flag.Bool("version", false, "print version")
	flag.Parse()
	switch {
	case *ver:
		fmt.Println("Lumio Aquarium", version)
	case *gif != "":
		m := aquarium.New(4, 10)
		m.MusicOn = true
		det := beat.New()
		r := aquarium.NewRenderer(2)
		var frames []*image.RGBA
		for i := 0; i < 120; i++ {
			if i == 20 || i == 70 {
				m.Feed(100 + float64(i))
			}
			for j := 0; j < 2; j++ {
				ph := math.Mod(m.T, .5)
				m.React(.025, det.Feed(.1+.7*math.Exp(-ph/.075), .025))
				m.Update(.025)
			}
			src := r.Render(m)
			fr := image.NewRGBA(src.Bounds())
			draw.Draw(fr, fr.Bounds(), src, image.Point{}, draw.Src)
			frames = append(frames, fr)
		}
		f, e := os.Create(*gif)
		check(e)
		defer f.Close()
		check(aquarium.WriteGIF(f, frames, 5))
	case *sheet != "":
		r := aquarium.NewRenderer(2)
		im := image.NewRGBA(image.Rect(0, 0, 1280, 1200))
		draw.Draw(im, im.Bounds(), &image.Uniform{color.RGBA{245, 241, 232, 255}}, image.Point{}, draw.Src)
		for i := 0; i < 5; i++ {
			m := aquarium.New(int64(i+1), 10)
			m.Theme = i
			m.MusicOn = true
			det := beat.New()
			for j := 0; j < 100; j++ {
				ph := math.Mod(m.T, .5)
				m.React(.05, det.Feed(.1+.7*math.Exp(-ph/.075), .05))
				m.Update(.05)
			}
			pt := image.Pt((i%2)*640, (i/2)*400)
			draw.Draw(im, image.Rect(pt.X, pt.Y, pt.X+640, pt.Y+400), r.Render(m), image.Point{}, draw.Src)
		}
		f, e := os.Create(*sheet)
		check(e)
		defer f.Close()
		check(png.Encode(f, im))
	default:
		check(run(*scale, *self))
	}
}
func check(e error) {
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}

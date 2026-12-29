//go:build !dot

package display

import (
	"image"

	"github.com/HuskerMinion/techo5/echod/internal/feature/video"
	"github.com/HuskerMinion/techo5/echod/internal/hardware/gpu"
)

// An add-on's video in its own page (addonapi.BlockVideo): the page is drawn on the canvas as ever, but
// for its video slot, which is left clear, and the GPU draws each of the hardware decoder's frames where
// the slot is and blends the whole canvas over it. So the page's own slots after the video's are over the
// picture, its buttons take their taps, and nothing is drawn on the cores for a frame.

// placed is where frame fr goes on the canvas: where the player put it, or, in an add-on's page, as large
// as the slot takes it with its shape kept.
func (p *videoPainter) placed(fr *video.Frame) gpu.MM21 {
	m := *fr.NV12
	if !p.window.Empty() {
		m.Dst = fitInside(m.Dst.Size(), p.window)
	}
	return m
}

// fitInside is the largest rectangle of size's shape in box, in its middle.
func fitInside(size image.Point, box image.Rectangle) image.Rectangle {
	if size.X <= 0 || size.Y <= 0 {
		return box
	}
	w, h := box.Dx(), (box.Dx()*size.Y+size.X/2)/size.X
	if h > box.Dy() {
		w, h = (box.Dy()*size.X+size.Y/2)/size.Y, box.Dy()
	}
	// A slot rounded to whole pixels is a pixel off the picture's shape: filled rather than edged in black.
	if box.Dx()-w <= 2 {
		w = box.Dx()
	}
	if box.Dy()-h <= 2 {
		h = box.Dy()
	}
	w, h = max(w, 1), max(h, 1)
	x, y := box.Min.X+(box.Dx()-w)/2, box.Min.Y+(box.Dy()-h)/2
	return image.Rect(x, y, x+w, y+h)
}

// drawVideoSlot draws a video slot at r: clear while the picture goes under the canvas, else black.
func (p *paint) drawVideoSlot(r image.Rectangle) {
	r = r.Intersect(p.dst.Rect)
	a := byte(255)
	if p.videoThrough {
		a = 0
		p.videoAt = r
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		row := p.dst.Pix[p.dst.PixOffset(r.Min.X, y) : p.dst.PixOffset(r.Max.X-1, y)+4]
		for i := 0; i < len(row); i += 4 {
			row[i], row[i+1], row[i+2], row[i+3] = 0, 0, 0, a
		}
	}
}

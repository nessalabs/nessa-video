package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"

	"golang.org/x/image/draw"
)

// Build one page at a time so reviewing a long timeline never allocates
// a full-resolution mosaic. Shots follow the command's output order.
type reviewSheet struct {
	page    *image.RGBA
	w, h, n int
}

func (s *reviewSheet) add(img image.Image) {
	if s.page == nil {
		b := img.Bounds()
		longest := max(b.Dx(), b.Dy(), 448)
		s.w = max(1, b.Dx()*448/longest)
		s.h = max(1, b.Dy()*448/longest)
		s.page = image.NewRGBA(image.Rect(0, 0, s.w*2+4, s.h*2+4))
	}
	x, y := (s.n%2)*(s.w+4), (s.n/2)*(s.h+4)
	b := img.Bounds()
	w, h := s.w, s.h
	if b.Dx()*h > b.Dy()*w {
		h = max(1, w*b.Dy()/b.Dx())
	} else {
		w = max(1, h*b.Dx()/b.Dy())
	}
	x += (s.w - w) / 2
	y += (s.h - h) / 2
	draw.ApproxBiLinear.Scale(s.page, image.Rect(x, y, x+w, y+h), img, b, draw.Src, nil)
	s.n++
}

func (s *reviewSheet) flush(data *reviewData, files map[string][]byte) error {
	if s.n == 0 {
		return nil
	}
	bounds := s.page.Bounds()
	if s.n <= 2 {
		bounds.Max.Y = s.h
	}
	if s.n == 1 {
		bounds.Max.X = s.w
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, s.page.SubImage(bounds)); err != nil {
		return err
	}
	name := "sheet.png"
	if len(data.Sheets) > 0 {
		name = fmt.Sprintf("sheet-%03d.png", len(data.Sheets)+1)
	}
	files[name] = buf.Bytes()
	data.Sheets = append(data.Sheets, name)
	*s = reviewSheet{}
	return nil
}

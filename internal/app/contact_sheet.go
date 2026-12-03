package app

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"

	"github.com/nessalabs/nessa-video/internal/render"
	"github.com/nessalabs/nessa-video/internal/stage"
)

// ContactSheet draws genuine preview frames in timeline order, each with its
// video timestamp and frame index. first and last are inclusive export indices.
func (i *Inspector) ContactSheet(raster render.Rasterizer, first, last, stride, width int, overlay func(tile *image.RGBA, seconds float64) error) (*image.RGBA, error) {
	if raster == nil || first < 0 || last >= i.FrameCount || first > last || stride <= 0 {
		return nil, fmt.Errorf("invalid frame range for contact sheet")
	}
	if width < 32 || width > 1024 {
		return nil, fmt.Errorf("thumbnail width must be between 32 and 1024 pixels")
	}
	const gutter = 6
	const captionHeight = 20
	const maxPixels = 16 * 1024 * 1024 // 64 MiB for the final RGBA sheet
	height := max(1, int(math.Round(float64(width)*float64(i.Height)/float64(i.Width))))
	count := 1 + (last-first)/stride
	if height > maxPixels/width || count > maxPixels/(width*(height+captionHeight)) {
		return nil, fmt.Errorf("contact sheet exceeds 16 megapixels; increase the sample stride or reduce the thumbnail width")
	}
	cols := int(math.Ceil(math.Sqrt(float64(count))))
	rows := (count + cols - 1) / cols
	w, h := gutter+cols*(width+gutter), gutter+rows*(height+captionHeight+gutter)
	if w > maxPixels/h {
		return nil, fmt.Errorf("contact sheet exceeds 16 megapixels; increase the sample stride or reduce the thumbnail width")
	}

	st := &stage.Stage{Tokens: i.stage.Tokens, Measure: i.stage.Measure, W: width, H: height}
	lays := i.layouts
	if int64(width)*int64(i.Height) != int64(height)*int64(i.Width) {
		// A rounded preview height changes design-space width by a fraction;
		// recompute once so a tightly wrapped label matches the preview stage.
		lays = st.Layouts(i.plan)
	}
	bg := color.NRGBA{R: 26, G: 31, B: 35, A: 255}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(out, out.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)
	tile := image.NewRGBA(image.Rect(0, 0, width, height))
	caption := image.NewRGBA(image.Rect(0, 0, width, captionHeight))
	for cell := 0; cell < count; cell++ {
		frame := first + cell*stride
		seconds := float64(frame) / float64(i.FPS)
		sp, lt := i.plan.At(seconds)
		if err := raster.Rasterize(st.Frame(sp.Scene, lays[sp.Scene], sp.At(lt)), tile); err != nil {
			return nil, err
		}
		if overlay != nil {
			if err := overlay(tile, seconds); err != nil {
				return nil, err
			}
		}
		x, y := gutter+(cell%cols)*(width+gutter), gutter+(cell/cols)*(height+captionHeight+gutter)
		draw.Draw(out, tile.Bounds().Add(image.Pt(x, y)), tile, image.Point{}, draw.Src)

		label := fmt.Sprintf("%.2fs  f%d", seconds, frame)
		withScene := label + "  " + sp.Scene.Name
		if st.Measure.Measure(withScene, "mono", 11) <= float64(width-4) {
			label = withScene
		}
		line := render.Op{Kind: render.TextOp, M: render.Identity(), X: 2, Y: 14, Size: 11, Font: "mono", Color: color.NRGBA{R: 224, G: 230, B: 231, A: 255}, Text: label}
		if err := raster.Rasterize(&render.List{W: width, H: captionHeight, BG: bg, Ops: []render.Op{line}}, caption); err != nil {
			return nil, err
		}
		draw.Draw(out, caption.Bounds().Add(image.Pt(x, y+height)), caption, image.Point{}, draw.Src)
	}
	return out, nil
}

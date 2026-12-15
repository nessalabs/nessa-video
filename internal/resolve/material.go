package resolve

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"strconv"
	"strings"

	"github.com/nessalabs/nessa-video/scene3d"
)

const lightingKeys = "sun-color sun-power ambient-color ambient-power exposure"
const materialKeys = "metallic roughness emission repeat albedo"

var white = color.RGBA{255, 255, 255, 255}

func (p worldProps) hasAny(keys string) bool {
	for _, prop := range p.Props {
		if strings.Contains(" "+keys+" ", " "+prop.Key+" ") {
			return true
		}
	}
	return false
}

func (p worldProps) applyMaterial(o *scene3d.Object) {
	if p.hasAny("metallic roughness emission repeat") {
		m := scene3d.DefaultMaterial()
		m.Metallic = p.number("metallic", -1, 0, 1)
		m.Roughness = p.number("roughness", -1, 0, 1)
		m.Emission = p.number("emission", 0, 0, 1e6)
		if s, ok := p.Prop("repeat"); ok {
			x, y, found := strings.Cut(s, ",")
			u, e1 := strconv.ParseFloat(strings.TrimSpace(x), 64)
			v, e2 := strconv.ParseFloat(strings.TrimSpace(y), 64)
			if !found || e1 != nil || e2 != nil || !(u >= .001 && u <= 1e6 && v >= .001 && v <= 1e6) {
				p.bad("repeat", "use two positive texture repeat counts from 0.001 to 1000000, e.g. 2,3")
			} else {
				m.Repeat = [2]float64{u, v}
			}
		}
		o.Material = m
	}
	name, ok := p.Prop("albedo")
	if !ok {
		return
	}
	if _, conflict := p.Prop("texture"); conflict {
		p.bad("albedo", "choose either albedo or texture")
		return
	}
	if strings.TrimSpace(name) == "" || p.r.opt.ReadFile == nil {
		p.bad("albedo", "provide a readable PNG or JPEG path relative to the script")
		return
	}
	img, err := p.r.albedo(p.r.assetPath(p.Node, name))
	if err != nil {
		p.bad("albedo", err.Error())
		return
	}
	o.BaseColorTexture = img
	o.WrapS, o.WrapT = scene3d.WrapRepeat, scene3d.WrapRepeat
	if _, tinted := p.Prop("color"); !tinted {
		o.Color = white
	}
}

func (r *resolver) albedo(path string) (*image.NRGBA, error) {
	if img := r.albedos[path]; img != nil {
		return img, nil
	}
	data, err := r.opt.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) > 32<<20 {
		return nil, fmt.Errorf("use an image of at most 32 MiB")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "png" && format != "jpeg") {
		return nil, fmt.Errorf("use a PNG or JPEG image")
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 8192 || cfg.Height > 8192 || cfg.Width*cfg.Height > 1<<24 {
		return nil, fmt.Errorf("limit textures to 8192 pixels per side and 16777216 pixels total")
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	img, ok := src.(*image.NRGBA)
	if !ok {
		img = image.NewNRGBA(src.Bounds())
		draw.Draw(img, img.Bounds(), src, src.Bounds().Min, draw.Src)
	}
	if r.albedos == nil {
		r.albedos = make(map[string]*image.NRGBA)
	}
	r.albedos[path] = img
	return img, nil
}

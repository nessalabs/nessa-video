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
const openPBRKeys = "base-color base-metalness specular-roughness"
const materialKeys = "metallic roughness emission repeat albedo profile " + openPBRKeys

var white = color.RGBA{255, 255, 255, 255}

func (p worldProps) hasAny(keys string) bool {
	for _, prop := range p.Props {
		if strings.Contains(" "+keys+" ", " "+prop.Key+" ") {
			return true
		}
	}
	return false
}

func (p worldProps) openPBR(o *scene3d.Object) {
	for _, key := range []string{"color", "metallic", "roughness", "emission", "surface", "texture"} {
		p.bad(key, "profile=openpbr accepts base-color, base-metalness, specular-roughness, albedo and repeat")
	}
	m, tint := scene3d.OpenPBRDefaults()
	m.Metallic = p.number("base-metalness", m.Metallic, 0, 1)
	m.Roughness = p.number("specular-roughness", m.Roughness, 0, 1)
	if s, ok := p.Prop("base-color"); ok {
		var valid bool
		tint, valid = linearTint(s)
		if !valid {
			p.bad("base-color", "use three linear RGB components from 0 to 1, e.g. 0.8,0.8,0.8")
		}
	}
	o.Material, o.Color = m, tint
}

func linearTint(s string) (color.RGBA, bool) {
	channels := strings.SplitN(s, ",", 4)
	if len(channels) != 3 {
		return color.RGBA{}, false
	}
	var rgb [3]float64
	for i, c := range channels {
		x, err := strconv.ParseFloat(strings.TrimSpace(c), 64)
		if err != nil || !(x >= 0 && x <= 1) {
			return color.RGBA{}, false
		}
		rgb[i] = x
	}
	return scene3d.EncodeLinearRGB(rgb[0], rgb[1], rgb[2]), true
}

func (p worldProps) applyMaterial(o *scene3d.Object) {
	profile, explicit := p.Prop("profile")
	if explicit && profile != "openpbr" {
		p.bad("profile", "use profile=openpbr")
		return
	}
	if explicit {
		p.openPBR(o)
	} else {
		if p.hasAny(openPBRKeys) {
			for _, key := range strings.Fields(openPBRKeys) {
				p.bad(key, "set profile=openpbr to use this field")
			}
		}
		if p.hasAny("metallic roughness emission repeat") {
			m := scene3d.DefaultMaterial()
			m.Metallic = p.number("metallic", -1, 0, 1)
			m.Roughness = p.number("roughness", -1, 0, 1)
			m.Emission = p.number("emission", 0, 0, 1e6)
			o.Material = m
		}
	}
	if m := o.Material; m != nil {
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
	if !p.hasAny("color base-color") {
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

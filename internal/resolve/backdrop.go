package resolve

import (
	"fmt"
	"image"

	"github.com/nessalabs/nessa-video/scene3d"
)

func (p worldProps) backdrop(name string) *image.NRGBA {
	r := p.r
	if name == "" || r.opt.ReadFile == nil {
		p.bad("backdrop", "give a JPEG or PNG file relative to the script")
		return nil
	}
	path := r.assetPath(p.Node, name)
	if img, ok := r.backdrops[path]; ok {
		return img
	}
	data, err := r.opt.ReadFile(path)
	if err != nil {
		p.bad("backdrop", fmt.Sprintf("cannot read %s: %v", path, err))
		return nil
	}
	img, err := scene3d.DecodeBackdrop(data)
	if err != nil {
		p.bad("backdrop", fmt.Sprintf("use an equirectangular JPEG or PNG: %v", err))
		return nil
	}
	if r.backdrops == nil {
		r.backdrops = map[string]*image.NRGBA{}
	}
	r.backdrops[path] = img
	return img
}

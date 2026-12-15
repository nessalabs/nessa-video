package scene3d

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"math"

	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/ext/texturetransform"
	"github.com/qmuntal/gltf/modeler"
)

type gltfUV struct {
	set           int
	offset, scale [2]float64
	sin, cos      float64
}

func (t gltfUV) apply(v [2]float32) (u, w float64) {
	x, y := float64(v[0])*t.scale[0], float64(v[1])*t.scale[1]
	return t.offset[0] + t.cos*x - t.sin*y, t.offset[1] + t.sin*x + t.cos*y
}

func (l *gltfLoader) material(index *int) (ModelPart, gltfUV, error) {
	p := ModelPart{Color: color.RGBA{255, 255, 255, 255}}
	uv := gltfUV{scale: [2]float64{1, 1}, cos: 1}
	if index == nil {
		return p, uv, nil
	}
	m, err := gltfItem(l.doc.Materials, *index, "material")
	if err != nil {
		return p, uv, err
	}
	if m.AlphaMode != gltf.AlphaOpaque {
		return p, uv, fmt.Errorf("material %d uses unsupported alpha mode %s; use an opaque material", *index, m.AlphaMode)
	}
	pbr := m.PBRMetallicRoughness
	if pbr == nil {
		pbr = &gltf.PBRMetallicRoughness{}
	}
	mat := DefaultMaterial()
	p.Material = mat
	mat.Metallic, mat.Roughness = pbr.MetallicFactorOrDefault(), pbr.RoughnessFactorOrDefault()
	if mat.Metallic < 0 || mat.Metallic > 1 || mat.Roughness < 0 || mat.Roughness > 1 {
		return p, uv, fmt.Errorf("metallic and roughness factors must be in [0,1]")
	}
	f := pbr.BaseColorFactorOrDefault()
	for _, v := range f {
		if !(v >= 0 && v <= 1) {
			return p, uv, fmt.Errorf("base color factor must be in [0,1]")
		}
	}
	// glTF factors are linear; Reel's diffuse material palette is encoded.
	srgb := func(v float64) uint8 {
		if v <= .0031308 {
			return uint8(math.Round(255 * 12.92 * v))
		}
		return uint8(math.Round(255 * (1.055*math.Pow(v, 1/2.4) - .055)))
	}
	p.Color = color.RGBA{srgb(f[0]), srgb(f[1]), srgb(f[2]), 255}
	// Mesh vertices carry one UV pair. Each sampler can still wrap independently.
	hasUV := false
	load := func(info *gltf.TextureInfo, dst *MaterialMap) error {
		if info == nil {
			return nil
		}
		tex, mapping, err := l.texture(info)
		if err != nil {
			return err
		}
		if hasUV && uv != mapping {
			return fmt.Errorf("material textures must share a TEXCOORD set and texture transform")
		}
		hasUV, uv = true, mapping
		if dst == nil {
			p.BaseColorTexture, p.WrapS, p.WrapT = tex.BaseColorTexture, tex.WrapS, tex.WrapT
			p.MinNearest, p.MagNearest = tex.MinNearest, tex.MagNearest
		} else {
			*dst = MaterialMap{tex.BaseColorTexture, tex.WrapS, tex.WrapT}
		}
		return nil
	}
	if err := load(pbr.BaseColorTexture, nil); err != nil {
		return p, uv, err
	}
	if err := load(pbr.MetallicRoughnessTexture, &mat.MetallicRoughnessMap); err != nil {
		return p, uv, err
	}
	if n := m.NormalTexture; n != nil {
		mat.NormalScale = n.ScaleOrDefault()
		if n.Index == nil || !representable(mat.NormalScale) {
			return p, uv, fmt.Errorf("invalid normal texture index or scale")
		}
		if err := load(&gltf.TextureInfo{Index: *n.Index, TexCoord: n.TexCoord, Extensions: n.Extensions}, &mat.NormalMap); err != nil {
			return p, uv, err
		}
	}
	if o := m.OcclusionTexture; o != nil {
		mat.OcclusionStrength = o.StrengthOrDefault()
		if o.Index == nil || mat.OcclusionStrength < 0 || mat.OcclusionStrength > 1 {
			return p, uv, fmt.Errorf("invalid occlusion texture index or strength")
		}
		if err := load(&gltf.TextureInfo{Index: *o.Index, TexCoord: o.TexCoord, Extensions: o.Extensions}, &mat.OcclusionMap); err != nil {
			return p, uv, err
		}
	}
	return p, uv, nil
}

func (l *gltfLoader) texture(info *gltf.TextureInfo) (ModelPart, gltfUV, error) {
	var p ModelPart
	uv := gltfUV{scale: [2]float64{1, 1}, cos: 1}
	uv.set = info.TexCoord
	if tx, ok := info.Extensions[texturetransform.ExtensionName].(*texturetransform.TextureTransform); ok {
		uv.offset, uv.scale = tx.Offset, tx.Scale
		uv.sin, uv.cos = math.Sincos(tx.Rotation)
		if tx.TexCoord != nil {
			uv.set = *tx.TexCoord
		}
	}
	tex, err := gltfItem(l.doc.Textures, info.Index, "texture")
	if err != nil {
		return p, uv, err
	}
	if tex.Source == nil {
		return p, uv, fmt.Errorf("texture %d needs an image source", info.Index)
	}
	if tex.Sampler != nil {
		s, err := gltfItem(l.doc.Samplers, *tex.Sampler, "sampler")
		if err != nil {
			return p, uv, err
		}
		wrap := func(mode gltf.WrappingMode) TextureWrap {
			switch mode {
			case gltf.WrapClampToEdge:
				return WrapClamp
			case gltf.WrapMirroredRepeat:
				return WrapMirror
			default:
				return WrapRepeat
			}
		}
		p.WrapS, p.WrapT = wrap(s.WrapS), wrap(s.WrapT)
		p.MagNearest = s.MagFilter == gltf.MagNearest
		switch s.MinFilter {
		case gltf.MinNearest, gltf.MinNearestMipMapNearest, gltf.MinNearestMipMapLinear:
			p.MinNearest = true
		}
	}
	p.BaseColorTexture, err = l.image(*tex.Source)
	return p, uv, err
}

func (l *gltfLoader) image(index int) (*image.NRGBA, error) {
	if im := l.images[index]; im != nil {
		return im, nil
	}
	source, err := gltfItem(l.doc.Images, index, "image")
	if err != nil {
		return nil, err
	}
	var data []byte
	if source.BufferView != nil {
		if source.URI != "" {
			return nil, fmt.Errorf("image %d has both URI and buffer view", index)
		}
		view, err := gltfItem(l.doc.BufferViews, *source.BufferView, "image buffer view")
		if err != nil {
			return nil, err
		}
		data, err = modeler.ReadBufferView(l.doc, view)
		if err != nil {
			return nil, err
		}
	} else {
		data, err = gltfResource(source.URI, l.read)
		if err != nil {
			return nil, fmt.Errorf("image %d: %w", index, err)
		}
	}
	im, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("image %d: %w", index, err)
	}
	nrgba, ok := im.(*image.NRGBA)
	if !ok {
		nrgba = image.NewNRGBA(im.Bounds())
		draw.Draw(nrgba, nrgba.Bounds(), im, im.Bounds().Min, draw.Src)
	}
	l.images[index] = nrgba
	return nrgba, nil
}

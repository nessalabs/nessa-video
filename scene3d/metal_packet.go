//go:build darwin && cgo

package scene3d

import (
	"fmt"
	"image"
	"math"
	"slices"
)

// MetalPacket holds one static scene and camera samples in playback order.
// Set Width, Height and FPS before the first AddShot. Loaded packets are complete.
type MetalPacket struct {
	Vertices           []float32 // position, normal, UV
	Indices            []uint32  // absolute vertex indices
	Instances          []float32 // affine and normal matrices (three float4 rows each), RGB, surface, material, UV sampling
	Batches            []uint32  // first index, index count, first instance, instance count
	Frames             [][96]float32
	Images             []*image.NRGBA
	Width, Height, FPS int
	geometry           *World
}

func validateMetalWorld(w *World) error {
	if err := w.validate(); err != nil {
		return err
	}
	if w.Style != Clay {
		return fmt.Errorf("Metal requires world style=clay")
	}
	for i := range w.Objects {
		o := &w.Objects[i]
		if o.Trail != 0 || o.swing != nil || o.Spin != (Vec{}) || o.Bounce != 0 {
			return fmt.Errorf("Metal requires static objects (object %d)", i)
		}
		for q := o.placement; q != nil; q = q.inner {
			if len(q.keys) != 0 {
				return fmt.Errorf("Metal does not support animated placement on object %d", i)
			}
		}
	}
	return nil
}

// Independently resolved shots can construct distinct copies of the same mesh.
// Canonicalize each equal pair once, keeping pose comparison in sameMetalGeometry.
func matchesPacketGeometry(a, b *World) bool {
	if len(a.Objects) != len(b.Objects) {
		return false
	}
	var seen map[[2]*Mesh]bool
	copyWorld := *b
	for i, o := range b.Objects {
		m, n := a.Objects[i].Mesh, o.Mesh
		if m == n {
			continue
		}
		if seen == nil {
			seen = make(map[[2]*Mesh]bool)
			copyWorld.Objects = slices.Clone(b.Objects)
		}
		key := [2]*Mesh{m, n}
		if !seen[key] {
			if !slices.Equal(m.faces, n.faces) || !slices.Equal(m.vertices, n.vertices) {
				return false
			}
			seen[key] = true
		}
		copyWorld.Objects[i].Mesh = m
	}
	return sameMetalGeometry(a, &copyWorld)
}

func (p *MetalPacket) validFormat() bool {
	return p.Width > 0 && p.Width <= 16384 && p.Height > 0 && p.Height <= 16384 && p.FPS > 0 && p.FPS <= math.MaxInt32
}

// AddShot starts each camera at its own local time zero.
func (p *MetalPacket) AddShot(w *World, frames int) error {
	if !p.validFormat() || frames <= 0 || frames > maxPacketBytes/384-len(p.Frames) {
		return fmt.Errorf("invalid Metal packet dimensions, FPS or frame count")
	}
	if p.geometry == nil {
		if len(p.Frames) != 0 {
			return fmt.Errorf("cannot extend a cached Metal packet")
		}
		if err := p.buildWorld(w); err != nil {
			return err
		}
	} else if err := validateMetalWorld(w); err != nil {
		return err
	} else if !matchesPacketGeometry(p.geometry, w) {
		return fmt.Errorf("Metal shots must share the same static geometry and materials")
	}
	if p.payloadBytes()+384*frames > maxPacketBytes {
		return fmt.Errorf("Metal packet exceeds %d bytes", maxPacketBytes)
	}
	p.Frames = slices.Grow(p.Frames, frames)
	for i := range frames {
		t := w.PoseTime(float64(i) / float64(p.FPS))
		p.Frames = append(p.Frames, metalUniforms(w, p.Width, p.Height, t))
	}
	return nil
}

const maxMetalImages = 64
const instanceFloats = 44

func (p *MetalPacket) InstanceCount() int { return len(p.Instances) / instanceFloats }

func (p *MetalPacket) buildWorld(w *World) error {
	if err := validateMetalWorld(w); err != nil {
		return err
	}
	layers := make(map[*image.NRGBA]int)
	var images []*image.NRGBA
	groups := make(map[*Mesh][]int)
	var order []*Mesh
	nv, ni := 0, 0
	for i, o := range w.Objects {
		maps := [4]*image.NRGBA{o.BaseColorTexture}
		if m := o.Material; m != nil {
			maps[1], maps[2], maps[3] = m.MetallicRoughnessMap.Image, m.NormalMap.Image, m.OcclusionMap.Image
		}
		for _, img := range maps {
			if img == nil {
				continue
			}
			if _, ok := layers[img]; !ok {
				if len(images) == maxMetalImages {
					return fmt.Errorf("Metal supports at most %d image textures", maxMetalImages)
				}
				layers[img] = len(images)
				images = append(images, img)
			}
		}
		m := o.Mesh
		if groups[m] == nil {
			if len(m.vertices) == 0 || len(m.faces) == 0 {
				return fmt.Errorf("empty Metal mesh on object %d", i)
			}
			order = append(order, m)
			nv += len(m.vertices)
			ni += 3 * len(m.faces)
		}
		groups[m] = append(groups[m], i)
	}
	if ni == 0 || (8*nv+ni+instanceFloats*len(w.Objects)+4*len(order))*4 > maxPacketBytes {
		return fmt.Errorf("empty or oversized Metal geometry")
	}
	p.Vertices = make([]float32, 0, 8*nv)
	p.Indices = make([]uint32, 0, ni)
	p.Instances = make([]float32, 0, instanceFloats*len(w.Objects))
	p.Batches = make([]uint32, 0, 4*len(order))
	for _, m := range order {
		base := uint32(len(p.Vertices) / 8)
		p.Batches = append(p.Batches, uint32(len(p.Indices)), uint32(3*len(m.faces)), uint32(p.InstanceCount()), uint32(len(groups[m])))
		for _, v := range m.vertices {
			a, n := v.Position, v.Normal
			p.Vertices = append(p.Vertices, float32(a.X), float32(a.Y), float32(a.Z), float32(n.X), float32(n.Y), float32(n.Z), float32(v.U), float32(v.V))
		}
		for _, f := range m.faces {
			p.Indices = append(p.Indices, base+uint32(f[0]), base+uint32(f[1]), base+uint32(f[2]))
		}
		for _, i := range groups[m] {
			o := &w.Objects[i]
			at, b := o.pose(0, 0)
			s, c := o.Scale, o.Color
			p.appendRows(b.x.mul(s.X), b.y.mul(s.Y), b.z.mul(s.Z), at)
			// Rotation and reflection are orthogonal, so only the scales invert.
			p.appendRows(b.x.mul(1/s.X), b.y.mul(1/s.Y), b.z.mul(1/s.Z), Vec{})
			surface := float32(o.Surface)
			if o.Material != nil && o.Material.OpenPBR {
				surface = -1 - surface
			}
			p.Instances = append(p.Instances, float32(c.R)/255, float32(c.G)/255, float32(c.B)/255, surface)
			texture := -1
			switch {
			case o.BaseColorTexture != nil:
				texture = layers[o.BaseColorTexture]
			case o.Texture == Checker:
				texture = -2
			case o.Texture == Stripes:
				texture = -3
			}
			mat := o.Material
			if mat == nil {
				mat = DefaultMaterial()
			}
			p.Instances = append(p.Instances,
				float32(mat.Metallic), float32(mat.Roughness), float32(mat.Emission), float32(texture),
				float32(mat.Repeat[0]), float32(mat.Repeat[1]), float32(o.WrapS), float32(o.WrapT))
			// Store one-based layer IDs so an absent map is always zero.
			maps := [...]MaterialMap{mat.MetallicRoughnessMap, mat.NormalMap, mat.OcclusionMap}
			for _, tex := range maps {
				var layer int
				if tex.Image != nil {
					layer = layers[tex.Image] + 1
				}
				p.Instances = append(p.Instances, float32(layer))
			}
			p.Instances = append(p.Instances, float32(mat.NormalScale))
			for _, tex := range maps {
				p.Instances = append(p.Instances, float32(tex.WrapS+4*tex.WrapT))
			}
			p.Instances = append(p.Instances, float32(mat.OcclusionStrength))
		}
	}
	p.Images = images
	p.geometry = &World{Objects: slices.Clone(w.Objects)}
	for i, o := range p.geometry.Objects {
		if o.Material != nil {
			mat := *o.Material
			p.geometry.Objects[i].Material = &mat
		}
	}
	return p.validateGeometry()
}

func (p *MetalPacket) appendRows(x, y, z, t Vec) {
	p.Instances = append(p.Instances,
		float32(x.X), float32(y.X), float32(z.X), float32(t.X),
		float32(x.Y), float32(y.Y), float32(z.Y), float32(t.Y),
		float32(x.Z), float32(y.Z), float32(z.Z), float32(t.Z))
}

//go:build darwin && cgo

package scene3d

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"os"
	"path/filepath"
	"sync"
	"unsafe"
)

const (
	maxPacketBytes = 1 << 30
	packetMagic    = 0x33504d52 // RMP3
)

func (p *MetalPacket) payloadBytes() int {
	return 4 * (len(p.Vertices) + len(p.Indices) + len(p.Instances) + len(p.Batches) + 96*len(p.Frames))
}

// Validate checks the complete draw ranges before passing buffers to Metal.
func (p *MetalPacket) Validate() error {
	if p == nil || !p.validFormat() || len(p.Frames) == 0 {
		return fmt.Errorf("invalid Metal frame format")
	}
	for i := range p.Frames {
		if !finiteMetalValues(p.Frames[i][:]) {
			return fmt.Errorf("nonfinite Metal frame %d", i)
		}
	}
	return p.validateGeometry()
}

func (p *MetalPacket) validateGeometry() error {
	if len(p.Batches) == 0 ||
		len(p.Vertices)%8 != 0 || len(p.Batches)%4 != 0 || len(p.Instances)%instanceFloats != 0 ||
		p.payloadBytes() > maxPacketBytes {
		return fmt.Errorf("invalid Metal packet layout")
	}
	for _, index := range p.Indices {
		if int(index) >= len(p.Vertices)/8 {
			return fmt.Errorf("Metal vertex index out of bounds")
		}
	}
	first, base := 0, 0
	for i := 0; i < len(p.Batches); i += 4 {
		b := p.Batches[i : i+4]
		if int(b[0]) != first || b[1] == 0 || b[1]%3 != 0 || int(b[2]) != base || b[3] == 0 {
			return fmt.Errorf("invalid Metal draw batch %d", i/4)
		}
		first += int(b[1])
		base += int(b[3])
	}
	if first != len(p.Indices) || base != p.InstanceCount() {
		return fmt.Errorf("Metal draw ranges do not match buffers")
	}
	if !finiteMetalValues(p.Vertices) || !finiteMetalValues(p.Instances) {
		return fmt.Errorf("nonfinite Metal geometry")
	}
	if len(p.Images) > maxMetalImages {
		return fmt.Errorf("too many Metal image textures")
	}
	for i, img := range p.Images {
		if img == nil || img.Rect.Empty() {
			return fmt.Errorf("invalid Metal image %d", i)
		}
		width, height := img.Rect.Dx(), img.Rect.Dy()
		if width <= 0 || height <= 0 || width > len(img.Pix)/4 || img.Stride < 4*width || height-1 > (len(img.Pix)-4*width)/img.Stride {
			return fmt.Errorf("invalid Metal image %d storage", i)
		}
	}
	for i := 31; i < len(p.Instances); i += instanceFloats {
		for _, id := range p.Instances[i+5 : i+8] {
			if id < 0 || id > float32(len(p.Images)) || id != float32(int(id)) {
				return fmt.Errorf("invalid Metal material map on instance %d", i/instanceFloats)
			}
		}
		layer := p.Instances[i]
		if layer < -3 || layer >= float32(len(p.Images)) || layer != float32(int(layer)) {
			return fmt.Errorf("invalid Metal texture layer on instance %d", i/instanceFloats)
		}
	}
	return nil
}

func finiteMetalValues(values []float32) bool {
	for _, v := range values {
		if math.Float32bits(v)&0x7f800000 == 0x7f800000 {
			return false
		}
	}
	return true
}

// Native-endian local cache. All sections contain only tightly packed 32-bit
// values. Read directly into their final allocations without a staging buffer.
func packetBytes[T uint32 | float32 | [96]float32](a []T) []byte {
	var value T
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(a))), len(a)*int(unsafe.Sizeof(value)))
}

func (p *MetalPacket) sections() [5][]byte {
	return [5][]byte{packetBytes(p.Vertices), packetBytes(p.Indices), packetBytes(p.Instances), packetBytes(p.Batches), packetBytes(p.Frames)}
}

var packetCRC = crc32.MakeTable(crc32.Castagnoli)

// Save atomically replaces path after writing the complete packet.
func (p *MetalPacket) Save(path string) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if len(p.Images) != 0 {
		return fmt.Errorf("Metal packet caching does not support image textures")
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".metal-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	header := [9]uint32{packetMagic, uint32(p.Width), uint32(p.Height), uint32(p.FPS), uint32(len(p.Vertices)), uint32(len(p.Indices)), uint32(len(p.Instances)), uint32(len(p.Batches)), uint32(len(p.Frames))}
	h := crc32.New(packetCRC)
	out := io.MultiWriter(f, h)
	if _, err = out.Write(packetBytes(header[:])); err == nil {
		for _, section := range p.sections() {
			if _, err = out.Write(section); err != nil {
				break
			}
		}
	}
	if err == nil {
		_, err = f.Write(h.Sum(nil))
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// LoadMetalPacket checks lengths before allocating buffers, then verifies
// integrity and draw bounds independently.
func LoadMetalPacket(path string) (*MetalPacket, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	var header [9]uint32
	if _, err = io.ReadFull(f, packetBytes(header[:])); err != nil {
		return nil, err
	}
	p := &MetalPacket{Width: int(header[1]), Height: int(header[2]), FPS: int(header[3])}
	nv, ni, no, nb, nf := int(header[4]), int(header[5]), int(header[6]), int(header[7]), int(header[8])
	size := 4 * (nv + ni + no + nb + 96*nf)
	if header[0] != packetMagic || !p.validFormat() || size > maxPacketBytes || info.Size() != int64(size+len(header)*4+crc32.Size) {
		return nil, fmt.Errorf("invalid Metal cache header or size")
	}
	p.Vertices = make([]float32, nv)
	p.Indices = make([]uint32, ni)
	p.Instances = make([]float32, no)
	p.Batches = make([]uint32, nb)
	p.Frames = make([][96]float32, nf)
	sections := p.sections()
	offset := int64(len(header) * 4)
	// Large packets are dominated by vertices and indices. Read independent
	// ranges into their final buffers, keeping small packets synchronous.
	var reads sync.WaitGroup
	var errs [5]error
	for i, section := range sections {
		at := offset
		offset += int64(len(section))
		read := func() { _, errs[i] = f.ReadAt(section, at) }
		if len(section) >= 1<<20 {
			reads.Go(read)
		} else {
			read()
		}
	}
	var sum [4]byte
	_, err = f.ReadAt(sum[:], offset)
	reads.Wait()
	for _, readErr := range errs {
		if readErr != nil {
			return nil, readErr
		}
	}
	if err != nil {
		return nil, err
	}
	// Validate independently while the checksum scans the same immutable data.
	var checksum uint32
	verify := func() {
		checksum = crc32.Checksum(packetBytes(header[:]), packetCRC)
		for _, section := range sections {
			checksum = crc32.Update(checksum, packetCRC, section)
		}
	}
	if size >= 1<<20 {
		reads.Go(verify)
	} else {
		verify()
	}
	err = p.Validate()
	reads.Wait()
	if checksum != binary.BigEndian.Uint32(sum[:]) {
		return nil, fmt.Errorf("Metal cache checksum mismatch")
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

// Render-input fingerprint for edit impact. Keep private animation tracks and
// mesh data: the public JSON representation omits both.
package scene3d

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
)

// InputDigest fingerprints the resolved world once, including immutable data
// shared across instances, without sampling the camera or rasterizing the shot.
// The encoding is internal to Reel's versioned impact snapshot format.
func (w *World) InputDigest() (string, error) {
	if w == nil {
		return "", nil
	}
	value := *w
	value.LookupAnchor = nil // resolver closure used only by inspect, never by playback
	h := sha256.New()
	enc := worldEncoding{out: bufio.NewWriter(h), seen: map[worldPointer]uint64{}}
	if err := enc.value(reflect.ValueOf(value)); err != nil {
		return "", err
	}
	if err := enc.out.Flush(); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

type worldPointer struct {
	typ  reflect.Type
	addr uintptr
}
type worldEncoding struct {
	out  *bufio.Writer
	seen map[worldPointer]uint64
}

// All writes are to a hash.Hash, which accepts every byte without error.
func (e *worldEncoding) number(n uint64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], n)
	e.out.Write(b[:])
}

func (e *worldEncoding) value(v reflect.Value) error {
	switch v.Kind() {
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if err := e.value(v.Field(i)); err != nil {
				return fmt.Errorf("%s.%s: %w", v.Type(), v.Type().Field(i).Name, err)
			}
		}
	case reflect.Pointer:
		if v.IsNil() {
			e.number(0)
			return nil
		}
		key := worldPointer{v.Type(), v.Pointer()}
		if id, seen := e.seen[key]; seen {
			e.number(id)
			return nil
		}
		id := uint64(len(e.seen) + 1)
		e.seen[key] = id
		e.number(id)
		return e.value(v.Elem())
	case reflect.Array, reflect.Slice:
		e.number(uint64(v.Len()))
		if v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8 {
			e.out.Write(v.Bytes())
			return nil
		}
		for i := 0; i < v.Len(); i++ {
			if err := e.value(v.Index(i)); err != nil {
				return err
			}
		}
	case reflect.String:
		s := v.String()
		e.number(uint64(len(s)))
		e.out.WriteString(s)
	case reflect.Bool:
		if v.Bool() {
			e.out.WriteByte(1)
		} else {
			e.out.WriteByte(0)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		e.number(uint64(v.Int()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		e.number(v.Uint())
	case reflect.Float32, reflect.Float64:
		e.number(math.Float64bits(v.Float()))
	case reflect.Func:
		if v.IsNil() {
			e.number(0)
			return nil
		}
		fallthrough
	default:
		// Fail closed on future runtime inputs, instead of declaring them unchanged.
		return fmt.Errorf("unsupported render input %s", v.Type())
	}
	return nil
}

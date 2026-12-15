//go:build darwin && cgo

package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nessalabs/nessa-video/internal/resolve"
	"github.com/nessalabs/nessa-video/scene3d"
)

type movieRequest struct {
	ID   string `json:"id"`
	File string `json:"file"`
	Out  string `json:"out"`
}

type movieReply struct {
	ID      string  `json:"id"`
	OK      bool    `json:"ok"`
	Out     string  `json:"out,omitempty"`
	Error   string  `json:"error,omitempty"`
	Cache   string  `json:"cache"`
	Frames  int     `json:"frames,omitempty"`
	SetupMS float64 `json:"setup_ms"`
	TotalMS float64 `json:"total_ms"`
}

type movieSession struct {
	dir     string
	deps    map[string][32]byte
	session resolve.Session
	write   func(*scene3d.MetalPacket, string) error
	key     [sha256.Size]byte
	packet  *scene3d.MetalPacket
}

func runWorker() error {
	w, err := scene3d.NewMovieWorker()
	if err != nil {
		return err
	}
	defer w.Close()
	s := movieSession{write: w.WriteMovie}
	return s.serve(os.Stdin, os.Stdout)
}

func (s *movieSession) serve(in io.Reader, out io.Writer) error {
	lines := bufio.NewReader(in)
	enc := json.NewEncoder(out)
	for {
		line, err := lines.ReadBytes('\n')
		if err != nil && err != io.EOF {
			return err
		}
		if len(line) == 0 {
			return nil
		}
		start := time.Now()
		r := movieReply{Cache: "off"}
		if err := s.render(line, start, &r); err != nil {
			r.Error = err.Error()
		} else {
			r.OK = true
		}
		r.TotalMS = float64(time.Since(start)) / float64(time.Millisecond)
		if err := enc.Encode(r); err != nil {
			return err
		}
	}
}

func (s *movieSession) render(line []byte, start time.Time, r *movieReply) error {
	var req movieRequest
	err := json.Unmarshal(line, &req)
	r.ID, r.Out = req.ID, req.Out
	if err != nil {
		return err
	}
	if req.File == "" || !strings.EqualFold(filepath.Ext(req.Out), ".mp4") {
		return fmt.Errorf("expected file and an .mp4 output path in out")
	}
	src, err := os.ReadFile(req.File)
	if err != nil {
		return err
	}
	key := sha256.Sum256(src)
	p := s.packet
	dir := filepath.Dir(req.File)
	if p != nil && key == s.key && (len(s.deps) == 0 || dir == s.dir && currentAssets(s.deps)) {
		r.Cache = "hit"
	} else {
		s.packet = nil
		deps := map[string][32]byte{}
		p, err = resolveMovie(src, resolve.Options{Session: &s.session, ReadFile: func(path string) ([]byte, error) {
			if !filepath.IsAbs(path) {
				path = filepath.Join(dir, path)
			}
			data, e := os.ReadFile(path)
			if e == nil {
				deps[path] = sha256.Sum256(data)
			}
			return data, e
		}})
		if err != nil {
			return err
		}
		r.Cache = "miss"
		if len(deps) > 0 {
			r.Cache = "external"
		}
		s.dir, s.key, s.packet, s.deps = dir, key, p, deps
	}
	r.Frames = len(p.Frames)
	r.SetupMS = float64(time.Since(start)) / float64(time.Millisecond)
	if err := os.MkdirAll(filepath.Dir(req.Out), 0755); err != nil {
		return err
	}
	return writeMovieAtomic(req.Out, func(path string) error {
		return s.write(p, path)
	})
}

// Check contents even when an editor preserves size and mtime.
func currentAssets(deps map[string][32]byte) bool {
	for path, want := range deps {
		f, err := os.Open(path)
		if err != nil {
			return false
		}
		h := sha256.New()
		_, err = io.Copy(h, f)
		f.Close()
		if err != nil || [32]byte(h.Sum(nil)) != want {
			return false
		}
	}
	return true
}

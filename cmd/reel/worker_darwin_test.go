//go:build darwin && cgo

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nessalabs/nessa-video/scene3d"
)

func TestMovieWorkerRecovery(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.reel")
	out := filepath.Join(dir, "results", "movie.mp4")
	if err := os.WriteFile(file, []byte(movieSource), 0600); err != nil {
		t.Fatal(err)
	}
	var packets []*scene3d.MetalPacket
	s := movieSession{write: func(p *scene3d.MetalPacket, path string) error {
		packets = append(packets, p)
		if len(packets) == 3 {
			if b, err := os.ReadFile(out); err != nil || string(b) != "1" {
				t.Fatalf("failed encode changed existing output %q: %v", b, err)
			}
		}
		if err := os.WriteFile(path, []byte(fmt.Sprint(len(packets))), 0600); err != nil {
			return err
		}
		if len(packets) == 2 {
			return errors.New("encoder failed")
		}
		return nil
	}}
	var in, output bytes.Buffer
	in.WriteString("bad json\n")
	for _, id := range []string{"first", "failed", "retry"} {
		fmt.Fprintf(&in, "{\"id\":%q,\"file\":%q,\"out\":%q}\n", id, file, out)
	}
	if err := s.serve(&in, &output); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 4 {
		t.Fatal(output.String())
	}
	for i, id := range []string{"", "first", "failed", "retry"} {
		var r movieReply
		if err := json.Unmarshal([]byte(lines[i]), &r); err != nil || r.ID != id || r.OK != (i%2 == 1) || r.OK != (r.Error == "") || r.Cache != []string{"off", "miss", "hit", "hit"}[i] || r.TotalMS < r.SetupMS {
			t.Fatalf("reply %d: %s (%v)", i, lines[i], err)
		}
	}
	if len(packets) != 3 || packets[0] != packets[1] || packets[1] != packets[2] {
		t.Fatal("expected three encodes of one compiled packet")
	}
	if b, err := os.ReadFile(out); err != nil || string(b) != "3" {
		t.Fatalf("final output %q: %v", b, err)
	}
}

func TestMovieWorkerExternal(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.reel")
	part := filepath.Join(dir, "piece.reel")
	src := "import piece from \"./piece.reel\"\n" + strings.ReplaceAll(movieSource, "box", "use piece")
	if err := os.WriteFile(file, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(part, []byte("part piece\n  box\n"), 0600); err != nil {
		t.Fatal(err)
	}
	s := movieSession{write: func(p *scene3d.MetalPacket, path string) error {
		if err := os.Remove(part); err != nil {
			t.Fatal("import should be reread before second encode")
		}
		return os.WriteFile(path, []byte("first"), 0600)
	}}
	req := fmt.Sprintf("{\"file\":%q,\"out\":%q}", file, filepath.Join(dir, "out.mp4"))
	var out bytes.Buffer
	if err := s.serve(strings.NewReader(req+"\n"+req), &out); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&out)
	var first, second movieReply
	if dec.Decode(&first) != nil || dec.Decode(&second) != nil || !first.OK || first.Cache != "external" || second.OK || second.Error == "" || s.packet != nil {
		t.Fatalf("unexpected replies %+v %+v", first, second)
	}
}

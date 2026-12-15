package main

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/nessalabs/nessa-video/internal/app"
	"github.com/nessalabs/nessa-video/scene3d"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"
)

//go:embed walk/index.html
var walkHTML string

//go:embed walk/bundle.js.gz
var walkBundle []byte

//go:embed walk/board.js.gz
var boardBundle []byte

func writeWalk(dst io.Writer, rep app.CheckReport, scene string, at float64) error {
	meta, err := rep.WebView(scene, at)
	if err != nil {
		return err
	}
	bundle := walkBundle
	var data bytes.Buffer
	if game, ok := meta["game"].(*scene3d.GameConfig); ok && game != nil && game.Rules != "" {
		bundle = boardBundle
	} else {
		enc := base64.NewEncoder(base64.StdEncoding, &data)
		gz, _ := gzip.NewWriterLevel(enc, gzip.BestSpeed)
		if err := rep.ExportScene(gz, scene, at, false); err != nil {
			return err
		}
		if err := gz.Close(); err != nil {
			return err
		}
		if err := enc.Close(); err != nil {
			return err
		}
	}
	view, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	js, err := gzip.NewReader(bytes.NewReader(bundle))
	if err != nil {
		return err
	}
	defer js.Close()
	if _, err = fmt.Fprintf(dst, "%s<script>window.view=%s;window.packed=\"%s\";</script><script>", walkHTML, view, data.Bytes()); err != nil {
		return err
	}
	if _, err = io.Copy(dst, js); err != nil {
		return err
	}
	_, err = io.WriteString(dst, "</script>")
	return err
}

func exportWeb(args []string) int {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	web := fs.Bool("web", false, "generate a self-contained walk")
	name := fs.String("scene", "", "named 3D scene")
	at := fs.Float64("at", 0, "scene-local time")
	out := fs.String("o", "walk.html", "HTML output")
	serve := fs.Bool("serve", false, "host a temporary shared walk")
	addr := fs.String("listen", "127.0.0.1:8080", "HTTP bind address for --serve")
	if fs.Parse(args) != nil || !*web || fs.NArg() != 1 || filepath.Ext(*out) != ".html" {
		fmt.Fprintln(os.Stderr, "usage: reel export --web [-o walk.html] [--serve] [--listen 127.0.0.1:8080] FILE.reel")
		return 2
	}
	path := fs.Arg(0)
	src, err := os.ReadFile(path)
	var doc bytes.Buffer
	if err == nil {
		rep := app.CheckWith(string(src), filepath.Dir(path), offlineVoice)
		if !rep.OK {
			fmt.Fprint(os.Stderr, rep.FormatText(path))
			return 1
		}
		err = writeWalk(&doc, rep, *name, *at)
	}
	if err == nil {
		err = os.WriteFile(*out, doc.Bytes(), 0644)
	}
	if err == nil {
		fmt.Println(*out)
	}
	if err == nil && *serve {
		var ln net.Listener
		ln, err = net.Listen("tcp", *addr)
		if err == nil {
			path := "/" + rand.Text() + "/"
			fmt.Printf("http://%s%s\n", ln.Addr(), path)
			server := http.Server{Handler: walkRoom(path, doc.Bytes()), ReadTimeout: 5 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second}
			err = server.Serve(ln)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// Each process owns one unlisted room. Only poses are retained, in memory.
func walkRoom(path string, doc []byte) http.Handler {
	type pose struct {
		ID           string
		X, Y, Z, Yaw float64
		seen         time.Time
	}
	var mu sync.Mutex
	peers := map[string]pose{}
	id := regexp.MustCompile("^[a-f0-9]{24}$")
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+path+"{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Write(doc)
	})
	mux.HandleFunc("POST "+path+"pose", func(w http.ResponseWriter, r *http.Request) {
		var p pose
		if r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(http.MaxBytesReader(w, r.Body, 512)).Decode(&p) != nil || !id.MatchString(p.ID) {
			http.Error(w, "invalid pose", 400)
			return
		}
		for _, v := range []float64{p.X, p.Y, p.Z, p.Yaw} {
			if v > 1e7 || v < -1e7 {
				http.Error(w, "invalid pose", 400)
				return
			}
		}
		p.seen = time.Now()
		mu.Lock()
		for k, v := range peers {
			if p.seen.Sub(v.seen) > 4*time.Second {
				delete(peers, k)
			}
		}
		if _, ok := peers[p.ID]; !ok && len(peers) >= 24 {
			mu.Unlock()
			http.Error(w, "room full", 429)
			return
		}
		peers[p.ID] = p
		others := []pose{}
		for k, v := range peers {
			if k != p.ID {
				others = append(others, v)
			}
		}
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(others)
	})
	return mux
}

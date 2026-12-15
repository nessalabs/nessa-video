package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/nessalabs/nessa-video/internal/app"
)

func exportScene(args []string) int {
	fs := flag.NewFlagSet("export-scene", flag.ContinueOnError)
	at := fs.Float64("at", 0, "scene-local seconds")
	scene := fs.String("scene", "", "named scene (default first 3D scene)")
	out := fs.String("o", "", "output .glb or .json file (default stdout)")
	if fs.Parse(args) != nil || fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: reel export-scene [--scene NAME] [--at SEC] [-o FILE.glb] FILE.reel")
		return 2
	}
	path := fs.Arg(0)
	src, err := os.ReadFile(path)
	if err == nil {
		rep := app.CheckWith(string(src), filepath.Dir(path), offlineVoice)
		if !rep.OK {
			fmt.Fprint(os.Stderr, rep.FormatText(path))
			return 1
		}
		var buf bytes.Buffer
		err = rep.ExportScene(&buf, *scene, *at, filepath.Ext(*out) == ".glb")
		if err == nil {
			if *out == "" {
				_, err = buf.WriteTo(os.Stdout)
			} else if filepath.Ext(*out) != ".json" && filepath.Ext(*out) != ".glb" {
				err = fmt.Errorf("use a .json or .glb output path")
			} else {
				err = os.WriteFile(*out, buf.Bytes(), 0644)
			}
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

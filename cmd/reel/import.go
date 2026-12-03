package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/nessalabs/nessa-video/scene3d"
)

// Blend files need Blender's evaluator for modifiers and linked scene data.
// Run it once at import time. Normal checking and rendering consume the GLB.
const exportBlend = `import bpy, sys
result = bpy.ops.export_scene.gltf(
    filepath=sys.argv[sys.argv.index("--") + 1], export_format="GLB",
    use_active_scene=True, use_visible=True, export_current_frame=True,
    export_apply=True, export_animations=False, export_skins=False,
    export_morph=False, export_cameras=False, export_lights=False)
if "FINISHED" not in result:
    raise RuntimeError("Blender cancelled the glTF export")
`

func importCmd(args []string) int {
	flags := flag.NewFlagSet("import", flag.ContinueOnError)
	out := flags.String("o", "", "output .glb path (defaults to the project name)")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 1 || !strings.EqualFold(filepath.Ext(flags.Arg(0)), ".blend") {
		fmt.Fprintln(os.Stderr, "usage: reel import [-o model.glb] project.blend")
		return 2
	}
	source := flags.Arg(0)
	if *out == "" {
		*out = strings.TrimSuffix(source, filepath.Ext(source)) + ".glb"
	}
	if !strings.EqualFold(filepath.Ext(*out), ".glb") {
		fmt.Fprintln(os.Stderr, "reel: import output must end in .glb")
		return 2
	}
	if err := convertBlend(source, *out); err != nil {
		fmt.Fprintln(os.Stderr, "reel:", err)
		return 1
	}
	fmt.Println(*out)
	return 0
}

func convertBlend(source, out string) error {
	path, err := filepath.Abs(source)
	if err != nil {
		return err
	}
	if _, err = os.Stat(path); err != nil {
		return err
	}
	blender, err := exec.LookPath("blender")
	if err != nil && runtime.GOOS == "darwin" {
		blender, err = exec.LookPath("/Applications/Blender.app/Contents/MacOS/Blender")
	}
	if err != nil {
		return fmt.Errorf("install Blender or export a glTF 2.0 model from Blender")
	}
	tmp, err := os.MkdirTemp(filepath.Dir(out), ".reel-import-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	glb, err := filepath.Abs(filepath.Join(tmp, "model.glb"))
	if err != nil {
		return err
	}
	cmd := exec.Command(blender, "--background", "--factory-startup", "--disable-autoexec", path, "--python-exit-code", "1", "--python-expr", exportBlend, "--", glb)
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Blender export failed: %w", err)
	}
	f, err := os.Open(glb)
	if err != nil {
		return fmt.Errorf("open Blender's exported model: %w", err)
	}
	_, err = scene3d.ReadGLTF(f, nil)
	f.Close()
	if err != nil {
		return fmt.Errorf("exported model is incompatible with Reel: %w", err)
	}
	return os.Rename(glb, out)
}

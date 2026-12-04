// Package cycles renders evaluated Reel worlds with a local Blender installation.
package cycles

import (
	"bufio"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/nessalabs/nessa-video/scene3d"
)

//go:embed render.py materials.py
var scripts embed.FS

const DefaultSamples = 32

type Options struct {
	Samples  int    // Zero selects DefaultSamples.
	Device   string // Empty or auto prefers an available GPU.
	Progress func(done, total int)
}

// Validate checks render settings independently of the scene or Blender installation.
func (o Options) Validate() error {
	if o.Samples < 0 || o.Samples > 1<<24 {
		return errors.New("Cycles samples must be between 1 and 16777216")
	}
	switch strings.ToUpper(o.Device) {
	case "", "AUTO", "CPU", "METAL":
		return nil
	default:
		return fmt.Errorf("unknown Cycles device %q; use auto, cpu or metal", o.Device)
	}
}

func FramePath(dir string, frame int) string {
	return filepath.Join(dir, fmt.Sprintf("frame_%06d.png", frame))
}

func blenderPath() (string, error) {
	if name := os.Getenv("BLENDER_BIN"); name != "" {
		path, err := exec.LookPath(name)
		if err != nil {
			return "", fmt.Errorf("BLENDER_BIN does not identify a Blender executable: %w", err)
		}
		return path, nil
	}
	if path, err := exec.LookPath("blender"); err == nil {
		return path, nil
	}
	if runtime.GOOS == "darwin" {
		if path, err := exec.LookPath("/Applications/Blender.app/Contents/MacOS/Blender"); err == nil {
			return path, nil
		}
	}
	return "", errors.New("Cycles export requires Blender 4.2 or newer; install Blender or set BLENDER_BIN to its executable")
}

// Render writes the complete film as zero-based, lossless RGBA frames into an
// existing private directory. The caller owns the directory, including cleanup
// of completed frames when Blender or an enclosing video export fails.
func Render(ctx context.Context, dir string, film *scene3d.Film, opt Options) error {
	if err := opt.Validate(); err != nil {
		return err
	}
	if film == nil || film.FrameCount < 1 {
		return errors.New("Cycles export needs at least one frame")
	}
	if opt.Samples == 0 {
		opt.Samples = DefaultSamples
	}
	device := strings.ToUpper(opt.Device)
	if device == "" {
		device = "AUTO"
	}
	blender, err := blenderPath()
	if err != nil {
		return err
	}
	work, err := os.MkdirTemp(dir, ".cycles-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	for _, name := range []string{"render.py", "materials.py"} {
		src, err := scripts.ReadFile(name)
		if err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(work, name), src, 0600); err != nil {
			return err
		}
	}
	path := filepath.Join(work, "film.json")
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	err = json.NewEncoder(file).Encode(film)
	closeErr := file.Close()
	if err != nil {
		return fmt.Errorf("write Cycles scene: %w", err)
	}
	if closeErr != nil {
		return closeErr
	}

	cmd := exec.CommandContext(ctx, blender, "--background", "--factory-startup",
		"--python-exit-code", "1", "--python", filepath.Join(work, "render.py"),
		"--", path, dir, strconv.Itoa(opt.Samples), device)
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout // Blender reports Python tracebacks and render errors on either stream.
	if err = cmd.Start(); err != nil {
		return fmt.Errorf("start Blender: %w", err)
	}
	scanner := bufio.NewScanner(pipe)
	var tail []string
	for scanner.Scan() {
		line := scanner.Text()
		if n, ok := strings.CutPrefix(line, "REEL_FRAME "); ok {
			if completed, err := strconv.Atoi(n); err == nil && opt.Progress != nil {
				opt.Progress(completed, film.FrameCount)
			}
		} else if line != "" {
			if len(tail) == 12 {
				tail = tail[1:]
			}
			tail = append(tail, line)
		}
	}
	scanErr := scanner.Err()
	if scanErr != nil {
		// Closing the reader lets a still-logging Blender exit instead of
		// leaving Wait blocked on a full pipe after an overlong log line.
		pipe.Close()
	}
	waitErr := cmd.Wait()
	if err := ctx.Err(); err != nil {
		return err
	}
	if waitErr != nil {
		return fmt.Errorf("Blender Cycles failed: %w\n%s", waitErr, strings.Join(tail, "\n"))
	}
	if scanErr != nil {
		return fmt.Errorf("read Blender output: %w", scanErr)
	}
	// A cancelled animation can still produce a successful process exit on
	// some Blender versions. Verify every frame before the encoder starts.
	for i := range film.FrameCount {
		info, err := os.Stat(FramePath(dir, i))
		if err != nil || info.Size() == 0 {
			return fmt.Errorf("Blender did not write Cycles frame %d", i)
		}
	}
	return nil
}

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/nessalabs/nessa-video/internal/movie"
)

const maxMP4 = 128 << 20

type videoPrompt struct {
	Prompt  string `json:"prompt"`
	Model   string `json:"model_id"`
	Seconds int    `json:"duration_secs"`
	Aspect  string `json:"aspect_ratio"`
	Audio   bool   `json:"generate_audio"`
}

type videoRequest struct {
	Project    string       `json:"google_project,omitempty"`
	Generation *videoPrompt `json:"generation,omitempty"`
	File       string       `json:"file,omitempty"`
	InputSHA   string       `json:"input_sha256,omitempty"`
}

type videoRecord struct {
	Request  videoRequest `json:"request"`
	Provider string       `json:"provider"`
	ID       string       `json:"generation_id,omitempty"`
	MP4      string       `json:"mp4_sha256"`
	Digest   string       `json:"sha256"`
	Frames   int          `json:"frames"`
}

func prepareVideo(ctx context.Context, tool string, args []string, out io.Writer) error {
	return prepareMovie(ctx, "elevenlabs", tool, args, out)
}

func prepareMovie(ctx context.Context, provider, tool string, args []string, out io.Writer) error {
	var p videoPrompt
	var req videoRequest
	fs := flag.NewFlagSet("reel "+provider+" video", flag.ContinueOnError)
	fs.StringVar(&p.Prompt, "text", "", "video prompt (may cost credits)")
	defaultModel := "veo-3.1-fast-generate-001"
	models, durations := "Gemini Omni Flash or Veo 3.1 model ID", "Omni: 3 to 15. Veo: 4, 6 or 8"
	if provider == "google" {
		defaultModel = omniModel
		fs.StringVar(&req.Project, "project", "", "Google Cloud project ID (billable)")
	} else {
		models, durations = "Veo 3.1 or Seedance v2 model ID", "Veo: 4, 6 or 8. Seedance: 4 to 15"
		fs.StringVar(&req.File, "file", "", "local MP4 instead of generation")
	}
	fs.StringVar(&p.Model, "model", defaultModel, models)
	fs.IntVar(&p.Seconds, "seconds", 4, durations)
	fs.StringVar(&p.Aspect, "aspect", "16:9", "16:9 or 9:16")
	dir := fs.String("dir", "movies", "project-relative output directory")
	dry := fs.Bool("dry-run", false, "preview request without contacting the provider")
	if err := fs.Parse(args); err != nil {
		return err
	}
	p.Prompt = strings.TrimSpace(p.Prompt)
	if provider == "google" {
		if p.Prompt == "" {
			return errors.New("Google video requires --text")
		}
		if p.Model == omniModel {
			if req.Project != "" {
				return errors.New("--project requires an explicit Veo model")
			}
			p.Audio = true
		} else {
			if req.Project == "" {
				req.Project = os.Getenv("GOOGLE_CLOUD_PROJECT")
			}
			if !googleProject.MatchString(req.Project) {
				return errors.New("Google Veo requires --project or GOOGLE_CLOUD_PROJECT")
			}
		}
	}
	if fs.NArg() != 0 || !filepath.IsLocal(*dir) || (p.Prompt == "") == (req.File == "") {
		return errors.New("choose one of --text or --file and a project-relative directory")
	}
	var source []byte
	if req.File != "" {
		var bad bool
		fs.Visit(func(f *flag.Flag) {
			if f.Name == "model" || f.Name == "seconds" || f.Name == "aspect" {
				bad = true
			}
		})
		if bad {
			return errors.New("model, seconds and aspect require --text")
		}
		data, err := readAsset(req.File, maxMP4)
		if err != nil {
			return err
		}
		source = data
		req.InputSHA = assetDigest(source)
	} else {
		if len(p.Prompt) > 4096 || (p.Aspect != "16:9" && p.Aspect != "9:16") {
			return errors.New("use a prompt up to 4096 bytes and aspect 16:9 or 9:16")
		}
		switch p.Model {
		case omniModel:
			if provider != "google" || p.Seconds < 3 || p.Seconds > 15 {
				return errors.New("Omni requires reel google video and 3 to 15 seconds")
			}
		case "veo-3.1-fast-generate-001", "veo-3.1-generate-001":
			if p.Seconds != 4 && p.Seconds != 6 && p.Seconds != 8 {
				return errors.New("Veo requires 4, 6 or 8 seconds")
			}
		case "bytedance-seedance-v2", "bytedance-seedance-v2-fast":
			if provider == "google" {
				return errors.New("Google supports only Veo models")
			}
			if p.Seconds < 4 || p.Seconds > 15 {
				return errors.New("Seedance requires 4 to 15 seconds")
			}
		default:
			return errors.New("unsupported model, see reel ref video")
		}
		req.Generation = &p
	}
	key, err := json.Marshal(req)
	if err != nil {
		return err
	}
	dest := filepath.Join(*dir, assetDigest(key))
	rec := videoRecord{Request: req, Provider: "local"}
	if req.Generation != nil {
		rec.Provider = provider
	}
	status := "dry-run"
	if _, err := os.Lstat(dest); err == nil {
		if err = rec.verify(dest, key); err != nil {
			return err
		}
		status = "cached"
	} else if !os.IsNotExist(err) {
		return err
	} else if !*dry {
		if err = rec.publish(ctx, tool, dest, source); err != nil {
			return err
		}
		status = "prepared"
	}
	return json.NewEncoder(out).Encode(struct {
		Status   string `json:"status"`
		Path     string `json:"path"`
		Original string `json:"original"`
		FPS      int    `json:"fps"`
		videoRecord
	}{status, filepath.ToSlash(filepath.Join(dest, "clip.mjpeg")), filepath.ToSlash(filepath.Join(dest, "video.mp4")), movie.FPS, rec})
}

func (v *videoRecord) verify(dir string, key []byte) error {
	b, err := readAsset(filepath.Join(dir, "source.json"), 65536)
	if err != nil {
		return err
	}
	var recorded videoRecord
	if err = json.Unmarshal(b, &recorded); err != nil {
		return err
	}
	saved, _ := json.Marshal(recorded.Request)
	if string(saved) != string(key) || recorded.Frames < 1 || recorded.Frames > movie.MaxFrames {
		return errors.New("video request does not match cache")
	}
	*v = recorded
	for _, item := range []struct {
		name, digest string
		limit        int64
	}{{"clip.mjpeg", v.Digest, movie.MaxBytes}, {"video.mp4", v.MP4, maxMP4}} {
		data, err := readAsset(filepath.Join(dir, item.name), item.limit)
		if err != nil {
			return err
		}
		if assetDigest(data) != item.digest {
			return fmt.Errorf("cached %s changed, restore it before reuse", item.name)
		}
	}
	return nil
}

func (v *videoRecord) publish(ctx context.Context, tool, dest string, source []byte) error {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		return errors.New("install FFmpeg to prepare video (brew install ffmpeg)")
	}
	if err = os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}
	tmp, err := filepath.Abs(dest + ".pending")
	if err != nil {
		return err
	}
	if err = os.Mkdir(tmp, 0700); err != nil {
		return fmt.Errorf("cannot reserve video request: %w", err)
	}
	defer os.RemoveAll(tmp)
	if _, err = os.Lstat(dest); !os.IsNotExist(err) {
		return errors.New("destination changed, check the cache")
	}
	mp4 := filepath.Join(tmp, "video.mp4")
	if v.Request.Generation != nil {
		if v.Provider == "google" {
			source, err = v.generateGoogle(ctx, tool, dest+".job", tmp)
		} else {
			source, err = v.generateVideo(ctx, tool, dest+".job")
		}
		if err != nil {
			return err
		}
	}
	if err = os.WriteFile(mp4, source, 0600); err != nil {
		return err
	}
	v.MP4 = assetDigest(source)
	clip := filepath.Join(tmp, "clip.mjpeg")
	filter := fmt.Sprintf("fps=%d,scale=w='min(iw,if(gte(iw,ih),1280,720))':h='min(ih,if(gte(iw,ih),720,1280))':force_original_aspect_ratio=decrease:force_divisible_by=2", movie.FPS)
	cmd := exec.CommandContext(ctx, ffmpeg, "-nostdin", "-v", "error", "-protocol_whitelist", "file", "-f", "mov", "-i", mp4, "-map", "0:v:0", "-an", "-map_metadata", "-1", "-vf", filter, "-frames:v", fmt.Sprint(movie.MaxFrames+1), "-fs", fmt.Sprint(movie.MaxBytes+1), "-q:v", "3", "-f", "mjpeg", clip)
	if err = cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("cannot convert MP4 to silent frames: %w", err)
	}
	b, err := readAsset(clip, movie.MaxBytes)
	if err != nil {
		return err
	}
	decoded, err := movie.Decode(b)
	if err != nil {
		return err
	}
	v.Frames = decoded.Count()
	v.Digest = assetDigest(b)
	meta, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(tmp, "source.json"), meta, 0600); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = os.Rename(tmp, dest); err != nil {
		return err
	}
	if v.Request.Generation != nil {
		os.Remove(dest + ".job")
	}
	return nil
}

// Reserve before submission so an interrupted command cannot silently pay twice.
func (v *videoRecord) resumeOrSubmit(journal string, valid *regexp.Regexp, submit func() (string, error)) error {
	existing, err := readAsset(journal, 512)
	if os.IsNotExist(err) {

		marker, err := os.OpenFile(journal, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		if err = marker.Close(); err != nil {
			return err
		}
		id, e := submit()
		if e != nil {
			return fmt.Errorf("%w. Check provider history before removing %s to retry", e, journal)
		}
		v.ID = id
		if err = os.WriteFile(journal, []byte(v.ID), 0600); err != nil {
			return fmt.Errorf("could not save generation ID %s: %w", v.ID, err)
		}
	} else if err != nil {
		return err
	} else if !valid.Match(existing) {
		return fmt.Errorf("uncertain submission. Check provider history before removing %s", journal)
	} else {
		v.ID = string(existing)
	}
	return nil
}

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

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
	var p videoPrompt
	var req videoRequest
	fs := flag.NewFlagSet("reel elevenlabs video", flag.ContinueOnError)
	fs.StringVar(&p.Prompt, "text", "", "video prompt (may cost credits)")
	fs.StringVar(&req.File, "file", "", "local MP4 instead of generation")
	fs.StringVar(&p.Model, "model", "veo-3.1-fast-generate-001", "Veo 3.1 or Seedance v2 model ID")
	fs.IntVar(&p.Seconds, "seconds", 4, "Veo: 4, 6 or 8. Seedance: 4 to 15")
	fs.StringVar(&p.Aspect, "aspect", "16:9", "16:9 or 9:16")
	dir := fs.String("dir", "movies", "project-relative output directory")
	dry := fs.Bool("dry-run", false, "preview request without contacting ElevenLabs")
	if err := fs.Parse(args); err != nil {
		return err
	}
	p.Prompt = strings.TrimSpace(p.Prompt)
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
		case "veo-3.1-fast-generate-001", "veo-3.1-generate-001":
			if p.Seconds != 4 && p.Seconds != 6 && p.Seconds != 8 {
				return errors.New("Veo requires 4, 6 or 8 seconds")
			}
		case "bytedance-seedance-v2", "bytedance-seedance-v2-fast":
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
		rec.Provider = "elevenlabs"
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
		source, err = v.generateVideo(ctx, tool, dest+".job")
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

type videoJob struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	URL    string `json:"content_url"`
	MIME   string `json:"content_mime_type"`
}

var videoID = regexp.MustCompile("^[A-Za-z0-9_-]{1,128}$")

func videoOperation(ctx context.Context, tool string, args ...string) (videoJob, error) {
	var job videoJob
	argv := append([]string{"flows", "video"}, args...)
	data, err := exec.CommandContext(ctx, tool, append(argv, "--no-retry", "--format", "json")...).Output()
	if ctx.Err() != nil {
		return job, ctx.Err()
	}
	if err != nil || json.Unmarshal(data, &job) != nil || !videoID.MatchString(job.ID) {
		return job, errors.New("ElevenLabs video request failed. Check login, CLI version and quota")
	}
	return job, nil
}

func (v *videoRecord) generateVideo(ctx context.Context, tool, journal string) ([]byte, error) {
	version, err := exec.CommandContext(ctx, tool, "--version").Output()
	if err != nil || !strings.HasPrefix(string(version), "elevenlabs ") || len(version) > 100 {
		return nil, errors.New("install the official ElevenLabs CLI with flows video support")
	}
	v.Provider = strings.TrimSpace(string(version))
	existing, err := readAsset(journal, 128)
	if os.IsNotExist(err) {
		payload, _ := json.Marshal(v.Request.Generation)
		marker, err := os.OpenFile(journal, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return nil, err
		}
		if err = marker.Close(); err != nil {
			return nil, err
		}
		job, e := videoOperation(ctx, tool, "create", "--json", string(payload))
		if e != nil {
			return nil, fmt.Errorf("%w. Check provider history before removing %s to retry", e, journal)
		}
		v.ID = job.ID
		if err = os.WriteFile(journal, []byte(v.ID), 0600); err != nil {
			return nil, fmt.Errorf("could not save generation ID %s: %w", v.ID, err)
		}
	} else if err != nil {
		return nil, err
	} else if !videoID.Match(existing) {
		return nil, fmt.Errorf("uncertain submission. Check provider history before removing %s", journal)
	} else {
		v.ID = string(existing)
	}
	for {
		job, e := videoOperation(ctx, tool, "get", "--generation-id", v.ID)
		if e != nil {
			return nil, fmt.Errorf("%w. Repeat the command to resume %s", e, v.ID)
		}
		if job.ID != v.ID {
			return nil, errors.New("unexpected generation ID")
		}
		switch job.Status {
		case "completed":
			if job.MIME != "video/mp4" {
				return nil, errors.New("expected video/mp4")
			}
			return downloadVideo(ctx, job.URL)
		case "pending", "generating":
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(5 * time.Second):
			}
		default:
			return nil, fmt.Errorf("generation %s ended without video, check the job before removing %s", v.ID, journal)
		}
	}
}

func downloadVideo(ctx context.Context, raw string) ([]byte, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || !(u.Hostname() == "storage.googleapis.com" || strings.HasSuffix(u.Hostname(), ".storage.googleapis.com") || strings.HasSuffix(u.Hostname(), ".elevenlabs.io")) {
		return nil, errors.New("unrecognized video download host")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, errors.New("invalid video URL")
	}
	client := http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.New("video download failed, rerun to refresh the signed link")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.ContentLength > maxMP4 {
		return nil, fmt.Errorf("video download refused (HTTP %d, maximum 128 MiB)", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxMP4+1))
	if err != nil || len(b) == 0 || len(b) > maxMP4 {
		return nil, errors.New("missing, incomplete or oversized MP4")
	}
	return b, nil
}

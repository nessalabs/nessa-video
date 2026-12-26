package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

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
	err = v.resumeOrSubmit(journal, videoID, func() (string, error) {
		payload, _ := json.Marshal(v.Request.Generation)
		job, e := videoOperation(ctx, tool, "create", "--json", string(payload))
		return job.ID, e
	})
	if err != nil {
		return nil, err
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

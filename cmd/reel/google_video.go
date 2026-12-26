package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"time"

	"google.golang.org/genai"
)

const omniModel = "gemini-omni-1.2-flash"

var googleProject = regexp.MustCompile(`^[a-z][a-z0-9-]{4,28}[a-z0-9]$`)
var interactionID = regexp.MustCompile(`^[A-Za-z0-9_.=-]{3,512}$`)

func (v *videoRecord) generateGoogle(ctx context.Context, tool, journal, tmp string) ([]byte, error) {
	if v.Request.Generation.Model == omniModel {
		return v.generateOmni(ctx, tool, journal, tmp)
	}
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		Backend: genai.BackendVertexAI, Project: v.Request.Project, Location: "us-central1",
		HTTPOptions: genai.HTTPOptions{RetryOptions: &genai.HTTPRetryOptions{Attempts: genai.Ptr(int32(1))}},
	})
	if err != nil {
		return nil, errors.New("Cloud Veo requires application default credentials. Run gcloud auth application-default login")
	}
	return v.generateVeo(ctx, client, journal)
}

func (v *videoRecord) generateOmni(ctx context.Context, tool, journal, tmp string) ([]byte, error) {
	if _, err := exec.LookPath(tool); err != nil {
		return nil, errors.New("install Google's gemini-api CLI to generate Omni clips")
	}
	p := v.Request.Generation
	err := v.resumeOrSubmit(journal, interactionID, func() (string, error) {
		body := fmt.Sprintf(`{"response_format":{"duration":"%ds"}}`, p.Seconds)
		data, err := exec.CommandContext(ctx, tool, "video", "--model", p.Model, "--aspect-ratio", p.Aspect, "--resolution", "720p", "--body", body, "--async", "-o", "json", "--", p.Prompt).Output()
		var job struct{ ID string }
		if err != nil || json.Unmarshal(data, &job) != nil || !interactionID.MatchString(job.ID) {
			return "", errors.New("Google video submission failed. Check reel google api status and API billing")
		}
		return job.ID, nil
	})
	if err != nil {
		return nil, err
	}
	path := filepath.Join(tmp, "omni.mp4")
	if err = exec.CommandContext(ctx, tool, "video", "--resume", v.ID, "--out", path, "-o", "json").Run(); err != nil {
		return nil, errors.New("Google video unavailable. Repeat the command to resume")
	}
	defer os.Remove(path)
	return readAsset(path, maxMP4)
}

func (v *videoRecord) generateVeo(ctx context.Context, client *genai.Client, journal string) ([]byte, error) {
	p := v.Request.Generation
	path := "/locations/us-central1/publishers/google/models/" + p.Model
	operation := regexp.MustCompile(`^projects/(` + v.Request.Project + `|[0-9]+)` + regexp.QuoteMeta(path) + `/operations/[a-zA-Z0-9_-]{1,128}$`)
	err := v.resumeOrSubmit(journal, operation, func() (string, error) {
		job, err := client.Models.GenerateVideosFromSource(ctx, p.Model, &genai.GenerateVideosSource{Prompt: p.Prompt}, &genai.GenerateVideosConfig{
			NumberOfVideos: 1, AspectRatio: p.Aspect, DurationSeconds: genai.Ptr(int32(p.Seconds)), GenerateAudio: genai.Ptr(false), Resolution: "720p",
		})
		if err != nil || job == nil || !operation.MatchString(job.Name) {
			return "", errors.New("Veo submission failed. Check Cloud project access, billing and model availability")
		}
		return job.Name, nil
	})
	if err != nil {
		return nil, err
	}
	for {
		job, err := client.Operations.GetVideosOperation(ctx, &genai.GenerateVideosOperation{Name: v.ID}, nil)
		if err != nil || job == nil || job.Name != v.ID {
			return nil, errors.New("cannot check Veo operation. Repeat the command to resume")
		}
		if job.Done {
			if job.Response == nil || len(job.Response.GeneratedVideos) != 1 || job.Response.GeneratedVideos[0] == nil {
				return nil, errors.New("Veo returned no video")
			}
			clip := job.Response.GeneratedVideos[0].Video
			if clip == nil || clip.MIMEType != "video/mp4" || len(clip.VideoBytes) == 0 || len(clip.VideoBytes) > maxMP4 {
				return nil, errors.New("missing or oversized Veo MP4")
			}
			return clip.VideoBytes, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}
}

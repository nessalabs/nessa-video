package app

import (
	"context"
	"errors"

	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/motion"
	"github.com/nessalabs/nessa-video/internal/voice"
)

// WorldPlayback prepares a checked script's scene clock and mono narration for
// live 3D playback. Mixed scripts retain their 2D scene durations.
func (r CheckReport) WorldPlayback(ctx context.Context, mute bool, newVoice func(*c.VoiceSpec) (voice.Voice, error), log func(string)) (*motion.Plan, []int16, error) {
	if !r.OK || r.video == nil {
		return nil, nil, errors.New("the script has errors; run reel check")
	}
	for _, sc := range r.video.Scenes {
		if sc.World != nil {
			plan, speech, err := r.narratedPlan(ctx, mute, newVoice, log)
			if err != nil || len(speech) == 0 {
				return plan, nil, err
			}
			return plan, mixNarration(plan, speech), nil
		}
	}
	return nil, nil, errors.New("floating playback needs a scene with a 3D world")
}

func (r CheckReport) narratedPlan(ctx context.Context, mute bool, newVoice func(*c.VoiceSpec) (voice.Voice, error), log func(string)) (*motion.Plan, map[[2]int]voice.Spoken, error) {
	v := r.video
	if mute || v.Voice == nil {
		return r.plan, nil, nil
	}
	if newVoice == nil {
		return nil, nil, errors.New("this build cannot narrate; render with --mute")
	}
	vo, err := newVoice(v.Voice)
	if err != nil {
		return nil, nil, err
	}
	speech, err := speakAll(ctx, v, vo, log)
	if err != nil {
		return nil, nil, err
	}
	applySpeech(v, speech)
	plan := motion.New(v, motion.TimingsFrom(v.Tokens))
	if plan.Diags.HasErrors() {
		return nil, nil, plan.Diags[0]
	}
	return plan, speech, nil
}

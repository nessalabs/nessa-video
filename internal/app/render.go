package app

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode"

	c "github.com/nessalabs/nessa-video/internal/composition"
	"github.com/nessalabs/nessa-video/internal/cycles"
	"github.com/nessalabs/nessa-video/internal/encode"
	"github.com/nessalabs/nessa-video/internal/layout"
	"github.com/nessalabs/nessa-video/internal/markup"
	"github.com/nessalabs/nessa-video/internal/motion"
	"github.com/nessalabs/nessa-video/internal/render"
	"github.com/nessalabs/nessa-video/internal/stage"
	"github.com/nessalabs/nessa-video/internal/voice"
)

// Videos renders scripts to video. Its adapters are injected: a rasterizer
// that is safe for concurrent use, a text measurer and an encoder factory.
type Videos struct {
	Scale      *float64 // nil keeps the dimensions authored in the script
	Raster     render.Rasterizer
	Measure    layout.Measurer
	NewEncoder func(w io.Writer, o encode.Options) (encode.Encoder, error)
	Workers    int // zero uses automatic parallelism; positive caps raster workers and encoder threads
	CRF        float64
	Preset     string
	Dir        string          // where `file=` paths are read from; "" disables files
	Cycles     *cycles.Options // nil uses the native 3D renderer
	Soundtrack *Soundtrack

	// Narration. NewVoice builds the script's voice; EncodeAudio turns the
	// interleaved PCM into an audio track. Mute skips synthesized speech.
	NewVoice    func(spec *c.VoiceSpec) (voice.Voice, error)
	EncodeAudio func(pcm []int16, rate, channels int) (*encode.Audio, error)
	Mute        bool
	Log         func(msg string)
}

// RenderStats describes a finished render.
type RenderStats struct {
	Frames   int
	Duration time.Duration // length of the video
	Took     time.Duration // wall time spent
	Spoken   int           // narrated lines
}

// Render checks src and writes the encoded video to out. progress, if set,
// is called after each frame is encoded.
func (vs Videos) Render(src string, out io.Writer, progress func(done, total int)) (RenderStats, CheckReport, error) {
	return vs.RenderContext(context.Background(), src, out, progress)
}

func (vs Videos) RenderContext(ctx context.Context, src string, out io.Writer, progress func(done, total int)) (RenderStats, CheckReport, error) {
	start := time.Now()
	rep := CheckIn(src, vs.Dir)
	if !rep.OK {
		return RenderStats{}, rep, errors.New("the script has errors; run reel check")
	}
	if vs.Workers < 0 {
		return RenderStats{}, rep, errors.New("--workers must be zero (auto) or positive")
	}
	if err := rep.setOutputScale(vs.Scale); err != nil {
		return RenderStats{}, rep, err
	}
	v := rep.video
	st := &stage.Stage{Tokens: v.Tokens, Measure: vs.Measure, W: v.Width, H: v.Height}

	if v.Voice != nil && !vs.Mute && vs.EncodeAudio == nil {
		return RenderStats{}, rep, errors.New("this build cannot narrate; render with --mute")
	}
	if vs.Soundtrack != nil && vs.EncodeAudio == nil {
		return RenderStats{}, rep, errors.New("this build cannot encode a soundtrack")
	}
	plan, speech, err := rep.narratedPlan(ctx, vs.Mute, vs.NewVoice, vs.Log)
	if err != nil {
		return RenderStats{}, rep, err
	}
	lays := st.Layouts(plan)

	n := frameCount(plan.Total, v.FPS)
	var backgrounds []string
	if vs.Cycles != nil {
		dir, err := os.MkdirTemp("", "reel-cycles-*")
		if err != nil {
			return RenderStats{}, rep, err
		}
		defer os.RemoveAll(dir)
		backgrounds, err = renderWorlds(ctx, dir, plan, v.Width, v.Height, v.FPS, n, *vs.Cycles, vs.Log)
		if err != nil {
			return RenderStats{}, rep, err
		}
	}
	requested := min(vs.Workers, n)
	enc, err := vs.NewEncoder(out, encode.Options{Width: v.Width, Height: v.Height, FPS: v.FPS, CRF: vs.CRF, Preset: vs.Preset, Threads: requested})
	if err != nil {
		return RenderStats{}, rep, err
	}
	if vs.Soundtrack != nil {
		if _, ok := enc.(encode.AudioSink); !ok {
			enc.Close()
			return RenderStats{}, rep, errors.New("the selected encoder cannot write a soundtrack")
		}
	}

	workers := requested
	if workers == 0 {
		workers = min(n, runtime.NumCPU())
	}
	type result struct {
		i   int
		f   *encode.Frame
		err error
	}
	jobs := make(chan int)
	results := make(chan result, workers)
	slots := make(chan struct{}, workers*3) // bounds frames held in memory
	imgs := sync.Pool{New: func() any { return image.NewRGBA(image.Rect(0, 0, v.Width, v.Height)) }}
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				t := float64(i) / float64(v.FPS)
				sp, lt := plan.At(t)
				img := imgs.Get().(*image.RGBA)
				list := st.Frame(sp.Scene, lays[sp.Scene], sp.At(lt))
				err := ctx.Err()
				if err == nil && backgrounds != nil && backgrounds[i] != "" {
					list.WorldFrame, err = readWorldFrame(backgrounds[i])
				}
				if err == nil {
					err = vs.Raster.Rasterize(list, img)
				}
				f := encode.NewFrame(v.Width, v.Height)
				if err == nil {
					encode.ToI420(img, f)
				}
				imgs.Put(img)
				results <- result{i, f, err}
			}
		}()
	}
	go func() {
		for i := 0; i < n; i++ {
			slots <- struct{}{}
			if ctx.Err() != nil {
				<-slots
				break
			}
			jobs <- i
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	pending := map[int]*encode.Frame{}
	next := 0
	var firstErr error
	for r := range results {
		if r.err != nil && firstErr == nil {
			firstErr = r.err
		}
		pending[r.i] = r.f
		for f, ok := pending[next]; ok; f, ok = pending[next] {
			delete(pending, next)
			if firstErr == nil {
				if err := enc.Write(f); err != nil {
					firstErr = err
				}
			}
			encode.Release(f)
			<-slots
			next++
			if progress != nil {
				progress(next, n)
			}
		}
	}
	if firstErr == nil {
		firstErr = ctx.Err()
	}
	if (len(speech) > 0 || vs.Soundtrack != nil) && firstErr == nil {
		if sink, ok := enc.(encode.AudioSink); ok {
			var pcm []int16
			if len(speech) > 0 {
				pcm = mixNarration(plan, speech)
			}
			rate, channels := voice.Rate, 1
			if track := vs.Soundtrack; track != nil {
				pcm = track.Mix(pcm, float64(n)/float64(v.FPS))
				rate, channels = track.Rate, track.Channels
			}
			a, err := vs.EncodeAudio(pcm, rate, channels)
			if err != nil {
				firstErr = err
			} else {
				sink.SetAudio(a)
			}
		}
	}
	if err := enc.Close(); err != nil && firstErr == nil {
		firstErr = err
	}
	stats := RenderStats{Frames: n, Duration: time.Duration(float64(n) / float64(v.FPS) * float64(time.Second)), Took: time.Since(start), Spoken: len(speech)}
	return stats, rep, firstErr
}

// applySpeech records speech lengths and word timings on the say steps.
func applySpeech(v *c.Video, speech map[[2]int]voice.Spoken) {
	for k, s := range speech {
		st := &v.Scenes[k[0]].Steps[k[1]]
		st.Speech = s.Audio.Seconds()
		timed := s.Words
		if len(timed) == 0 { // the engine gave no timings: estimate them
			timed = voice.EstimateWordsFromAudio(voice.Plain(st.Spoken()), s.Audio)
		}
		st.Said = st.Said[:0]
		for _, w := range timed {
			st.Said = append(st.Said, c.SaidWord{Text: w.Text, Start: w.Start, End: w.End})
		}
		toneWords(st.Said, st.Spoken())
		if _, own := st.Lookup("speak"); !own {
			st.Words = alignWords(st.Text, timed)
		}
	}
}

// sayCount counts the say lines that will be spoken.
func sayCount(v *c.Video) int {
	n := 0
	for _, sc := range v.Scenes {
		for _, st := range sc.Steps {
			if st.Verb == "say" && strings.TrimSpace(voice.Plain(st.Spoken())) != "" {
				n++
			}
		}
	}
	return n
}

// speakAll narrates every say step, a few at a time.
func speakAll(ctx context.Context, v *c.Video, vo voice.Voice, log func(string)) (map[[2]int]voice.Spoken, error) {
	type job struct {
		key  [2]int
		text string
	}
	var jobs []job
	for i, sc := range v.Scenes {
		for j, st := range sc.Steps {
			if st.Verb == "say" {
				if t := strings.TrimSpace(voice.Plain(st.Spoken())); t != "" {
					jobs = append(jobs, job{[2]int{i, j}, t})
				}
			}
		}
	}
	if log != nil && len(jobs) > 0 {
		log(fmt.Sprintf("speaking %d lines", len(jobs)))
	}
	out := map[[2]int]voice.Spoken{}
	var mu sync.Mutex
	var firstErr error
	sem := make(chan struct{}, 2) // hosted voices limit parallel requests
	var wg sync.WaitGroup
	for _, jb := range jobs {
		wg.Add(1)
		sem <- struct{}{}
		go func(jb job) {
			defer wg.Done()
			defer func() { <-sem }()
			s, err := vo.Speak(ctx, jb.text)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstErr == nil {
					firstErr = fmt.Errorf("narrating %q: %w", jb.text, err)
				}
				return
			}
			out[jb.key] = s
		}(jb)
	}
	wg.Wait()
	return out, firstErr
}

// mixNarration places each spoken line at its cue on one track.
func mixNarration(p *motion.Plan, speech map[[2]int]voice.Spoken) []int16 {
	n := int(math.Ceil(p.Total * voice.Rate))
	mix := make([]int32, n)
	for _, cue := range p.Narration() {
		s := speech[[2]int{cue.Scene, cue.Step}].Audio
		at := int(cue.At * voice.Rate)
		for i, v := range s {
			if at+i >= n {
				break
			}
			mix[at+i] += int32(v)
		}
	}
	out := make([]int16, n)
	for i, v := range mix {
		out[i] = int16(max(-32768, min(32767, v)))
	}
	return out
}

// alignWords times each word of a caption from the voice's word timings.
// Words are matched in order ignoring case and punctuation; a caption word
// the voice did not say exactly (a number read out, say) takes the time
// between its neighbours. It returns nil if too little matches.
func alignWords(caption string, spoken []voice.Word) []c.WordTime {
	words := strings.Fields(voice.Plain(caption))
	if len(words) == 0 || len(spoken) == 0 {
		return nil
	}
	norm := func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return unicode.ToLower(r)
			}
			return -1
		}, s)
	}
	out := make([]c.WordTime, len(words))
	found := make([]bool, len(words))
	j, matched := 0, 0
	for i, w := range words {
		nw := norm(w)
		for k := j; k < len(spoken) && k < j+4; k++ {
			if norm(spoken[k].Text) == nw {
				out[i] = c.WordTime{Start: spoken[k].Start, End: spoken[k].End}
				found[i] = true
				matched++
				j = k + 1
				break
			}
		}
	}
	if matched*2 < len(words) {
		return nil
	}
	// fill unmatched words between their matched neighbours
	end := spoken[len(spoken)-1].End
	for i := range out {
		if found[i] {
			continue
		}
		lo, hi := 0.0, end
		if i > 0 {
			lo = out[i-1].End
		}
		for k := i + 1; k < len(out); k++ {
			if found[k] {
				hi = out[k].Start
				break
			}
		}
		out[i] = c.WordTime{Start: lo, End: max(lo, hi)}
		found[i] = true
	}
	return out
}

// toneWords gives each said word the {tone:…} its word has in the spoken
// text. Words are matched in order, ignoring case and punctuation, so a
// voice that says a word differently only loses that word's tone.
func toneWords(said []c.SaidWord, spoken string) {
	words := strings.Fields(voice.Plain(spoken))
	tones := markup.WordTones(strings.ReplaceAll(spoken, "`", ""))
	if len(tones) != len(words) {
		return
	}
	any := false
	for _, t := range tones {
		any = any || t != ""
	}
	if !any {
		return
	}
	norm := func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return unicode.ToLower(r)
			}
			return -1
		}, s)
	}
	j := 0
	for i := range said {
		nw := norm(said[i].Text)
		for k := j; k < len(words) && k < j+4; k++ {
			if norm(words[k]) == nw {
				said[i].Tone = tones[k]
				j = k + 1
				break
			}
		}
	}
}

func frameCount(seconds float64, fps int) int { return max(1, int(seconds*float64(fps)+0.5)) }

package composition

import (
	"github.com/nessalabs/nessa-video/internal/markup"
	"strings"
	"time"
	"unicode"

	"github.com/nessalabs/nessa-video/internal/diag"
	"github.com/nessalabs/nessa-video/internal/selector"
	"github.com/nessalabs/nessa-video/scene3d"
)

// Video is the aggregate root: one script, its scenes and its style rules.
type Video struct {
	Title         string
	Width, Height int
	FPS           int
	Theme         string
	Tokens        map[string]string // theme tokens after extends and script overrides
	Rules         []*Rule           // theme and script rules, in cascade order
	Scenes        []*Scene
	Voice         *VoiceSpec // narration voice; nil means captions only
}

// VoiceSpec is the narration voice a script asks for: `voice ENGINE ID model=…`.
type VoiceSpec struct {
	Engine, ID, Model string
	// Tune holds delivery settings: stability, similarity, style, speed.
	Tune map[string]float64
}

// Scene is one shot. Root holds what is on screen, including elements
// carried over from the previous scene. Steps say what happens, in order.
type Scene struct {
	TalkEmotion string         // Nonempty when a rig follows the scene’s say clock.
	World       *scene3d.World // scene-local 3D backdrop
	Name        string
	Heading     string        // optional sticky heading from `scene name "Heading"`
	Duration    time.Duration // 0 means automatic
	Root        *Element
	Steps       []Step
	Pos         diag.Pos
}

type Sound struct {
	Path                  string
	Start, Gain, Duration float64
	FadeIn, FadeOut       float64
	Loop, Across          bool
	Pos                   diag.Pos
}

// Step is one thing that happens during a scene: a state change, an exit,
// a camera move, a caption. The motion context gives steps their timing.
type Step struct {
	Sound  *Sound
	Verb   string
	Target *selector.Selector // nil for steps without a target, like wait or say
	Args   []string
	Text   string
	Decls  []Decl
	With   bool   // starts together with the previous step
	Hook   string // "arrive" or "reply" for indented hooks under send
	Pos    diag.Pos
	// NoText marks a set step that changes only properties (tone=,
	// outline=), not the element's text.
	NoText bool

	// Speech is the narration length in seconds for a say step, filled in
	// once the voice has spoken it; 0 means it is estimated from the words.
	Speech float64
	// Words times each word of the caption as it is spoken, by caption word
	// index; nil when the spoken words differ from the caption.
	Words []WordTime
	// Said times each spoken word of a say step, in seconds from the
	// line's start: from the voice when it reports timings, otherwise
	// estimated. Steps with on= start at these words.
	Said           []SaidWord
	EstimatedWords bool
	MomentRef      string
	MomentOffset   float64
}

// WordTime is when one caption word is spoken, in seconds from the line's start.
type WordTime struct{ Start, End float64 }

// SaidWord is one spoken word and when it is said.
type SaidWord struct {
	Text       string
	Start, End float64
	Tone       string // the word's {tone:…} in the spoken text, or ""
}

// SpokenWords splits narration into words the way on= matches them:
// lower case, letters and digits only, ==marks== and punctuation dropped.
func SpokenWords(s string) []string {
	var out []string
	for _, f := range strings.Fields(markup.Strip(s)) {
		w := strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return unicode.ToLower(r)
			}
			return -1
		}, f)
		if w != "" {
			out = append(out, w)
		}
	}
	return out
}

// FindWords returns the index of the first word of phrase in words, or -1.
func FindWords(words []string, phrase string) int {
	p := SpokenWords(phrase)
	if len(p) == 0 {
		return -1
	}
	for i := 0; i+len(p) <= len(words); i++ {
		match := true
		for j := range p {
			if words[i+j] != p[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// Spoken returns what a say step reads aloud: its speak= text, or its caption.
func (s Step) Spoken() string {
	if v, ok := s.Lookup("speak"); ok {
		return v
	}
	return s.Text
}

// Lookup returns a step declaration value.
func (s Step) Lookup(key string) (string, bool) {
	for i := len(s.Decls) - 1; i >= 0; i-- {
		if s.Decls[i].Key == key {
			return s.Decls[i].Value, true
		}
	}
	return "", false
}

// Style applies the cascade to every scene.
func (v *Video) Style() {
	for _, s := range v.Scenes {
		Cascade(s.Root, v.Rules)
	}
}

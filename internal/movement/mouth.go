package movement

// MouthShape weights the visible speech articulators from zero to one.
type MouthShape struct {
	Open, Wide, Round, Close, Bite, Tongue float64
}

// SpeechWord places spoken text on the local performance clock in seconds.
type SpeechWord struct {
	Text       string
	Start, End float64
}

// IsEmotion reports whether a named performance has facial cues.
func IsEmotion(name string) bool { _, ok := emotionPerformances[name]; return ok }

// SpeechRole keeps speech channels on the head and its children. The torso
// and extremities keep the actor's independent breathing performance.
func SpeechRole(b Bone) bool { return b.Name == "head" || b.Parent == "head" }

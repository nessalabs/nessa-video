package scene3d

// GameConfig describes the web simulation. Entities refer to ranges in the
// ordinary instance export, preserving mesh sharing and individual rig labels.
type GameConfig struct {
	Wind   float64
	Rules  string `json:",omitempty"`
	Target int    `json:",omitempty"`
	Hint   string `json:",omitempty"`
	// Moves lists allowed special moves in authored order. Omission keeps environment defaults.
	Moves []string `json:",omitempty"`
	// Parts preserves the authored order of compose declarations and event handlers.
	Parts []map[string]string `json:",omitempty"`
	// Route lists ordered entity IDs. Deadline is measured in seconds.
	Route    []string `json:",omitempty"`
	Laps     int      `json:",omitempty"`
	Lives    int      `json:",omitempty"`
	Deadline float64  `json:",omitempty"`
	// Impacts maps lexically sorted surface or asset pairs (metal/wood) to sounds.
	Impacts map[string]string `json:",omitempty"`
	// Cues maps game events to replacement sounds or mute.
	Cues map[string]string `json:",omitempty"`
	// Ability parameters carry the selected value, minimum, maximum and UI step.
	Abilities                          map[string]map[string][4]float64 `json:",omitempty"`
	Follow                             string
	Environment                        string
	Seed                               int
	Speed, Jump, Drive, Glide, Gravity float64
	Entities                           []GameEntity
}
type BotSettings struct {
	Aggression, Accuracy, Reaction float64
}

type BotProfile struct {
	Difficulty string
	BotSettings
	Presets map[string]BotSettings
}

type GameEntity struct {
	Bot          *BotProfile `json:",omitempty"`
	WindResponse *float64    `json:",omitempty"`
	Material     string      `json:",omitempty"`
	Mass         float64     `json:",omitempty"`
	ID           string
	Role, Name   string
	First, Count int
	Low, High    Vec
}

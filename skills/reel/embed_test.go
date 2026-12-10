package skill_test

import (
	"testing"

	skill "github.com/nessalabs/nessa-video/skills/reel"
)

func TestEmbeddedSkillFiles(t *testing.T) {
	for _, name := range []string{
		"SKILL.md",
		"references/quick.md",
		"references/language.md",
	} {
		b, err := skill.Files.ReadFile(name)
		if err != nil {
			t.Errorf("ReadFile(%q) failed: %v", name, err)
			continue
		}
		if len(b) == 0 {
			t.Errorf("ReadFile(%q) returned empty content", name)
		}
	}
}

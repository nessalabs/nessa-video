package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestFloatUsageWithoutOpeningWindow(t *testing.T) {
	var out, errs bytes.Buffer
	if code := floatCmd([]string{"--help"}, &out, &errs); code != 0 || !strings.Contains(out.String(), "--timeout") {
		t.Fatalf("help returned %d: %s%s", code, &out, &errs)
	}
	for _, args := range [][]string{nil, {"--timeout", "-2s", "engine.reel"}, {"--timeout", "soon", "engine.reel"}, {"a.reel", "b.reel"}} {
		errs.Reset()
		if code := floatCmd(args, &out, &errs); code != 2 || errs.Len() == 0 {
			t.Errorf("invalid arguments %q returned %d: %s", args, code, &errs)
		}
	}
}

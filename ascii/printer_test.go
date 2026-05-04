package ascii

import (
	"strings"
	"testing"
)

// go test runs with working directory = ascii/, so path goes up one level to reach banner/.
const testBannerPath = "../banner/standard.txt"

func TestLoad(t *testing.T) {
	chars, err := Load(testBannerPath)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if len(chars) != 95 {
		t.Errorf("expected 95 chars, got %d", len(chars))
	}
	for c, glyphs := range chars {
		if len(glyphs) != CharHeight {
			t.Errorf("char %q: expected %d lines, got %d", c, CharHeight, len(glyphs))
		}
	}
}

func TestRenderEmpty(t *testing.T) {
	chars, _ := Load(testBannerPath)
	out := Render(chars, "")
	if out != "" {
		t.Errorf("expected empty output for empty input, got %q", out)
	}
}

func TestRenderNewlineOnly(t *testing.T) {
	chars, _ := Load(testBannerPath)
	// Pass a real newline — same as what main.go delivers after its ReplaceAll.
	out := Render(chars, "\n")
	if out != "\n" {
		t.Errorf("expected single newline, got %q", out)
	}
}

func TestRenderHello(t *testing.T) {
	chars, _ := Load(testBannerPath)
	out := Render(chars, "hello")
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != CharHeight {
		t.Errorf("expected %d lines, got %d", CharHeight, len(lines))
	}
}

func TestRenderNewlineSplit(t *testing.T) {
	chars, _ := Load(testBannerPath)
	// Real newline between Hello and There — mirrors what main.go passes to Render.
	out := Render(chars, "Hello\nThere")
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != CharHeight*2 {
		t.Errorf("expected %d lines, got %d", CharHeight*2, len(lines))
	}
}

func TestRenderDoubleNewline(t *testing.T) {
	chars, _ := Load(testBannerPath)
	out := Render(chars, "Hello\n\nThere")
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != CharHeight*2+1 {
		t.Errorf("expected %d lines, got %d", CharHeight*2+1, len(lines))
	}
}
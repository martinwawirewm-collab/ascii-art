package ascii

import (
	"os"
	"strings"
)

const CharHeight = 8

// Load reads a banner file and returns a map of rune -> 8 glyph lines.
func Load(filename string) (map[rune][]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")

	chars := make(map[rune][]string)
	for c := rune(32); c <= rune(126); c++ {
		start := (int(c)-32)*(CharHeight+1) + 1
		end := start + CharHeight
		if end > len(lines) {
			break
		}
		chars[c] = lines[start:end]
	}
	return chars, nil
}

// Render builds the ASCII art string from a pre-loaded char map and input.
// Input is split on real newline characters (\n).
// main.go is responsible for converting the shell's literal \n into real newlines
// before calling Render.
func Render(chars map[rune][]string, input string) string {
	if input == "" {
		return ""
	}

	inputLines := strings.Split(input, "\n")

	var sb strings.Builder

	for i, line := range inputLines {
		if line == "" {
			// Empty segment — write a blank line, but not after the last segment.
			if i < len(inputLines)-1 {
				sb.WriteString("\n")
			}
			continue
		}
		for row := 0; row < CharHeight; row++ {
			for _, c := range line {
				if c < 32 || c > 126 {
					continue
				}
				if glyphs, ok := chars[c]; ok {
					sb.WriteString(glyphs[row])
				}
			}
			sb.WriteString("\n")
		}
	}
	return sb.String()
}
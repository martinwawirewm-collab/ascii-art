package ascii

import (
	"os"
	"strings"
)

const CharHeight = 8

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

func Render(chars map[rune][]string, input string) string {
	var sb strings.Builder
	inputLines := strings.Split(input, "\n")

	for i, line := range inputLines {
		if line == "" {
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
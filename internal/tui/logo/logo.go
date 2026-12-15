// Package logo parses the SLV character-art logo and renders its animations.
package logo

import (
	"fmt"
	"os"
	"strings"
)

const (
	toneEmpty  = 0
	toneAccent = 1
	toneGray   = 2

	revealFrontWindow = 0.14
	shimmerBandWidth  = 0.18
)

func noColor() bool {
	return strings.TrimSpace(os.Getenv("NO_COLOR")) != ""
}

func paletteColors() (finalAccentColor, finalGrayColor, frontAccentColor, frontGrayColor, shineAccentColor, shineGrayColor int) {
	if noColor() {
		return 0xffffff, 0xa8adb0, 0xffffff, 0xffffff, 0xffffff, 0xffffff
	}
	return 0x9d3a4f, 0x4f5559, 0xd97b93, 0x8a9297, 0xe8a2b2, 0x9aa3a8
}

// Cell holds one character of the logo grid.
type Cell struct {
	Ch       rune
	Tone     int
	Progress float64
}

// Grid is the parsed logo.
type Grid struct {
	Rows  int
	Width int
	Cells [][]Cell
}

// Parse converts the raw character art into a Grid.
func Parse(art string) *Grid {
	lines := strings.Split(art, "\n")
	width := 0
	for _, line := range lines {
		rows := []rune(line)
		if len(rows) > width {
			width = len(rows)
		}
	}
	rows := len(lines)
	maxRow := float64(rows - 1)
	maxCol := float64(width - 1)
	if maxRow <= 0 {
		maxRow = 1
	}
	if maxCol <= 0 {
		maxCol = 1
	}
	cells := make([][]Cell, rows)
	for r, line := range lines {
		runes := []rune(line)
		row := make([]Cell, width)
		rowNorm := float64(r) / maxRow
		for c := 0; c < width; c++ {
			if c >= len(runes) {
				row[c] = Cell{Ch: ' '}
				continue
			}
			ch := runes[c]
			colNorm := float64(c) / maxCol
			switch ch {
			case '▓':
				row[c] = Cell{
					Ch:       ch,
					Tone:     toneAccent,
					Progress: 0.78*colNorm + 0.22*rowNorm,
				}
			case '░', '▒':
				row[c] = Cell{
					Ch:       ch,
					Tone:     toneGray,
					Progress: 0.78*(1-colNorm) + 0.22*(1-rowNorm),
				}
			default:
				row[c] = Cell{Ch: ch}
			}
		}
		cells[r] = row
	}
	return &Grid{Rows: rows, Width: width, Cells: cells}
}

func styleTag(hex int) string {
	return fmt.Sprintf("[#%06x]", hex)
}

func (g *Grid) render(styleFor func(r, c int, cell Cell) (rune, int, bool)) string {
	var b strings.Builder
	for r := 0; r < g.Rows; r++ {
		currentColor := -1
		for c := 0; c < g.Width; c++ {
			cell := g.Cells[r][c]
			ch, color, styled := styleFor(r, c, cell)
			if !styled {
				color = -1
			}
			if color != currentColor {
				if currentColor != -1 {
					b.WriteString("[-]")
				}
				if color != -1 {
					b.WriteString(styleTag(color))
				}
				currentColor = color
			}
			b.WriteRune(ch)
		}
		if currentColor != -1 {
			b.WriteString("[-]")
		}
		if r < g.Rows-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// FinalText returns the completed logo in its final colors.
func (g *Grid) FinalText() string {
	finalAccent, finalGray, _, _, _, _ := paletteColors()
	return g.render(func(_, _ int, cell Cell) (rune, int, bool) {
		switch cell.Tone {
		case toneAccent:
			return cell.Ch, finalAccent, true
		case toneGray:
			return cell.Ch, finalGray, true
		default:
			if cell.Ch == 0 {
				return ' ', 0, false
			}
			return cell.Ch, 0, false
		}
	})
}

// RevealFrame renders the logo as both tones fill in from opposite directions.
func (g *Grid) RevealFrame(progress float64) string {
	finalAccent, finalGray, frontAccent, frontGray, _, _ := paletteColors()
	return g.render(func(_, _ int, cell Cell) (rune, int, bool) {
		if cell.Tone == toneEmpty || cell.Progress > progress {
			return ' ', 0, false
		}
		hot := progress < 1.0 && progress-cell.Progress < revealFrontWindow
		switch cell.Tone {
		case toneAccent:
			if hot {
				return cell.Ch, frontAccent, true
			}
			return cell.Ch, finalAccent, true
		case toneGray:
			if hot {
				return cell.Ch, frontGray, true
			}
			return cell.Ch, finalGray, true
		}
		return ' ', 0, false
	})
}

// ShimmerFrame renders the logo with a soft highlight band at center
// (0 = top-left corner, 1 = bottom-right corner).
func (g *Grid) ShimmerFrame(center float64) string {
	finalAccent, finalGray, _, _, shineAccent, shineGray := paletteColors()
	maxRow := float64(g.Rows - 1)
	maxCol := float64(g.Width - 1)
	if maxRow <= 0 {
		maxRow = 1
	}
	if maxCol <= 0 {
		maxCol = 1
	}
	return g.render(func(r, c int, cell Cell) (rune, int, bool) {
		if cell.Tone == toneEmpty {
			if cell.Ch == 0 {
				return ' ', 0, false
			}
			return cell.Ch, 0, false
		}
		coord := 0.78*(float64(c)/maxCol) + 0.22*(float64(r)/maxRow)
		base := finalAccent
		shine := shineAccent
		if cell.Tone == toneGray {
			base = finalGray
			shine = shineGray
		}
		dist := coord - center
		if dist < 0 {
			dist = -dist
		}
		if dist < shimmerBandWidth {
			strength := 1 - dist/shimmerBandWidth
			// Ease the highlight so the edges of the band are gentle.
			strength = strength * strength * 0.85
			return cell.Ch, blendHex(base, shine, strength), true
		}
		return cell.Ch, base, true
	})
}

func blendHex(base, shine int, t float64) int {
	if t <= 0 {
		return base
	}
	if t >= 1 {
		return shine
	}
	br, bg, bb := (base>>16)&0xff, (base>>8)&0xff, base&0xff
	sr, sg, sb := (shine>>16)&0xff, (shine>>8)&0xff, shine&0xff
	lerp := func(x, y int) int {
		return int(float64(x)*(1-t) + float64(y)*t + 0.5)
	}
	return lerp(br, sr)<<16 | lerp(bg, sg)<<8 | lerp(bb, sb)
}

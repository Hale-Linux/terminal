package palette

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/Hale-Linux/brand"
)

func bright(i int) string { return "bright " + Names[i] }

func TestEverythingWrittenCanBeRead(t *testing.T) {
	for _, p := range Both() {
		inks := map[string]brand.Color{"text": p.Ink, "dim": p.Quiet, "cursor": p.Cursor}
		for i := range Names {
			inks[bright(i)] = p.Bright[i]
			if i > 0 || p.File == "gunduz" { // black is a background at night
				inks[Names[i]] = p.Normal[i]
			}
		}
		for name, c := range inks {
			if got := brand.Contrast(c, p.Paper); got < Text {
				t.Errorf("%s: %s %s on the paper has a contrast of %.2f", p.File, name, c.Hex(), got)
			}
		}
		// Selected text keeps its colour; for a moment 3 is enough.
		for name, c := range inks {
			if got := brand.Contrast(c, p.Selection()); got < 3 {
				t.Errorf("%s: selected %s %s has a contrast of %.2f", p.File, name, c.Hex(), got)
			}
		}
	}
}

// Bars in programs like htop and nano are written in black on a colour.
func TestTextOnColour(t *testing.T) {
	night := Both()[0]
	for i := 1; i < 8; i++ {
		if got := brand.Contrast(night.Normal[0], night.Normal[i]); got < Text {
			t.Errorf("black on %s: %.2f", Names[i], got)
		}
	}
	if got := brand.Contrast(night.Ink, night.Normal[0]); got < 7 {
		t.Errorf("text on black: %.2f", got)
	}
}

func TestColoursCanBeToldApart(t *testing.T) {
	for _, p := range Both() {
		for i := 1; i < 7; i++ {
			for k := i + 1; k < 7; k++ {
				if d := apart(p.Normal[i], p.Normal[k]); d < 0.055 {
					t.Errorf("%s: %s and %s are only %.3f apart", p.File, Names[i], Names[k], d)
				}
			}
			if d := apart(p.Normal[i], p.Bright[i]); d < 0.03 {
				t.Errorf("%s: %s is only %.3f from its bright variant", p.File, Names[i], d)
			}
		}
		// A suggestion must not look like something that was typed.
		if d := apart(p.Bright[0], p.Ink); d < 0.2 {
			t.Errorf("%s: suggestions are only %.3f from text", p.File, d)
		}
	}
}

// The colours of the brand come through unchanged, so that red here is the red of the desktop.
func TestFamily(t *testing.T) {
	m := brand.Load().Moods
	for i, want := range []brand.Mood{m.Night, m.Day} {
		p := Both()[i]
		if p.Normal[1] != want.Red || p.Normal[2] != want.Green || p.Normal[3] != want.Orange || p.Ink != want.Text {
			t.Errorf("%s has left the family: %s %s %s", p.File, p.Normal[1].Hex(), p.Normal[2].Hex(), p.Normal[3].Hex())
		}
	}
}

func TestFile(t *testing.T) {
	for _, p := range Both() {
		b := string(p.Alacritty())
		if n := strings.Count(b, "#"); n != 1+8+12+16 {
			t.Errorf("%s: %d times #", p.File, n)
		}
		if strings.Contains(b, "#000000") {
			t.Errorf("%s has a colour that was forgotten", p.File)
		}
	}
}

// The tokens inside vendor/ are a copy. Next to the brand repository it can be compared.
func TestTokensAreUpToDate(t *testing.T) {
	now, err := os.ReadFile("../../../brand/tokens.json")
	if err != nil {
		t.Skip("the brand repository is not here")
	}
	if !bytes.Equal(now, brand.Raw()) {
		t.Error("vendor/ holds old tokens: run go mod vendor")
	}
}

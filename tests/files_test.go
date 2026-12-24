package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Hale-Linux/terminal/palette"
)

func read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Bash and the others ask like fish does.
func TestPromptOfSudoInOtherShells(t *testing.T) {
	for env, want := range map[string]string{
		"LANG=tr_TR.UTF-8":                    "◔ Bu iş yönetici izni istiyor. Parolan: ",
		"LANG=en_US.UTF-8":                    "◔ This needs administrator rights. Your password: ",
		"LANG=tr_TR.UTF-8 LC_ALL=en_US.UTF-8": "◔ This needs administrator rights. Your password: ",
		"LANG=en_US.UTF-8 LANGUAGE=tr:en":     "◔ Bu iş yönetici izni istiyor. Parolan: ",
		"LANG=tr_TR.UTF-8 TERM=linux":         "Bu iş yönetici izni istiyor. Parolan: ",
		"SUDO_PROMPT= LANG=tr_TR.UTF-8":       "",
	} {
		c := exec.Command("/bin/sh", "-euc", `. ../sudo/sudo-hale.sh; printf %s "$SUDO_PROMPT"`)
		c.Env = strings.Fields(env)
		if out, err := c.CombinedOutput(); err != nil || string(out) != want {
			t.Errorf("%s: %q (%v), want %q", env, out, err, want)
		}
	}
	config := read(t, "../internal/shell/hale.fish")
	asked := regexp.MustCompile(`SUDO_PROMPT='(.*) '`).FindAllStringSubmatch(read(t, "../sudo/sudo-hale.sh"), -1)
	if len(asked) != 2 {
		t.Errorf("found %q", asked)
	}
	for _, words := range asked {
		if !strings.Contains(config, "'"+words[1]+"'") {
			t.Errorf("fish does not ask: %s", words[1])
		}
	}
}

func TestSudoers(t *testing.T) {
	visudo, err := exec.LookPath("visudo")
	if err != nil {
		if visudo = "/usr/sbin/visudo"; exec.Command(visudo, "-V").Run() != nil {
			t.Skip("visudo is not installed")
		}
	}
	if out, err := exec.Command(visudo, "-cf", "../sudo/50-hale").CombinedOutput(); err != nil {
		t.Errorf("%s", out)
	}
}

func TestDesktopFiles(t *testing.T) {
	validate, err := exec.LookPath("desktop-file-validate")
	if err != nil {
		t.Skip("desktop-file-validate is not installed")
	}
	files, _ := filepath.Glob("../applications/*.desktop")
	if len(files) < 2 {
		t.Fatalf("only %v", files)
	}
	if out, err := exec.Command(validate, files...).CombinedOutput(); err != nil || len(out) > 0 {
		t.Errorf("%s", out)
	}
}

// The settings, the palettes and the program that switches them have to agree about the names.
func TestNamesOfThePalettes(t *testing.T) {
	settings, make := read(t, "../alacritty/alacritty.toml"), read(t, "../Makefile")
	if !strings.Contains(settings, `import = ["/usr/share/hale/alacritty/hale.toml", "/usr/share/hale/alacritty/gece.toml", "~/.local/state/hale/alacritty.toml"]`) {
		t.Error("the settings do not import the window, the night palette and the file of hale-mood")
	}
	// Whatever stands in the importing file wins over what it imports, also over the design of a person.
	if regexp.MustCompile(`(?m)^\[(window|font|cursor|colors)`).MatchString(settings) {
		t.Error("the settings hold more than imports: no design could change it")
	}
	if !strings.Contains(make, "alacritty/hale.toml") {
		t.Error("the look of the window is not installed")
	}
	for _, p := range palette.Both() {
		if !strings.Contains(make, "build/alacritty/"+p.File+".toml") {
			t.Errorf("%s is not installed", p.File)
		}
	}
}

// Alacritty compares the sign and exactly the keys that are held. On a Turkish Q keyboard + is Shift and 4: there
// the text could be made smaller, but not larger again.
func TestTextCanBeEnlargedOnEveryKeyboard(t *testing.T) {
	keys := read(t, "../alacritty/hale.toml")
	for _, held := range []string{"Control", "Control|Shift"} {
		if !strings.Contains(keys, `{ key = "Plus", mods = "`+held+`", action = "IncreaseFontSize" }`) {
			t.Errorf("%s and + do nothing", held)
		}
	}
}

// Package tests runs the settings in the real programs.
//
// HALE_FISH says how to start fish, for example "/usr/bin/fish". The functions need fish 4.3.
package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/Hale-Linux/terminal/internal/shell"
)

type fish struct {
	t       *testing.T
	command []string
	home    string
}

func start(t *testing.T) fish {
	t.Helper()
	f := fish{t: t, command: strings.Fields(os.Getenv("HALE_FISH")), home: t.TempDir()}
	if len(f.command) == 0 {
		f.command = []string{"fish"}
	}
	out, err := exec.Command(f.command[0], append(f.command[1:], "--version")...).Output()
	v := regexp.MustCompile(`version (\d+)\.(\d+)`).FindStringSubmatch(string(out))
	if err != nil || v == nil {
		t.Skip("fish is not here, set HALE_FISH")
	}
	major, _ := strconv.Atoi(v[1])
	minor, _ := strconv.Atoi(v[2])
	if major < 4 || major == 4 && minor < 3 {
		t.Skipf("fish %s.%s is too old", v[1], v[2])
	}
	return f
}

// run executes a script with our functions and returns what it printed, colours left out.
func (f fish) run(env, script string) string {
	f.t.Helper()
	return regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(f.raw(env, script), "")
}

func (f fish) raw(env, script string) string {
	f.t.Helper()
	functions, err := filepath.Abs("../fish")
	if err != nil {
		f.t.Fatal(err)
	}
	args := append(f.command[1:], "--no-config", "-c", "set -p fish_function_path "+functions+"\n"+script)
	c := exec.Command(f.command[0], args...)
	c.Dir = f.home
	c.Env = append([]string{"HOME=" + f.home, "PATH=/usr/bin:/bin", "TERM=alacritty", "LANG=C.UTF-8"}, strings.Fields(env)...)
	out, err := c.CombinedOutput()
	if _, ended := err.(*exec.ExitError); err != nil && !ended {
		f.t.Fatal(err)
	}
	return string(out)
}

func (f fish) write(name, text string) {
	f.t.Helper()
	path := filepath.Join(f.home, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func TestSyntax(t *testing.T) {
	f := start(t)
	files, _ := filepath.Glob("../fish/*.fish")
	if len(files) < 6 {
		t.Fatal("where are the functions?")
	}
	for _, name := range append(files, "../internal/shell/hale.fish") {
		if out, err := exec.Command(f.command[0], append(f.command[1:], "--no-execute", name)...).CombinedOutput(); err != nil {
			t.Errorf("%s: %s", name, out)
		}
	}
}

func TestResult(t *testing.T) {
	f := start(t)
	for args, want := range map[string][2]string{
		"0 0":         {"", ""},
		"0 4999":      {"", ""},
		"0 5000":      {"whole||5 s", "whole||5 sn"},
		"2 0":         {"broken|error 2", "broken|hata 2"},
		"127 0":       {"broken|not found", "broken|bulunamadı"},
		"130 72500":   {"stopped|stopped|1 min 12 s", "stopped|durduruldu|1 dk 12 sn"},
		"139 3725000": {"broken|crashed|1 h 2 min", "broken|çöktü|1 sa 2 dk"},
		"141 0":       {"", ""},
		"'' ''":       {"", ""},
	} {
		for i, language := range []string{"", "set -g __hale_tr;"} {
			got := strings.ReplaceAll(strings.TrimSuffix(f.run("", language+"__hale_result "+args), "\n"), "\n", "|")
			if got != want[i] {
				t.Errorf("%s: %q, want %q", args, got, want[i])
			}
		}
	}
}

func TestFolder(t *testing.T) {
	f := start(t)
	long := "bir/iki/üç/dört/beş"
	f.write(long+"/x", "")
	f.write("tuhaf\x1b]0;evil\a ad/x", "")
	for _, c := range []struct{ script, want string }{
		{"cd /; __hale_folder", "\n/\n"},
		{"cd /usr/share; __hale_folder", "/usr/\nshare\n"},
		{"cd /usr; __hale_folder", "/\nusr\n"},
		{"__hale_folder", "\n~\n"},
		{"set COLUMNS 200; cd " + long + "; __hale_folder", "~/bir/iki/üç/dört/\nbeş\n"},
		{"set COLUMNS 30; cd " + long + "; __hale_folder", "~/…/üç/dört/\nbeş\n"},
		{"cd tuhaf*; __hale_folder", "~/\ntuhaf?]0;evil? ad\n"},
		// The home of a person on Hale has two names. PWD cannot be set, so the other one is.
		{"set HOME (string replace -r '^' /var/home/ deniz); function __pwd; end; __hale_folder", ""},
	} {
		if got := f.run("", c.script); c.want != "" && got != c.want {
			t.Errorf("%s: %q, want %q", c.script, got, c.want)
		}
	}
}

func TestBranch(t *testing.T) {
	f := start(t)
	f.write("a/.git/HEAD", "ref: refs/heads/yeni/özellik\n")
	f.write("a/deep/er/x", "")
	f.write("single/.git/HEAD", "4b825dc642cb6eb9a060e54bf8d69288fbee4904\n")
	f.write("a/.git/worktrees/w/HEAD", "ref: refs/heads/w\n")
	f.write("w/.git", "gitdir: "+f.home+"/a/.git/worktrees/w\n")
	f.write("a/sub/.git", "gitdir: ../.git/modules/sub\n")
	f.write("a/.git/modules/sub/HEAD", "ref: refs/heads/s\n")
	f.write("bad/.git/HEAD", "ref: refs/heads/x\x1b]0;evil\a\n")
	f.write("empty/.git/x", "")
	for folder, want := range map[string]string{
		"a": "yeni/özellik\n", "a/deep/er": "yeni/özellik\n", "single": "4b825dc\n", "w": "w\n", "a/sub": "s\n",
		"bad": "x?]0;evil?\n", "empty": "", ".": "",
	} {
		if got := f.run("", "cd "+folder+"; __hale_branch"); got != want {
			t.Errorf("%s: %q, want %q", folder, got, want)
		}
	}
}

func TestPrompt(t *testing.T) {
	f := start(t)
	f.write("proje/.git/HEAD", "ref: refs/heads/main\n")
	for _, c := range []struct{ script, want string }{
		{"set -g __hale_code 0; set -g __hale_time 0; fish_prompt", "○ "},
		{"set -g __hale_code 2; set -g __hale_time 0; fish_prompt", "hata 2\n◌ "},
		{"set -g __hale_code 2; set -g __hale_time 0; fish_prompt --final-rendering", "hata 2\n○ "},
		{"cd proje; set -g __hale_code 0; set -g __hale_time 61000; fish_prompt", "~/proje  main  1 dk 1 sn\n○ "},
		{"cd /usr/share; set -g __hale_code 130; set -g __hale_time 0; fish_prompt", "/usr/share  durduruldu\n○ "},
		{"set TERM linux; set -g __hale_code 2; set -g __hale_time 0; fish_prompt", "hata 2\no "},
	} {
		if os.Geteuid() == 0 { // for root the prompt says so
			c.want = "yönetici  " + c.want
			if c.want == "yönetici  ○ " {
				c.want = "yönetici\n○ "
			}
		}
		if got := f.run("", "set -g __hale_tr;"+c.script); got != c.want {
			t.Errorf("%s: %q, want %q", c.script, got, c.want)
		}
	}
}

// The design of a person can choose another shape of the prompt. Whatever the file holds, there is a prompt.
func TestShapesOfThePrompt(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("for root the prompt says so")
	}
	f := start(t)
	f.write("proje/.git/HEAD", "ref: refs/heads/main\n")
	broken := "cd proje; set -g __hale_code 2; set -g __hale_time 0; fish_prompt"
	calm := "set -g __hale_code 0; set -g __hale_time 0; fish_prompt"
	for _, c := range []struct{ wish, script, want string }{
		{"hale\n", broken, "~/proje  main  hata 2\n◌ "},
		{"short\n", broken, "~/proje  main  hata 2  ◌ "},
		{"short\n", calm, "○ "},
		{"plain\n", broken, "~/proje  main  hata 2 $ "},
		{"plain\n", calm, "~ $ "},
		{"", calm, "○ "},
		{"-h; rm -rf ~\n", calm, "○ "},
	} {
		f.write(".local/state/hale/look/prompt", c.wish)
		if got := f.run("", "set -g __hale_tr;"+c.script); got != c.want {
			t.Errorf("%q, %s: %q, want %q", c.wish, c.script, got, c.want)
		}
	}
}

func TestTitle(t *testing.T) {
	f := start(t)
	f.write("Belgeler/x", "")
	for script, want := range map[string]string{
		"fish_title fish":                              "Terminal\n",
		"cd Belgeler; fish_title fish":                 "Belgeler\n",
		"fish_title 'sudo -u root nano /etc/fstab'":    "nano\n",
		"fish_title 'sudo nano /etc/fstab'":            "nano\n",
		"fish_title 'PASSWORD=1234 /usr/bin/vim -p x'": "vim\n",
		"set -g SSH_TTY 1; fish_title fish | string match -q '*: Terminal'; echo $status": "0\n",
	} {
		if got := f.run("", script); got != want {
			t.Errorf("%s: %q, want %q", script, got, want)
		}
	}
}

func TestCommandNotFound(t *testing.T) {
	f := start(t)
	for _, c := range []struct{ script, want string }{
		{"fish_command_not_found htop", "There is no command called “htop”.\n"},
		{"set -g __hale_tr; fish_command_not_found htop -d 1", "“htop” diye bir komut yok.\n"},
		{"set -g __hale_tr; fish_command_not_found apt install vlc", "Hale’de uygulamalar Keşfet’ten kurulur, “apt” yok.\n"},
		{`fish_command_not_found (printf 'a\e]0;x\a')`, "There is no command called “a?]0;x?”.\n"},
	} {
		if got := f.raw("", c.script); got != c.want {
			t.Errorf("%s: %q, want %q", c.script, got, c.want)
		}
	}
	// On a terminal there is a link as well.
	for script, want := range map[string]string{
		"fish_command_not_found htop":               "\x1b]8;;apt://htop\x1b\\\x1b[33mSearch Discover for “htop”\x1b[m\x1b]8;;\x1b\\\n",
		"fish_command_not_found apt install -y vlc": "\x1b]8;;apt://vlc\x1b\\\x1b[33mSearch Discover for “vlc”\x1b[m\x1b]8;;\x1b\\\n",
	} {
		got := f.raw("", "function isatty; end; function type; end; "+script)
		if _, link, _ := strings.Cut(got, "app? "); link != want {
			t.Errorf("%s: %q, want %q", script, link, want)
		}
	}
	for _, name := range []string{"'a b'", "a/b", "'x;y'", "-x", "ış"} {
		if got := f.raw("", "function isatty; end; function type; end; fish_command_not_found "+name); strings.Contains(got, "apt:") {
			t.Errorf("%s became a link: %q", name, got)
		}
	}
}

func TestSettings(t *testing.T) {
	f := start(t)
	b, err := shell.Config()
	if err != nil {
		t.Fatal(err)
	}
	const guard = "status is-interactive; or return\n"
	if !strings.Contains(string(b), guard) {
		t.Error("scripts would load the settings too")
	}
	f.write("hale.fish", strings.Replace(string(b), guard, "", 1))
	load := func(env, before, after string) string {
		return f.raw(env, "set -g fish_color_command green --theme=default\nset -g fish_color_error red --bold\n"+
			before+"\nsource hale.fish\n"+after)
	}
	for _, c := range []struct{ env, before, after, want string }{
		{"", "", "echo $fish_color_command / $fish_color_error / $fish_color_option", "--bold --theme=hale / red --bold / cyan --theme=hale\n"},
		{"", "", "count $fish_greeting", "0\n"},
		{"", "set -g fish_greeting hi", "echo $fish_greeting", "hi\n"},
		{"", "", "echo $SUDO_PROMPT'|'", "\x1b[33m◔\x1b[m This needs administrator rights. Your password: |\n"},
		{"LANGUAGE=tr:en_US", "", "echo $SUDO_PROMPT'|'", "\x1b[33m◔\x1b[m Bu iş yönetici izni istiyor. Parolan: |\n"},
		{"TERM=linux", "", "echo $SUDO_PROMPT'|'", "This needs administrator rights. Your password: |\n"},
		{"SUDO_PROMPT=x", "", "echo $SUDO_PROMPT", "x\n"},
		{"LC_ALL=tr_TR.UTF-8", "", "set -q __hale_tr; echo $status", "0\n"},
		{"", "", "emit fish_prompt; echo $__hale_code", "0\n"},
		{"", "set -g fish_pager_color_selected_background blue", "__hale_mood; echo $fish_pager_color_selected_background", "blue\n"},
	} {
		if got := load(c.env, c.before, c.after); got != c.want {
			t.Errorf("%s %s: %q, want %q", c.env, c.after, got, c.want)
		}
	}
	if strings.ContainsAny(string(b), "{}") {
		t.Error("a colour was not filled in")
	}
}

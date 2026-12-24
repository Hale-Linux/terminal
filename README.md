# Hale: terminal and shell

Alacritty and fish the way Hale wants them. Nobody needs a terminal on Hale; whoever opens one finds
a calm window that speaks their language.

    make build                  writes the colours into build/
    make check                  formatting, lint, tests (HALE_FISH=/path/to/fish for those that need fish 4.3)
    make install DESTDIR=…      copies

| here              | installed as                                   | what it is                                   |
|-------------------|------------------------------------------------|----------------------------------------------|
| `alacritty/`      | `/etc/alacritty/alacritty.toml`, `/usr/share/hale/alacritty/hale.toml` | what is read in which order; window, font, keys, mouse |
| `palette/`        | `/usr/share/hale/alacritty/{gece,gunduz}.toml` | sixteen colours for night and day            |
| `internal/shell`  | `/usr/share/fish/vendor_conf.d/hale.fish`      | colours of the shell, language, sudo         |
| `fish/`           | `/usr/share/fish/vendor_functions.d/`          | prompt, window title, "command not found"    |
| `sudo/`           | `/etc/sudoers.d/50-hale`, `/etc/profile.d/`    | how sudo asks                                |
| `applications/`   | `/usr/share/applications/`                     | the name “Terminal”; `apt://NAME` opens Discover |

Everything can be changed in the home folder: `~/.config/alacritty/alacritty.toml` replaces the file in
`/etc`, and whatever `~/.config/fish` sets stays as it is.

## Colours

The palettes are made from the tokens in [brand](../brand). Red, green and yellow are those of the
brand, the other hues are derived from them, and a test holds every colour that can be text to a
contrast of 4.5. fish uses the sixteen colours by name only. So one change of the palette turns the
whole window, with everything that is already written in it.

`alacritty.toml` holds nothing but imports, because what stands in it would win over all of them: first
`hale.toml` (window, font, keys), then the night palette, last `~/.local/state/hale/alacritty.toml`. That
file belongs to `hale-mood` (repository theme) and names the palette of the mood and, when the person has a
design of their own, the file that `hale-design` made for this mood:

    general.import = ["/usr/share/hale/alacritty/gunduz.toml", "/home/…/.local/state/hale/look/gunduz.toml"]

Open windows follow within a moment when it is replaced. It has to exist before a window opens,
because Alacritty watches only files it has found.

## Prompt

    ~/Belgeler/hale  main  hata 2  1 dk 12 sn
    ◌ ▏

The ring rests at the start of the line; it is in pieces when the last command failed. The line above
says where you are and what has happened. At home, when all is well, there is nothing to say and only
the ring is left. A line that was sent becomes quiet. The branch comes from git's own files, no program
is started for the prompt.

The first prompt is there after 36 to 39 ms (median, Fedora 45, `go run ./tests/startup ROOT`), most of
them fish itself.

A design can ask for another shape: `~/.local/state/hale/look/prompt` holds the word `hale`, `short` (all of
it in one line) or `plain` (`~/Belgeler/hale $`). Without the file, or with any other word, it is `hale`.
Open windows follow at the next prompt.

`palette.Make` is public: `hale-design` makes the sixteen colours of a design with it.

## sudo

    ◔ Bu iş yönetici izni istiyor. Parolan: ****

The shell sets the words (`SUDO_PROMPT`), because only it knows the language; `sudo/` lets sudo show
something for every letter and leaves out the lesson before the first time.

## Licence

GPL-3.0-or-later, see `LICENSE`.

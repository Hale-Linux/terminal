# The terminal and the shell of Hale. See README.md.
GO      ?= go
PREFIX  ?= /usr
DESTDIR ?=
usr     := $(DESTDIR)$(PREFIX)
etc     := $(DESTDIR)/etc

.PHONY: build check install

build:
	$(GO) build -trimpath -o build/hale-terminal ./cmd/hale-terminal
	build/hale-terminal build build

check:
	@test -z "$$(gofmt -l cmd internal palette tests)" || { gofmt -l cmd internal palette tests; echo "run gofmt"; exit 1; }
	$(GO) vet ./...
	$(GO) test ./...

install:
	install -D -m 644 -t $(etc)/alacritty alacritty/alacritty.toml
	install -D -m 644 -t $(usr)/share/hale/alacritty build/alacritty/gece.toml build/alacritty/gunduz.toml alacritty/hale.toml
	install -D -m 644 -t $(usr)/share/fish/vendor_conf.d build/fish/hale.fish
	install -D -m 644 -t $(usr)/share/fish/vendor_functions.d fish/*.fish
	install -d -m 750 $(etc)/sudoers.d
	install -m 440 sudo/50-hale $(etc)/sudoers.d/50-hale
	install -D -m 644 -t $(etc)/profile.d sudo/sudo-hale.sh
	install -D -m 644 -t $(usr)/share/applications applications/*.desktop

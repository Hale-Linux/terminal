// Command hale-terminal writes the parts of the terminal that follow from the brand.
//
//	hale-terminal build DIR
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Hale-Linux/terminal/internal/palette"
	"github.com/Hale-Linux/terminal/internal/shell"
)

func main() {
	if len(os.Args) != 3 || os.Args[1] != "build" {
		fmt.Fprintln(os.Stderr, "usage: hale-terminal build DIR")
		os.Exit(64)
	}
	if err := build(os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "hale-terminal:", err)
		os.Exit(1)
	}
}

func build(dir string) error {
	files := map[string][]byte{}
	for _, p := range palette.Both() {
		files["alacritty/"+p.File+".toml"] = p.Alacritty()
	}
	var err error
	if files["fish/hale.fish"], err = shell.Config(); err != nil {
		return err
	}
	for name, b := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

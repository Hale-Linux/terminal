// Package shell fills the colours of the brand into the settings of fish.
package shell

import (
	_ "embed"
	"fmt"
	"regexp"
	"strings"

	"github.com/Hale-Linux/brand"
)

//go:embed hale.fish
var config string

var mark = regexp.MustCompile(`\{(night|day)\.[a-z]+\}`)

// Config returns the file for vendor_conf.d.
func Config() ([]byte, error) {
	m := brand.Load().Moods
	values := map[string]brand.Color{"{night.hover}": m.Night.Hover, "{day.hover}": m.Day.Hover}
	var missing error
	out := mark.ReplaceAllStringFunc(config, func(name string) string {
		c, ok := values[name]
		if !ok {
			missing = fmt.Errorf("shell: hale.fish asks for %s", name)
		}
		return strings.TrimPrefix(c.Hex(), "#")
	})
	return []byte(out), missing
}

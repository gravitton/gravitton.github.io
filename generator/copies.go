package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type copied struct {
	name   string
	module string
	source string
}

var copies = []copied{
	{posts + "01-gravitton-libraries/shapes", "geometry", "hero"},
	{posts + "01-gravitton-libraries/hexes", "hexagon", "hero"},
	{posts + "01-gravitton-libraries/grids", "grid", "hero"},
	{posts + "05-collisions/tunnelling", "geometry", "tunnelling"},
	{posts + "05-collisions/collisions", "geometry", "collisions"},
	{posts + "05-collisions/casts", "geometry", "casts"},
	{posts + "06-spatial-hash/queries", "spatial", "queries"},
	{posts + "07-hex-line-of-sight/walk", "hexagon", "walk"},
	{posts + "07-hex-line-of-sight/sight", "hexagon", "sight"},
}

func init() {
	for _, c := range copies {
		if err := c.write(); err != nil {
			fmt.Fprintf(os.Stderr, "diagrams: %s: %v\n", c.name, err)
			os.Exit(1)
		}
	}
}

func (c copied) write() error {
	module, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/gravitton/"+c.module).Output()
	if err != nil {
		return err
	}
	images := filepath.Join(strings.TrimSpace(string(module)), "docs", "images")
	for _, t := range themes() {
		svg, err := os.ReadFile(filepath.Join(images, c.source+"-"+t.name+".svg"))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(directory, c.name+"-"+t.name+".svg"), svg, 0o644); err != nil {
			return err
		}
	}

	return nil
}

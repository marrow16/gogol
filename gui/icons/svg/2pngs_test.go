package svg

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGeneratePngs(t *testing.T) {
	// make sure inkscape is available...
	inkscape, err := exec.LookPath("inkscape")
	require.NoError(t, err, "inkscape binary not found")
	// scan for svgs
	svgs := make([]string, 0)
	err = filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if !d.IsDir() && strings.HasSuffix(path, ".svg") {
			svgs = append(svgs, path)
		}
		return nil
	})
	require.NoError(t, err)

	dir, err := os.Getwd()
	require.NoError(t, err)

	for i, svg := range svgs {
		svgf := filepath.Join(dir, svg)
		outf := filepath.Join(dir, "..", strings.TrimSuffix(svg, ".svg")+".png")
		fmt.Printf("(%d/%d) Icon svg to png:\n\tsvg: %s\n\tpng: %s\n", i+1, len(svgs), svgf, outf)
		err = svgToPng(inkscape, svgf, outf)
		assert.NoError(t, err)
	}
}

func svgToPng(inkscape string, svgf string, outf string) error {
	args := []string{
		svgf,
		"--export-filename=" + outf,
		"--export-width=128",
		"--export-background-opacity=0",
	}
	if strings.Contains(svgf, ".dk.") {
		args = append(args, "--export-background=#000000")
	} else {
		args = append(args, "--export-background=#ffffff")
	}
	cmd := exec.Command(inkscape, args...)
	if data, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("inkscape: %s: %w", string(data), err)
	}
	return nil
}

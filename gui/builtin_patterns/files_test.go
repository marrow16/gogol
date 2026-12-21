package builtin_patterns

import (
	"bytes"
	"github.com/marrow16/gogol/patterns"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"io/fs"
	"testing"
)

func TestFiles(t *testing.T) {
	entries, err := fs.ReadDir(files, ".")
	require.NoError(t, err)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if data, err := files.ReadFile(name); err == nil {
			pattern, err := patterns.PatternRleDecoder(bytes.NewReader(data))
			require.NoError(t, err)
			assert.NotEqual(t, "", pattern.Name)
		}
	}
}

// Copyright (c) 2026, Cogent Core. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"cogentcore.org/core/cmd/config"
	"github.com/stretchr/testify/require"
)

// TestPackDarwinFindsBinaryInOutput checks that packDarwin copies the built
// executable from the output directory, not from the current directory.
func TestPackDarwinFindsBinaryInOutput(t *testing.T) {
	tmp := t.TempDir()
	// run in tmp so that the default icon written by rendericon and any
	// relative paths do not touch the package directory
	t.Chdir(tmp)
	out := filepath.Join(tmp, "bin", "darwin")
	require.NoError(t, os.MkdirAll(out, 0777))
	require.NoError(t, os.WriteFile(filepath.Join(out, "darwin"), []byte("binary"), 0777))

	c := &config.Config{}
	c.Name = "TestApp"
	c.Build.Output = out
	c.Pack.DMG = false
	require.NoError(t, packDarwin(c))

	exe := filepath.Join(out, "TestApp.app", "Contents", "MacOS", "TestApp.app")
	_, err := os.Stat(exe)
	require.NoError(t, err)
}

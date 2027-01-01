// Copyright (C) 2026 SmartFrameSorter contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"golang.org/x/image/bmp"
)

func TestXImageVersionIsDeclaredConsistently(t *testing.T) {
	root := repositoryRoot(t)
	goMod := readTestFile(t, filepath.Join(root, "go.mod"))
	found := regexp.MustCompile(`golang\.org/x/image (v\S+)`).FindStringSubmatch(goMod)
	if found == nil {
		t.Fatal("go.mod does not require golang.org/x/image")
	}
	version := found[1]
	for file, marker := range map[string]string{
		"THIRD_PARTY_NOTICES.md": "- Version: " + version + ", vendored subset",
		"sbom.spdx.json":         `"versionInfo": "` + version + `"`,
	} {
		if !strings.Contains(readTestFile(t, filepath.Join(root, file)), marker) {
			t.Errorf("%s does not declare golang.org/x/image %s", file, version)
		}
	}
}

// GO-2026-5031: the bundled decoder must be the fixed code, not just declared as it.
func TestBMPWithOutOfRangePaletteIndexDoesNotPanic(t *testing.T) {
	// A 1x1, 8-bit BMP with a one-colour palette whose pixel asks for colour 5.
	var file bytes.Buffer
	file.WriteString("BM")
	write := func(values ...any) {
		for _, value := range values {
			if err := binary.Write(&file, binary.LittleEndian, value); err != nil {
				t.Fatal(err)
			}
		}
	}
	write(uint32(62), uint32(0), uint32(58))
	write(uint32(40), int32(1), int32(1), uint16(1), uint16(8), uint32(0), uint32(4), int32(0), int32(0), uint32(1), uint32(0))
	write([]byte{0, 0, 0, 0}, []byte{5, 0, 0, 0})

	decoded, err := bmp.Decode(&file)
	if err != nil {
		return
	}
	paletted, ok := decoded.(*image.Paletted)
	if !ok {
		t.Fatalf("decoded %T, want *image.Paletted", decoded)
	}
	paletted.At(0, 0).RGBA()
}

package tests

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xchwan/rpg_game/internal/builder"
	"github.com/xchwan/rpg_game/internal/parser"
)

func TestGoldenCases(t *testing.T) {
	files, err := filepath.Glob("testdata/*.in")
	if err != nil {
		t.Fatal(err)
	}

	for _, inFile := range files {
		name := strings.TrimSuffix(filepath.Base(inFile), ".in")
		outFile := "testdata/" + name + ".out"

		t.Run(name, func(t *testing.T) {
			in, err := os.Open(inFile)
			if err != nil {
				t.Fatal(err)
			}
			defer in.Close()

			expected, err := os.ReadFile(outFile)
			if err != nil {
				t.Fatal(err)
			}

			buf := &bytes.Buffer{}
			cfg, err := parser.Parse(in)
			if err != nil {
				t.Fatal(err)
			}
			multiWriter := io.MultiWriter(buf, os.Stdout)
			game := builder.BuildGame(&cfg, multiWriter)
			game.Run()

			if strings.TrimSpace(buf.String()) != strings.TrimSpace(string(expected)) {
				expLines := strings.Split(strings.TrimSpace(string(expected)), "\n")
				gotLines := strings.Split(strings.TrimSpace(buf.String()), "\n")
				max := len(expLines)
				if len(gotLines) > max {
					max = len(gotLines)
				}

				for i := 0; i < max; i++ {
					var exp, got string

					if i < len(expLines) {
						exp = expLines[i]
					}
					if i < len(gotLines) {
						got = gotLines[i]
					}

					if exp != got {
						start := i - 2
						if start < 0 {
							start = 0
						}
						end := i + 3
						if end > len(expLines) {
							end = len(expLines)
						}

						t.Fatalf(
							"Mismatch at line %d\n\nContext:\n%s\n\nExpected: %q\nGot:      %q",
							i+1,
							strings.Join(expLines[start:end], "\n"),
							exp, got,
						)
					}
				}
			}
		})
	}
}

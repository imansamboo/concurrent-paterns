// Demo runner: executes all pattern examples sequentially.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
)

func main() {
	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	patternsDir := filepath.Join(root, "patterns")
	entries, err := os.ReadDir(patternsDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	sort.Strings(dirs)

	for _, dir := range dirs {
		patternPath := filepath.Join(patternsDir, dir)
		fmt.Printf("\n%s\n", repeat("=", 60))
		fmt.Printf("  %s\n", dir)
		fmt.Printf("%s\n\n", repeat("=", 60))

		cmd := exec.Command("go", "run", ".")
		cmd.Dir = patternPath
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "pattern %s failed: %v\n", dir, err)
			os.Exit(1)
		}
	}
}

func repeat(s string, n int) string {
	out := make([]byte, n)
	for i := range out {
		out[i] = s[0]
	}
	return string(out)
}

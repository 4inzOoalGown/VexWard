// Command releasenotes prints the CHANGELOG.md section for a tag, which the
// release workflow hands to GoReleaser as the release's notes.
//
//	go run ./scripts/releasenotes -tag v1.2.3 > notes.md
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	tag := flag.String("tag", "", "the release's tag, e.g. v1.2.3")
	file := flag.String("changelog", "CHANGELOG.md", "")
	flag.Parse()
	b, err := os.ReadFile(*file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	notes, err := section(string(b), *tag)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(notes)
}

// section is the text under "## <tag>" (or "## Unreleased" when there is
// none) up to the next "## " heading.
func section(changelog, tag string) (string, error) {
	lines := strings.Split(strings.ReplaceAll(changelog, "\r\n", "\n"), "\n")
	for _, want := range []string{"## " + strings.TrimSpace(tag), "## Unreleased"} {
		for i, l := range lines {
			if strings.TrimSpace(l) != want {
				continue
			}
			var out []string
			for _, l := range lines[i+1:] {
				if strings.HasPrefix(l, "## ") {
					break
				}
				out = append(out, l)
			}
			body := strings.TrimSpace(strings.Join(out, "\n"))
			if body == "" {
				return "", fmt.Errorf("CHANGELOG.md: %q is empty", want)
			}
			return body + "\n", nil
		}
	}
	return "", fmt.Errorf("CHANGELOG.md has no \"## %s\" section", tag)
}

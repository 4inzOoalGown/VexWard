package main

import (
	"os"
	"strings"
	"testing"
)

const sample = "# Changelog\n\n## v1.1.0\n\n**Big**\n\n- one\n- two\n\n## v1.0.0\n\n- old\n"

func TestSection(t *testing.T) {
	got, err := section(sample, "v1.1.0")
	if err != nil || got != "**Big**\n\n- one\n- two\n" {
		t.Fatalf("got %q, %v", got, err)
	}
	if got, _ := section(sample, "v1.0.0"); got != "- old\n" {
		t.Fatalf("last section: %q", got)
	}
	if _, err := section(sample, "v2.0.0"); err == nil {
		t.Fatal("a missing tag should fail")
	}
	if got, _ := section("## Unreleased\n\n- new\n\n## v1.0.0\n- old\n", "v1.1.0"); got != "- new\n" {
		t.Fatalf("Unreleased fallback: %q", got)
	}
	if got, _ := section(strings.ReplaceAll(sample, "\n", "\r\n"), "v1.0.0"); got != "- old\n" {
		t.Fatalf("CRLF: %q", got)
	}
}

func TestTheNewestVersionHasNotes(t *testing.T) {
	b, err := os.ReadFile("../../CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if strings.HasPrefix(l, "## v") {
			if _, err := section(string(b), strings.TrimPrefix(l, "## ")); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
}

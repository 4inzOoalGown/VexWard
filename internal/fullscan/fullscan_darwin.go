package fullscan

import "context"

// macOS: XProtect checks programs as they're opened, and there's no full
// scan a program can start.
func scanner() string { return "" }

func run(ctx context.Context, home string) (int, []string, error) { return 0, nil, ErrNoScanner }

func scanPaths(ctx context.Context, paths []string) (int, []string, error) {
	return 0, nil, ErrNoScanner
}

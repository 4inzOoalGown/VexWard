package service

import "context"

// startAppHelper: on Windows the app reads VexWard's data itself (it runs as
// administrator); there's nothing to answer.
func (s *server) startAppHelper(ctx context.Context) {}

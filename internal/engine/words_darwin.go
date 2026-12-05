package engine

const (
	// disguiseWhy: a copy of VexWard's own program read a bait without the rights
	// VexWard's tooling always has (on macOS, root: through sudo or the service).
	disguiseWhy = "it's a copy of VexWard's own program reading a bait without root: VexWard never does that, so something is using it as a disguise"
	asAdmin     = " runs as root"
	// instantJudgesAdmins: (no instant path on macOS; kept for symmetry) a
	// program running as root is left to the event path.
	instantJudgesAdmins = false
)

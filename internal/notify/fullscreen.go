package notify

import "time"

// FullScreenMax is the longest a catch's popup (or the app opened for it)
// waits in game mode for a full screen to end: a film left running,
// presentation mode left on.
const FullScreenMax = 15 * time.Minute

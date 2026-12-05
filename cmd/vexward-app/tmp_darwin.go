package main

/*
const char *vexward_temp_dir(void);
*/
import "C"

import "os"

// tempDir is the person's own temporary folder, as macOS keeps it.
func tempDir() string {
	if d := C.GoString(C.vexward_temp_dir()); d != "" {
		return d
	}
	return os.TempDir()
}

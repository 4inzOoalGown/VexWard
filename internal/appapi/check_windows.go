package appapi

import (
	"github.com/4inzOoalGown/VexWard/internal/paths"
	"github.com/4inzOoalGown/VexWard/internal/sysenv"
)

func init() {
	machineDirs = func() []string {
		v := sysenv.Machine()
		return []string{v.SystemRoot, v.ProgramData, v.ProgramFiles, v.ProgramFilesX86, paths.InstallDir(), paths.DataDir()}
	}
}

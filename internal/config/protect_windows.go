package config

// How Windows keeps VexWard's data to itself: DPAPI for the secrets, access
// control lists on the data folder, and a named mutex for the state lock.

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/4inzOoalGown/VexWard/internal/winsec"
)

// restrictSecrets leaves the secrets file to SYSTEM + Administrators only, no
// inheritance from the data dir, and Administrators' (see lockPath).
func restrictSecrets(path string) error {
	return lockPath(path, "D:P(A;;FA;;;SY)(A;;FA;;;BA)")
}

// SetSDDL applies a protected DACL from SDDL to a file or directory.
func SetSDDL(path, sddl string) error {
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil)
}

const cryptprotectLocalMachine = 0x4

func protect(b []byte) ([]byte, error) {
	if len(b) == 0 {
		b = []byte("{}")
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	if err := windows.CryptProtectData(&in, nil, nil, 0, nil, cryptprotectLocalMachine|windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte(nil), unsafe.Slice(out.Data, out.Size)...), nil
}

func unprotect(b []byte) ([]byte, error) {
	if len(b) == 0 {
		return []byte("{}"), nil
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	if err := windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte(nil), unsafe.Slice(out.Data, out.Size)...), nil
}

const (
	// SYSTEM + Administrators: full. Nobody else, not even to read.
	privateSDDL = "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)"
	// The public folder: Users may read.
	publicSDDL = "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;0x1200a9;;;BU)"
)

// lockDir makes dir (and everything already in it) private, except for its
// public subfolder. Both are Administrators' afterwards: a person can create
// the folder in ProgramData before VexWard does, and whoever owns it may always
// rewrite its access list.
func lockDir(dir, public string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	// Held open from here on, so it can't be swapped for a link meanwhile.
	h, admin, err := openToLock(dir)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	if err := os.MkdirAll(public, 0o755); err != nil {
		return err
	}
	// The public folder first: its list is protected, so locking dir after
	// leaves it be, and a test without admin rights can still reach it.
	if err := lockPath(public, publicSDDL); err != nil {
		return err
	}
	return setLocked(h, admin, dir, privateSDDL)
}

// lockPath gives path (a file or folder) the protected access list in sddl
// and makes Administrators its owner, through one handle (see openToLock).
func lockPath(path, sddl string) error {
	h, admin, err := openToLock(path)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	return setLocked(h, admin, path, sddl)
}

var lockPrivileges sync.Once

// openToLock opens path to change its permissions: never through a link or
// junction (refused), and without delete sharing, so it can't be renamed or
// replaced while open. admin says whether the owner can be changed too:
// only with admin rights (the service, as SYSTEM, has them). A program
// without them can't get into the real data folder anyway; only tests lock
// a folder of their own that way.
func openToLock(path string) (h windows.Handle, admin bool, err error) {
	// Reading the current list (and, for a folder, its contents) too: Windows
	// works out what a folder's files inherit from them, and refuses a new
	// list through a handle that can't read them.
	access := uint32(windows.WRITE_DAC | windows.READ_CONTROL | windows.FILE_READ_ATTRIBUTES | windows.FILE_LIST_DIRECTORY | windows.SYNCHRONIZE)
	if admin = windows.GetCurrentProcessToken().IsElevated(); admin {
		// Take ownership and restore: whatever access list someone gave a
		// folder they made, its owner and list can still be replaced.
		lockPrivileges.Do(func() {
			winsec.EnablePrivilege("SeTakeOwnershipPrivilege")
			winsec.EnablePrivilege("SeRestorePrivilege")
		})
		access |= windows.WRITE_OWNER
	}
	u, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, false, err
	}
	h, err = windows.CreateFile(u, access, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return 0, false, fmt.Errorf("%s: %w", path, err)
	}
	var fi windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(h, &fi); err != nil {
		windows.CloseHandle(h)
		return 0, false, fmt.Errorf("%s: %w", path, err)
	}
	if fi.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		windows.CloseHandle(h)
		return 0, false, fmt.Errorf("%s: is a link or junction; not using it", path)
	}
	return h, admin, nil
}

// setLocked applies sddl's protected access list to h and, with admin
// rights, makes Administrators its owner.
func setLocked(h windows.Handle, admin bool, path, sddl string) error {
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	info := windows.SECURITY_INFORMATION(windows.DACL_SECURITY_INFORMATION | windows.PROTECTED_DACL_SECURITY_INFORMATION)
	var owner *windows.SID
	if admin {
		if owner, err = windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid); err != nil {
			return err
		}
		info |= windows.OWNER_SECURITY_INFORMATION
	}
	err = windows.SetSecurityInfo(h, windows.SE_FILE_OBJECT, info, owner, nil, dacl, nil)
	if err != nil && errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		// By name instead, as VexWard always did. Still the same folder: h, held
		// open without delete sharing, keeps it from being renamed or
		// replaced meanwhile.
		if windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, info, owner, nil, dacl, nil) == nil {
			return nil
		}
	}
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// stateLockName is a machine-wide mutex shared by the service and the CLI.
var stateLockName = `Global\ABAStateLock`

// inProcess serialises goroutines within one process. Needed because a Windows
// mutex belongs to an OS *thread* and is re-entrant per thread: two goroutines
// that happen to run on the same thread would both "acquire" it.
var inProcess sync.Mutex

func lockState() (func(), error) { return lockMutex(&inProcess, stateLockName, "state lock") }

// alertsLockName: LockAlerts (the service and the CLI, as stateLockName).
var alertsLockName = `Global\ABAAlertsLock`

var alertsInProcess sync.Mutex

func lockAlerts() (func(), error) { return lockMutex(&alertsInProcess, alertsLockName, "alerts lock") }

func lockMutex(inProcess *sync.Mutex, lockName, what string) (func(), error) {
	inProcess.Lock()
	// Pin this goroutine to its OS thread while holding the mutex: Go may
	// otherwise move it, and ReleaseMutex from a different thread fails
	// silently, leaving the lock stuck until every other caller times out.
	runtime.LockOSThread()
	fail := func(err error) (func(), error) {
		runtime.UnlockOSThread()
		inProcess.Unlock()
		return nil, err
	}
	name, _ := windows.UTF16PtrFromString(lockName)
	// Explicit DACL: whichever of SYSTEM (service) or an elevated admin (CLI)
	// creates the mutex first, the other must be able to open it.
	sd, err := windows.SecurityDescriptorFromString("D:(A;;GA;;;SY)(A;;GA;;;BA)(A;;GA;;;OW)")
	if err != nil {
		return fail(err)
	}
	sa := &windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: sd}
	h, err := windows.CreateMutex(sa, false, name)
	if err != nil && h == 0 {
		return fail(fmt.Errorf("%s: %w", what, err))
	}
	ev, err := windows.WaitForSingleObject(h, 30_000)
	if err != nil || (ev != windows.WAIT_OBJECT_0 && ev != windows.WAIT_ABANDONED) {
		windows.CloseHandle(h)
		return fail(fmt.Errorf("%s: timed out", what))
	}
	return func() {
		windows.ReleaseMutex(h)
		windows.CloseHandle(h)
		runtime.UnlockOSThread()
		inProcess.Unlock()
	}, nil
}

// readableByAll opens the published status file to everyone. The public folder's permissions are inherited by what's written into it.
func readableByAll(path string) error { return nil }

// secretsLockName: UpdateSecrets (the service and the CLI, as stateLockName).
var secretsLockName = `Global\ABASecretsLock`

var secretsInProcess sync.Mutex

func lockSecrets() (func(), error) {
	return lockMutex(&secretsInProcess, secretsLockName, "secrets lock")
}

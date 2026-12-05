package notify

import (
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The flash: a red, see-through window over every screen that takes no
// clicks and no focus, shown three times. 400 ms on and 400 ms off keeps it
// well under three flashes a second (the limit for anyone sensitive to
// flashing light), and at 35% it tints the screen rather than blanking it.
// It's drawn over borderless and windowed games; a game in exclusive
// fullscreen may keep it from showing (the sound still plays).
const (
	flashTimes = 3
	flashOn    = 400 * time.Millisecond
	flashOff   = 400 * time.Millisecond
	flashAlpha = 90         // of 255
	flashColor = 0x003030E0 // COLORREF 0x00BBGGRR: a strong red
)

var (
	user32                     = windows.NewLazySystemDLL("user32.dll")
	gdi32                      = windows.NewLazySystemDLL("gdi32.dll")
	procRegisterClassExW       = user32.NewProc("RegisterClassExW")
	procCreateWindowExW        = user32.NewProc("CreateWindowExW")
	procDefWindowProcW         = user32.NewProc("DefWindowProcW")
	procSetLayeredWindowAttrib = user32.NewProc("SetLayeredWindowAttributes")
	procShowWindow             = user32.NewProc("ShowWindow")
	procUpdateWindow           = user32.NewProc("UpdateWindow")
	procDestroyWindow          = user32.NewProc("DestroyWindow")
	procGetSystemMetrics       = user32.NewProc("GetSystemMetrics")
	procPeekMessageW           = user32.NewProc("PeekMessageW")
	procTranslateMessage       = user32.NewProc("TranslateMessage")
	procDispatchMessageW       = user32.NewProc("DispatchMessageW")
	procCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	procDeleteObject           = gdi32.NewProc("DeleteObject")
)

const (
	wsPopup           = 0x80000000
	wsExTopmost       = 0x00000008
	wsExTransparent   = 0x00000020
	wsExToolWindow    = 0x00000080
	wsExLayered       = 0x00080000
	wsExNoActivate    = 0x08000000
	lwaAlpha          = 0x2
	swHide            = 0
	swShowNoActivate  = 4
	smXVirtualScreen  = 76
	smYVirtualScreen  = 77
	smCXVirtualScreen = 78
	smCYVirtualScreen = 79
	pmRemove          = 0x1
)

type wndClassEx struct {
	size       uint32
	style      uint32
	wndProc    uintptr
	clsExtra   int32
	wndExtra   int32
	instance   windows.Handle
	icon       windows.Handle
	cursor     windows.Handle
	background windows.Handle
	menuName   *uint16
	className  *uint16
	iconSm     windows.Handle
}

type winMsg struct {
	hwnd    windows.HWND
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      struct{ x, y int32 }
	private uint32
}

// flashScreen flashes every screen red a few times. It does nothing if the
// window can't be made (a session without a desktop): the popup and its
// sound still come.
func flashScreen() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	brush, _, _ := procCreateSolidBrush.Call(flashColor)
	if brush == 0 {
		return
	}
	defer procDeleteObject.Call(brush)
	var inst windows.Handle
	windows.GetModuleHandleEx(0, nil, &inst)
	class, _ := windows.UTF16PtrFromString("VexWardFlash")
	wc := wndClassEx{wndProc: procDefWindowProcW.Addr(), instance: inst, background: windows.Handle(brush), className: class}
	wc.size = uint32(unsafe.Sizeof(wc))
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))) // (already registered: fine)

	metric := func(i uintptr) uintptr { v, _, _ := procGetSystemMetrics.Call(i); return v }
	x, y := int32(metric(smXVirtualScreen)), int32(metric(smYVirtualScreen))
	w, h := int32(metric(smCXVirtualScreen)), int32(metric(smCYVirtualScreen))
	if w <= 0 || h <= 0 {
		return
	}
	hwnd, _, _ := procCreateWindowExW.Call(
		wsExLayered|wsExTopmost|wsExTransparent|wsExToolWindow|wsExNoActivate,
		uintptr(unsafe.Pointer(class)), 0, wsPopup,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, uintptr(inst), 0)
	if hwnd == 0 {
		return
	}
	defer procDestroyWindow.Call(hwnd)
	procSetLayeredWindowAttrib.Call(hwnd, 0, flashAlpha, lwaAlpha)

	pump := func(d time.Duration) {
		end := time.Now().Add(d)
		var m winMsg
		for time.Now().Before(end) {
			for {
				r, _, _ := procPeekMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, pmRemove)
				if r == 0 {
					break
				}
				procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
				procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
			}
			time.Sleep(15 * time.Millisecond)
		}
	}
	for i := 0; i < flashTimes; i++ {
		procShowWindow.Call(hwnd, swShowNoActivate)
		procUpdateWindow.Call(hwnd)
		pump(flashOn)
		procShowWindow.Call(hwnd, swHide)
		pump(flashOff)
	}
}

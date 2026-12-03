//go:build windows

// Package overlay shows the buddy in a transparent, always-on-top, click-through
// window on Windows using plain Win32 calls (no cgo, no GUI toolkit).
package overlay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"math"

	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/lumiocraft/aquarium/internal/aquarium"
	"github.com/lumiocraft/aquarium/internal/beat"
	"github.com/lumiocraft/aquarium/internal/migrate"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")

	pRegisterClassEx     = user32.NewProc("RegisterClassExW")
	pCreateWindowEx      = user32.NewProc("CreateWindowExW")
	pDefWindowProc       = user32.NewProc("DefWindowProcW")
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pGetMessage          = user32.NewProc("GetMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessage     = user32.NewProc("DispatchMessageW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pSetTimer            = user32.NewProc("SetTimer")
	pKillTimer           = user32.NewProc("KillTimer")
	pUpdateLayeredWindow = user32.NewProc("UpdateLayeredWindow")
	pGetDC               = user32.NewProc("GetDC")
	pReleaseDC           = user32.NewProc("ReleaseDC")
	pLoadCursor          = user32.NewProc("LoadCursorW")
	pShowWindow          = user32.NewProc("ShowWindow")
	pSetWindowPos        = user32.NewProc("SetWindowPos")
	pGetAsyncKeyState    = user32.NewProc("GetAsyncKeyState")
	pGetWindowRect       = user32.NewProc("GetWindowRect")
	pCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	pAppendMenu          = user32.NewProc("AppendMenuW")
	pTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	pDestroyMenu         = user32.NewProc("DestroyMenu")
	pGetCursorPos        = user32.NewProc("GetCursorPos")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pSystemParametersInf = user32.NewProc("SystemParametersInfoW")
	pGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	pSetProcessDPIAware  = user32.NewProc("SetProcessDPIAware")
	pRegisterWindowMsg   = user32.NewProc("RegisterWindowMessageW")
	pCreateIconIndirect  = user32.NewProc("CreateIconIndirect")
	pDestroyIcon         = user32.NewProc("DestroyIcon")
	pPostMessage         = user32.NewProc("PostMessageW")
	pMessageBeep         = user32.NewProc("MessageBeep")
	pSetWindowLongPtr    = user32.NewProc("SetWindowLongPtrW")
	pGetWindowLongPtr    = user32.NewProc("GetWindowLongPtrW")
	pQueryNotifState     = shell32.NewProc("SHQueryUserNotificationState")

	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC           = gdi32.NewProc("DeleteDC")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pCreateBitmap       = gdi32.NewProc("CreateBitmap")

	pGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
	pCreateMutex     = kernel32.NewProc("CreateMutexW")

	pShellNotifyIcon = shell32.NewProc("Shell_NotifyIconW")
	pShellExecute    = shell32.NewProc("ShellExecuteW")
)

const (
	wmDestroy     = 0x0002
	wmClose       = 0x0010
	wmEndSession  = 0x0016
	wmLButtonDown = 0x0201
	wmMouseMove   = 0x0200
	wmCommand     = 0x0111
	wmTimer       = 0x0113
	wmApp         = 0x8000
	wmLButtonUp   = 0x0202
	wmRButtonUp   = 0x0205

	wsPopup          = 0x80000000
	wsExLayered      = 0x00080000
	wsExTopmost      = 0x00000008
	wsExToolWindow   = 0x00000080
	wsExNoActivate   = 0x08000000
	ulwAlpha         = 2
	acSrcOver        = 0
	acSrcAlpha       = 1
	swShowNoActivate = 4
	swpNoSize        = 0x1
	swpNoMove        = 0x2
	swpNoActivate    = 0x10
	swpNoZOrder      = 0x4
	spiGetWorkArea   = 0x30
	mfString         = 0
	mfChecked        = 8
	mfGrayed         = 1
	mfSeparator      = 0x800
	mfPopup          = 0x10
	tpmRightButton   = 0x2
	tpmReturnCmd     = 0x100
	nimAdd           = 0
	nimModify        = 1
	nimDelete        = 2
	nifMessage       = 1
	nifIcon          = 2
	nifTip           = 4

	idPause    = 1
	idAutorun  = 2
	idGitHub   = 3
	idQuit     = 4
	idSizeBase = 10

	trayMsg     = wmApp + 1
	timerID     = 1
	runKeyPath  = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue    = "Aquarium"
	oldRunValue = "LumioAquarium" // written by versions before the rename
	repoURL     = "https://github.com/lumiocraft/aquarium"
)

var hwndTopmost = ^uintptr(0) // HWND_TOPMOST (-1)

type point struct{ X, Y int32 }
type size struct{ Cx, Cy int32 }
type rect struct{ Left, Top, Right, Bottom int32 }
type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}
type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}
type blendFunction struct{ BlendOp, BlendFlags, SourceConstantAlpha, AlphaFormat byte }
type bitmapInfoHeader struct {
	Size          uint32
	Width, Height int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPels, YPels  int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type iconInfo struct {
	FIcon          int32
	XHot, YHot     uint32
	MaskBmp, Color uintptr
}
type notifyIconData struct {
	Size            uint32
	Hwnd            uintptr
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            uintptr
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GuidItem        windows.GUID
	BalloonIcon     uintptr
}

const (
	idMusic      = 20
	idDemo       = 21
	idReduced    = 22
	idFeed       = 5
	idEffects    = 6
	idFullscreen = 8
	idLock       = 9
	idThemeBase  = 30
	idCountBase  = 50
	swHide       = 0
	wsExTransp   = 0x20
)

var gwlEx = ^uintptr(19)

type Config struct {
	MusicOff, Demo, Reduced     bool
	X, Y                        int32
	Set                         bool
	Scale, Count, Theme         int
	Lock, KeepInGame, NoEffects bool
}
type app struct {
	meter              meter
	det                *beat.Detector
	version            string
	hwnd               uintptr
	cfg                Config
	model              *aquarium.Model
	rend               *aquarium.Renderer
	memDC, dib, oldBmp uintptr
	bits, prev         []byte
	last               time.Time
	interval           int
	hidden             bool
	icon               uintptr
	taskbar            uint32
	posAtDn            rect
	dragFrom           point
	dragging, pressed  bool
	lastTop, lastFS    time.Time
	selftest           bool
	ticks              int
	failure            string
}

var theApp *app

func cfgPath() string {
	d, e := os.UserConfigDir()
	if e != nil {
		d = os.TempDir()
	}
	return filepath.Join(d, "Aquarium", "config.json")
}

// oldCfgPath is where versions before the rename kept the settings.
func oldCfgPath() string {
	d, e := os.UserConfigDir()
	if e != nil {
		d = os.TempDir()
	}
	return filepath.Join(d, "Lumio", "Aquarium", "config.json")
}
func (a *app) loadConfig() {
	_, _ = migrate.CopyOnce(oldCfgPath(), cfgPath())
	a.cfg = Config{Scale: 2, Count: 8}
	if b, e := os.ReadFile(cfgPath()); e == nil {
		_ = json.Unmarshal(b, &a.cfg)
	}
	if a.cfg.Scale < 1 || a.cfg.Scale > 4 {
		a.cfg.Scale = 2
	}
	if a.cfg.Count < 1 || a.cfg.Count > 18 {
		a.cfg.Count = 8
	}
	if a.cfg.Theme < 0 || a.cfg.Theme >= len(aquarium.ThemeNames) {
		a.cfg.Theme = 0
	}
}
func (a *app) saveConfig() {
	if a.selftest {
		return
	}
	p := cfgPath()
	_ = os.MkdirAll(filepath.Dir(p), 0755)
	b, _ := json.MarshalIndent(a.cfg, "", "  ")
	_ = os.WriteFile(p, b, 0644)
}
func u16(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }
func Run(version string, scale int, selftest bool) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pSetProcessDPIAware.Call()
	initCOM()
	name := `Local\AquariumSingleton`
	if selftest {
		name += "Test"
	}
	h, _, e := pCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(u16(name))))
	if h == 0 {
		return fmt.Errorf("mutex: %w", e)
	}
	defer windows.CloseHandle(windows.Handle(h))
	if e == windows.ERROR_ALREADY_EXISTS {
		return nil
	}
	a := &app{version: version, selftest: selftest, last: time.Now(), interval: 33, det: beat.New()}
	theApp = a
	a.loadConfig()
	if selftest {
		a.cfg = Config{Scale: 2, Count: 8}
	}
	if scale >= 1 && scale <= 4 {
		a.cfg.Scale = scale
	}
	a.model = aquarium.New(time.Now().UnixNano(), a.cfg.Count)
	a.model.MusicOn = !a.cfg.MusicOff
	a.model.Reduced = a.cfg.Reduced
	a.model.Theme = a.cfg.Theme
	a.model.Effects = !a.cfg.NoEffects
	a.rend = aquarium.NewRenderer(a.cfg.Scale)
	a.taskbar = uint32(a.regMsg("TaskbarCreated"))
	inst, _, _ := pGetModuleHandle.Call(0)
	cur, _, _ := pLoadCursor.Call(0, 32649)
	cls := u16("AquariumWindow")
	wc := wndClassEx{Size: uint32(unsafe.Sizeof(wndClassEx{})), WndProc: syscall.NewCallback(wndProc), Instance: inst, Cursor: cur, ClassName: cls}
	if r, _, er := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("RegisterClassEx: %w", er)
	}
	ex := uintptr(wsExLayered | wsExTopmost | wsExToolWindow | wsExNoActivate)
	if a.cfg.Lock {
		ex |= wsExTransp
	}
	hwnd, _, er := pCreateWindowEx.Call(ex, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16("Aquarium"))), wsPopup, 0, 0, uintptr(a.rend.W), uintptr(a.rend.H), 0, 0, inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowEx: %w", er)
	}
	a.hwnd = hwnd
	if er := a.makeSurface(); er != nil {
		pDestroyWindow.Call(hwnd)
		return er
	}
	defer a.freeSurface()
	a.placeInitial()
	a.draw()
	pShowWindow.Call(hwnd, swShowNoActivate)
	a.addTray()
	pSetTimer.Call(hwnd, timerID, 33, 0)
	var msg msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
	a.meter.Close()
	a.delTray()
	if a.failure != "" {
		return fmt.Errorf("window test: %s", a.failure)
	}
	return nil
}
func (a *app) tick() {
	a.dragStep()
	now := time.Now()
	dt := now.Sub(a.last).Seconds()
	a.last = now
	if dt > .5 {
		dt = .033
	}
	if a.selftest {
		dt = .05
	}
	peak := 0.0
	if !a.model.Paused && !a.hidden && !a.cfg.MusicOff {
		if a.cfg.Demo || a.selftest {
			ph := math.Mod(a.model.T, .5)
			peak = .1 + .7*math.Exp(-ph/.075)
		} else {
			peak = a.meter.Peak()
		}
	}
	a.model.React(dt, a.det.Feed(peak, dt))
	a.model.Update(dt)
	if !a.selftest && now.Sub(a.lastFS) > time.Second {
		a.lastFS = now
		if fs := !a.cfg.KeepInGame && fullscreenApp(); fs != a.hidden {
			a.hidden = fs
			if fs {
				pShowWindow.Call(a.hwnd, swHide)
			} else {
				pShowWindow.Call(a.hwnd, swShowNoActivate)
				a.prev = make([]byte, len(a.prev))
			}
		}
	}
	if !a.hidden {
		a.draw()
	}
	if a.selftest {
		a.ticks++
		if a.ticks%35 == 0 && a.ticks < 175 {
			a.cfg.Theme = (a.cfg.Theme + 1) % len(aquarium.ThemeNames)
			a.model.MusicOn = !a.cfg.MusicOff
			a.model.Reduced = a.cfg.Reduced
			a.model.Theme = a.cfg.Theme
		}
		if a.ticks == 20 {
			a.model.Feed(160)
		}
		if a.ticks == 190 {
			n := 0
			for i := 3; i < len(a.bits); i += 4 {
				if a.bits[i] > 0 {
					n++
				}
			}
			if n < a.rend.W*a.rend.H/2 {
				a.failure = "blank tank"
			}
			fmt.Printf("selftest: %d frames, %d pixels, %d meals\n", a.ticks, n, a.model.Meals)
			pPostMessage.Call(a.hwnd, wmClose, 0, 0)
		}
		if a.interval != 8 {
			a.interval = 8
			pSetTimer.Call(a.hwnd, timerID, 8, 0)
		}
		return
	}
	iv := 33
	if a.hidden || a.model.Paused {
		iv = 500
	}
	if iv != a.interval {
		a.interval = iv
		pSetTimer.Call(a.hwnd, timerID, uintptr(iv), 0)
	}
	if !a.hidden && now.Sub(a.lastTop) > 3*time.Second {
		a.lastTop = now
		pSetWindowPos.Call(a.hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
	}
}

func (a *app) regMsg(s string) uintptr {
	r, _, _ := pRegisterWindowMsg.Call(uintptr(unsafe.Pointer(u16(s))))
	return r
}

func (a *app) freeSurface() {
	if a.memDC != 0 {
		pSelectObject.Call(a.memDC, a.oldBmp)
		pDeleteObject.Call(a.dib)
		pDeleteDC.Call(a.memDC)
		a.memDC = 0
		a.dib = 0
		a.oldBmp = 0
		a.bits = nil
	}
}
func (a *app) makeSurface() error {
	a.freeSurface()
	screen, _, _ := pGetDC.Call(0)
	a.memDC, _, _ = pCreateCompatibleDC.Call(screen)
	if a.memDC == 0 {
		pReleaseDC.Call(0, screen)
		return fmt.Errorf("CreateCompatibleDC failed")
	}
	bi := bitmapInfoHeader{Size: 40, Width: int32(a.rend.W), Height: -int32(a.rend.H), Planes: 1, BitCount: 32}
	var ptr unsafe.Pointer
	a.dib, _, _ = pCreateDIBSection.Call(screen, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	pReleaseDC.Call(0, screen)
	if a.dib == 0 || ptr == nil {
		pDeleteDC.Call(a.memDC)
		a.memDC = 0
		return fmt.Errorf("CreateDIBSection failed")
	}
	a.oldBmp, _, _ = pSelectObject.Call(a.memDC, a.dib)
	n := a.rend.W * a.rend.H * 4
	a.bits = unsafe.Slice((*byte)(ptr), n)
	a.prev = make([]byte, n)
	return nil
}

func (a *app) placeInitial() {
	var wa rect
	pSystemParametersInf.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0)
	vx, _, _ := pGetSystemMetrics.Call(76)
	vy, _, _ := pGetSystemMetrics.Call(77)
	vw, _, _ := pGetSystemMetrics.Call(78)
	vh, _, _ := pGetSystemMetrics.Call(79)
	x := wa.Right - int32(a.rend.W) - 24
	y := wa.Bottom - int32(a.rend.H)
	if a.cfg.Set {
		cx, cy := a.cfg.X+int32(a.rend.W)/2, a.cfg.Y+int32(a.rend.H)/2
		if cx >= int32(vx) && cx < int32(vx)+int32(vw) && cy >= int32(vy) && cy < int32(vy)+int32(vh) {
			x, y = a.cfg.X, a.cfg.Y
		}
	}
	pSetWindowPos.Call(a.hwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(a.rend.W), uintptr(a.rend.H), swpNoActivate)
}

func (a *app) draw() {
	img := a.rend.Render(a.model)
	px := img.Pix
	for i := 0; i+3 < len(px); i += 4 {
		a.bits[i], a.bits[i+1], a.bits[i+2], a.bits[i+3] = px[i+2], px[i+1], px[i], px[i+3]
	}
	if bytes.Equal(a.bits, a.prev) {
		return
	}
	copy(a.prev, a.bits)
	screen, _, _ := pGetDC.Call(0)
	sz := size{int32(a.rend.W), int32(a.rend.H)}
	src := point{}
	bf := blendFunction{BlendOp: acSrcOver, SourceConstantAlpha: 255, AlphaFormat: acSrcAlpha}
	ok, _, _ := pUpdateLayeredWindow.Call(a.hwnd, screen, 0, uintptr(unsafe.Pointer(&sz)), a.memDC,
		uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&bf)), ulwAlpha)
	pReleaseDC.Call(0, screen)
	if ok == 0 && a.selftest {
		a.failure = "UpdateLayeredWindow failed"
	}
}

func fullscreenApp() bool {
	var st int32
	hr, _, _ := pQueryNotifState.Call(uintptr(unsafe.Pointer(&st)))
	if hr != 0 {
		return false
	}
	return st == 2 || st == 3 || st == 4
}

func wndProc(hwnd, m, wParam, lParam uintptr) uintptr {
	a := theApp
	if a != nil {
		switch uint32(m) {
		case wmTimer:
			a.tick()
			return 0
		case wmLButtonDown:
			pGetCursorPos.Call(uintptr(unsafe.Pointer(&a.dragFrom)))
			pGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&a.posAtDn)))
			a.dragging, a.pressed = false, true
			return 0
		case wmLButtonUp:
			a.dragStep()
			return 0
		case wmRButtonUp:
			a.showMenu()
			return 0
		case wmCommand:
			a.command(int(wParam & 0xffff))
			return 0
		case trayMsg:
			switch uint32(lParam & 0xffff) {
			case wmLButtonUp:
				a.model.Feed(160)
				a.saveConfig()
			case wmRButtonUp:
				a.showMenu()
			}
			return 0
		case wmClose, wmEndSession:
			a.saveConfig()
			pDestroyWindow.Call(hwnd)
			return 0
		case wmDestroy:
			pPostQuitMessage.Call(0)
			return 0
		}
		if a.taskbar != 0 && uint32(m) == a.taskbar {
			a.addTray()
			return 0
		}
	}
	r, _, _ := pDefWindowProc.Call(hwnd, m, wParam, lParam)
	return r
}

func (a *app) autorunOn() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	if _, _, err = k.GetStringValue(runValue); err == nil {
		return true
	}
	// A version before the rename registered the old value name; carry it over.
	migrateAutorun()
	_, _, err = k.GetStringValue(runValue)
	return err == nil
}

// migrateAutorun copies the startup entry of older versions to the new value
// name once. It never overwrites the new value and leaves the old one in place.
func migrateAutorun() {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	_, _ = migrate.CopyValueOnce(
		func(n string) (string, bool) { v, _, err := k.GetStringValue(n); return v, err == nil },
		func(n, v string) error { return k.SetStringValue(n, v) },
		oldRunValue, runValue)
}

func (a *app) setAutorun(on bool) {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if on {
		if exe, err := os.Executable(); err == nil {
			_ = k.SetStringValue(runValue, `"`+exe+`"`)
		}
		_ = k.DeleteValue(oldRunValue)
	} else {
		_ = k.DeleteValue(runValue)
		_ = k.DeleteValue(oldRunValue)
	}
}

func (a *app) trayData() notifyIconData {
	nd := notifyIconData{Hwnd: a.hwnd, ID: 1, Flags: nifMessage | nifIcon | nifTip, CallbackMessage: trayMsg, Icon: a.icon}
	nd.Size = uint32(unsafe.Sizeof(nd))
	tip, _ := windows.UTF16FromString("Aquarium")
	copy(nd.Tip[:], tip)
	return nd
}

func (a *app) addTray() {
	if a.icon == 0 {
		a.icon = makeIcon(tankIcon(32))
	}
	nd := a.trayData()
	pShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&nd)))
}

func (a *app) delTray() {
	nd := a.trayData()
	pShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&nd)))
	if a.icon != 0 {
		pDestroyIcon.Call(a.icon)
	}
}

// makeIcon builds an HICON from a premultiplied RGBA image.
func makeIcon(img *image.RGBA) uintptr {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	screen, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, screen)
	bi := bitmapInfoHeader{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	var ptr unsafe.Pointer
	color, _, _ := pCreateDIBSection.Call(screen, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if color == 0 {
		return 0
	}
	bits := unsafe.Slice((*byte)(ptr), w*h*4)
	px := img.Pix
	for i := 0; i+3 < len(px); i += 4 {
		bits[i], bits[i+1], bits[i+2], bits[i+3] = px[i+2], px[i+1], px[i], px[i+3]
	}
	mask, _, _ := pCreateBitmap.Call(uintptr(w), uintptr(h), 1, 1, 0)
	ii := iconInfo{FIcon: 1, MaskBmp: mask, Color: color}
	icon, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	pDeleteObject.Call(color)
	pDeleteObject.Call(mask)
	return icon
}
func (a *app) dragStep() {
	if !a.pressed {
		return
	}
	st, _, _ := pGetAsyncKeyState.Call(1)
	var c point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&c)))
	dx, dy := c.X-a.dragFrom.X, c.Y-a.dragFrom.Y
	if !a.dragging && (dx > 4 || dx < -4 || dy > 4 || dy < -4) {
		a.dragging = true
	}
	if a.dragging {
		pSetWindowPos.Call(a.hwnd, 0, uintptr(a.posAtDn.Left+dx), uintptr(a.posAtDn.Top+dy), 0, 0, swpNoSize|swpNoActivate|swpNoZOrder)
	}
	if st&0x8000 == 0 {
		a.pressed = false
		if a.dragging {
			var r rect
			pGetWindowRect.Call(a.hwnd, uintptr(unsafe.Pointer(&r)))
			a.cfg.X, a.cfg.Y, a.cfg.Set = r.Left, r.Top, true
			a.saveConfig()
		} else {
			var r rect
			pGetWindowRect.Call(a.hwnd, uintptr(unsafe.Pointer(&r)))
			a.model.Feed(float64(c.X-r.Left) / float64(a.cfg.Scale))
		}
	}
}
func tankIcon(size int) *image.RGBA {
	m := aquarium.New(1, 1)
	m.Fish[0].X = 160
	m.Fish[0].Y = 100
	r := aquarium.NewRenderer(1)
	big := r.Render(m)
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			out.SetRGBA(x, y, big.RGBAAt(138+x*44/size, 78+y*44/size))
		}
	}
	return out
}
func (a *app) showMenu() {
	m, _, _ := pCreatePopupMenu.Call()
	add := func(menu uintptr, flags uintptr, id uintptr, s string) {
		pAppendMenu.Call(menu, flags, id, uintptr(unsafe.Pointer(u16(s))))
	}
	chk := func(b bool) uintptr {
		if b {
			return mfString | mfChecked
		}
		return mfString
	}
	sub := func(title string, fn func(uintptr)) {
		s, _, _ := pCreatePopupMenu.Call()
		fn(s)
		add(m, mfPopup, s, title)
	}
	add(m, mfString|mfGrayed, 0, "Aquarium, click to feed / drag to move")
	pl := "Pause"
	if a.model.Paused {
		pl = "Resume"
	}
	add(m, mfString, idPause, pl)
	add(m, mfString, idFeed, "Sprinkle food")
	add(m, chk(!a.cfg.MusicOff), idMusic, "React to desktop audio")
	add(m, chk(a.cfg.Demo), idDemo, "Demo rhythm (no audio device)")
	add(m, chk(a.cfg.Reduced), idReduced, "Reduced motion")
	sub("Theme", func(s uintptr) {
		for i, n := range aquarium.ThemeNames {
			add(s, chk(a.cfg.Theme == i), uintptr(idThemeBase+i), n)
		}
	})
	sub("Fish", func(s uintptr) {
		for i, n := range []int{4, 8, 12, 18} {
			add(s, chk(a.cfg.Count == n), uintptr(idCountBase+i), fmt.Sprintf("%d fish", n))
		}
	})
	sub("Size", func(s uintptr) {
		for i, n := range []string{"Tiny (320 x 200)", "Small (640 x 400)", "Medium (960 x 600)", "Large (1280 x 800)"} {
			add(s, chk(a.cfg.Scale == i+1), uintptr(idSizeBase+i), n)
		}
	})
	add(m, chk(!a.cfg.NoEffects), idEffects, "Bubbles")
	add(m, chk(!a.cfg.KeepInGame), idFullscreen, "Hide in fullscreen apps")
	add(m, chk(a.cfg.Lock), idLock, "Click-through")
	add(m, chk(a.autorunOn()), idAutorun, "Start with Windows")
	add(m, mfString, idGitHub, "Lumiocraft on GitHub")
	add(m, mfString, idQuit, "Quit")
	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(a.hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(m, tpmRightButton|tpmReturnCmd, uintptr(pt.X), uintptr(pt.Y), 0, a.hwnd, 0)
	pPostMessage.Call(a.hwnd, 0, 0, 0)
	pDestroyMenu.Call(m)
	if cmd != 0 {
		a.command(int(cmd))
	}
}
func (a *app) command(id int) {
	switch {
	case id == idMusic:
		a.cfg.MusicOff = !a.cfg.MusicOff
		a.model.MusicOn = !a.cfg.MusicOff
		a.meter.Close()
		a.det.Reset()
	case id == idDemo:
		a.cfg.Demo = !a.cfg.Demo
		a.meter.Close()
		a.det.Reset()
	case id == idReduced:
		a.cfg.Reduced = !a.cfg.Reduced
		a.model.Reduced = a.cfg.Reduced
	case id == idPause:
		a.model.Paused = !a.model.Paused
	case id == idFeed:
		a.model.Feed(160)
	case id == idEffects:
		a.cfg.NoEffects = !a.cfg.NoEffects
		a.model.Effects = !a.cfg.NoEffects
	case id == idFullscreen:
		a.cfg.KeepInGame = !a.cfg.KeepInGame
	case id == idAutorun:
		a.setAutorun(!a.autorunOn())
	case id == idGitHub:
		pShellExecute.Call(0, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(repoURL))), 0, 0, 1)
	case id == idQuit:
		pPostMessage.Call(a.hwnd, wmClose, 0, 0)
	case id == idLock:
		a.cfg.Lock = !a.cfg.Lock
		ex, _, _ := pGetWindowLongPtr.Call(a.hwnd, gwlEx)
		if a.cfg.Lock {
			ex |= wsExTransp
		} else {
			ex &^= wsExTransp
		}
		pSetWindowLongPtr.Call(a.hwnd, gwlEx, ex)
	case id >= idThemeBase && id < idThemeBase+len(aquarium.ThemeNames):
		a.cfg.Theme = id - idThemeBase
		a.model.MusicOn = !a.cfg.MusicOff
		a.model.Reduced = a.cfg.Reduced
		a.model.Theme = a.cfg.Theme
	case id >= idCountBase && id < idCountBase+4:
		a.cfg.Count = []int{4, 8, 12, 18}[id-idCountBase]
		a.model = aquarium.New(time.Now().UnixNano(), a.cfg.Count)
		a.model.MusicOn = !a.cfg.MusicOff
		a.model.Reduced = a.cfg.Reduced
		a.model.Theme = a.cfg.Theme
		a.model.Effects = !a.cfg.NoEffects
	case id >= idSizeBase && id < idSizeBase+4:
		a.cfg.Scale = id - idSizeBase + 1
		var r rect
		pGetWindowRect.Call(a.hwnd, uintptr(unsafe.Pointer(&r)))
		oldW, oldH := int32(a.rend.W), int32(a.rend.H)
		a.rend = aquarium.NewRenderer(a.cfg.Scale)
		if e := a.makeSurface(); e != nil {
			a.failure = e.Error()
			pPostMessage.Call(a.hwnd, wmClose, 0, 0)
			return
		}
		a.cfg.X = r.Left + oldW/2 - int32(a.rend.W)/2
		a.cfg.Y = r.Top + oldH - int32(a.rend.H)
		a.cfg.Set = true
		pSetWindowPos.Call(a.hwnd, hwndTopmost, uintptr(a.cfg.X), uintptr(a.cfg.Y), uintptr(a.rend.W), uintptr(a.rend.H), swpNoActivate)
	}
	a.saveConfig()
}

package overlay

import (
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The pets listen to the loudness of your speakers through the Windows
// "audio meter" (IAudioMeterInformation on the default output device). It
// returns one number, the current peak level. No audio data is captured.

var (
	ole32           = windows.NewLazySystemDLL("ole32.dll")
	pCoInitializeEx = ole32.NewProc("CoInitializeEx")
	pCoCreateInst   = ole32.NewProc("CoCreateInstance")

	clsidMMDeviceEnumerator = windows.GUID{Data1: 0xBCDE0395, Data2: 0xE52F, Data3: 0x467C, Data4: [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidMMDeviceEnumerator   = windows.GUID{Data1: 0xA95664D2, Data2: 0x9614, Data3: 0x4F35, Data4: [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidAudioMeterInfo       = windows.GUID{Data1: 0xC02216F6, Data2: 0x8C67, Data3: 0x4B5B, Data4: [8]byte{0x9D, 0x00, 0xD0, 0x08, 0xE7, 0x3E, 0x00, 0x64}}
)

const clsctxAll = 23

func ptrOf(u uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&u)) }

// vcall calls method idx of a COM object.
func vcall(obj uintptr, idx int, args ...uintptr) uintptr {
	vt := *(*uintptr)(ptrOf(obj))
	fn := *(*uintptr)(ptrOf(vt + uintptr(idx)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return r
}

type meter struct {
	enum, dev, mi uintptr
	opened        time.Time
	tried         time.Time
	Ok            bool
}

func initCOM() { pCoInitializeEx.Call(0, 2) } // COINIT_APARTMENTTHREADED

func (m *meter) release() {
	for _, p := range []*uintptr{&m.mi, &m.dev, &m.enum} {
		if *p != 0 {
			vcall(*p, 2)
			*p = 0
		}
	}
	m.Ok = false
}

func (m *meter) open() {
	m.tried = time.Now()
	m.release()
	hr, _, _ := pCoCreateInst.Call(uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, clsctxAll,
		uintptr(unsafe.Pointer(&iidMMDeviceEnumerator)), uintptr(unsafe.Pointer(&m.enum)))
	if hr != 0 || m.enum == 0 {
		m.enum = 0
		return
	}
	// GetDefaultAudioEndpoint(eRender=0, eMultimedia=1)
	if vcall(m.enum, 4, 0, 1, uintptr(unsafe.Pointer(&m.dev))) != 0 || m.dev == 0 {
		m.release()
		return
	}
	// Activate(IID_IAudioMeterInformation)
	if vcall(m.dev, 3, uintptr(unsafe.Pointer(&iidAudioMeterInfo)), clsctxAll, 0, uintptr(unsafe.Pointer(&m.mi))) != 0 || m.mi == 0 {
		m.release()
		return
	}
	m.opened = time.Now()
	m.Ok = true
}

// Peak returns the current output peak 0..1 (0 when there is no device).
func (m *meter) Peak() float64 {
	now := time.Now()
	// Follow the default output device (headphones plugged in, etc.).
	if m.mi == 0 && now.Sub(m.tried) > 3*time.Second || m.mi != 0 && now.Sub(m.opened) > 8*time.Second {
		m.open()
	}
	if m.mi == 0 {
		return 0
	}
	var f float32
	if vcall(m.mi, 3, uintptr(unsafe.Pointer(&f))) != 0 { // GetPeakValue
		m.release()
		return 0
	}
	return float64(f)
}

func (m *meter) Close() { m.release() }

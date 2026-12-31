//go:build windows

package winhost

import (
	"fmt"
	"runtime"
	"slices"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	shell32          = windows.NewLazySystemDLL("shell32.dll")
	ole32            = windows.NewLazySystemDLL("ole32.dll")
	propsys          = windows.NewLazySystemDLL("propsys.dll")
	props            = shell32.NewProc("SHGetPropertyStoreForWindow")
	coInit           = ole32.NewProc("CoInitializeEx")
	coUninit         = ole32.NewProc("CoUninitialize")
	clearVariant     = ole32.NewProc("PropVariantClear")
	variantToString  = propsys.NewProc("PropVariantToString")
	propertyStoreIID = windows.GUID{Data1: 0x886d8eeb, Data2: 0x8cf2, Data3: 0x4446, Data4: [8]byte{0x8d, 0x02, 0xcd, 0xba, 0x1d, 0xbd, 0xcf, 0x99}}
	// FMTID_AppUserModel
	appModelFMTID = windows.GUID{Data1: 0x9f4c2855, Data2: 0x9f79, Data3: 0x4b39, Data4: [8]byte{0xa8, 0xd0, 0xe1, 0xd4, 0x2d, 0xe1, 0xd5, 0xf3}}
)

type propertyKey struct {
	FMTID windows.GUID
	PID   uint32
}

// PROPVARIANT union is 16 bytes on amd64, 8 on 386. Two uintptrs
// preserve the full original variant (including VT_EMPTY) for restoration.
type variant struct {
	VT       uint16
	Reserved [3]uint16
	Data     [2]uintptr
}
type storeVtbl struct{ QueryInterface, AddRef, Release, GetCount, GetAt, GetValue, SetValue, Commit uintptr }
type propertyStore struct{ Vtbl *storeVtbl }
type taskbarIdentity struct {
	window   *session
	store    *propertyStore
	original map[uint32]*variant
	written  map[uint32]string
}

func hrError(hr uintptr) error {
	if int32(hr) < 0 {
		return fmt.Errorf("HRESULT 0x%08x", uint32(hr))
	}
	return nil
}
func (v *variant) clear() { clearVariant.Call(uintptr(unsafe.Pointer(v))) }
func (v *variant) matches(text string) bool {
	// Only compare actual LPWSTR properties, not values coercible to text.
	// Let Windows read its native union instead of reconstructing a Go
	// pointer from the integer storage of the PROPVARIANT.
	if v.VT != 31 || v.Data[0] == 0 {
		return false
	}
	expected, err := windows.UTF16FromString(text)
	if err != nil {
		return false
	}
	// The expected string includes its terminator. A longer value returns
	// STRSAFE_E_INSUFFICIENT_BUFFER and cannot match a truncated prefix.
	actual := make([]uint16, len(expected))
	hr, _, _ := variantToString.Call(uintptr(unsafe.Pointer(v)), uintptr(unsafe.Pointer(&actual[0])), uintptr(len(actual)))
	return int32(hr) == 0 && slices.Equal(actual, expected)
}
func (s *propertyStore) get(pid uint32) (*variant, error) {
	key := propertyKey{appModelFMTID, pid}
	value := new(variant)
	hr, _, _ := syscall.SyscallN(s.Vtbl.GetValue, uintptr(unsafe.Pointer(s)), uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(value)))
	if err := hrError(hr); err != nil {
		value.clear()
		return nil, err
	}
	return value, nil
}
func (s *propertyStore) set(pid uint32, v *variant) error {
	key := propertyKey{appModelFMTID, pid}
	hr, _, _ := syscall.SyscallN(s.Vtbl.SetValue, uintptr(unsafe.Pointer(s)), uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(v)))
	return hrError(hr)
}
func (s *propertyStore) setText(pid uint32, text string) error {
	wide, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return err
	}
	// The native union stores the string as uintptr, which does not itself
	// keep Go memory live or pinned across the COM call.
	var pin runtime.Pinner
	pin.Pin(wide)
	defer pin.Unpin()
	value := variant{VT: 31, Data: [2]uintptr{uintptr(unsafe.Pointer(wide)), 0}}
	return s.set(pid, &value)
}

var propOrder = []uint32{2, 3, 4, 5}

func installIdentity(w *session, icon, launcher string) *taskbarIdentity {
	if !w.valid() {
		return nil
	}
	hr, _, _ := coInit.Call(0, 2)
	if err := hrError(hr); err != nil {
		w.log("COM unavailable: %v", err)
		return nil
	}
	var store *propertyStore
	hr, _, _ = props.Call(w.hwnd, uintptr(unsafe.Pointer(&propertyStoreIID)), uintptr(unsafe.Pointer(&store)))
	if err := hrError(hr); err != nil || store == nil {
		coUninit.Call()
		w.log("Property store unavailable: %v", err)
		return nil
	}
	id := &taskbarIdentity{w, store, map[uint32]*variant{}, map[uint32]string{}}
	fail := func(err error) *taskbarIdentity {
		w.log("Taskbar identity not applied: %v", err)
		id.close()
		return nil
	}
	prevent, err := store.get(9)
	if err != nil {
		return fail(err)
	}
	allowed := prevent.VT == 0 || (prevent.VT == 11 && uint16(prevent.Data[0]) == 0)
	prevent.clear()
	if !allowed {
		return fail(fmt.Errorf("host prevents pinning or returned unknown policy"))
	}
	values := map[uint32]string{
		2: "\"" + launcher + "\"",
		3: icon + ",0", 4: "Marchine", 5: "AlbenoirStudio.Marchine.Dev",
	}
	for _, pid := range propOrder {
		if !w.valid() {
			return fail(fmt.Errorf("window changed"))
		}
		old, err := store.get(pid)
		if err != nil {
			return fail(err)
		}
		id.original[pid] = old
	}
	for _, pid := range propOrder {
		if !w.valid() {
			return fail(fmt.Errorf("window changed"))
		}
		text := values[pid]
		if id.original[pid].matches(text) {
			continue
		}
		id.written[pid] = text
		if err := store.setText(pid, text); err != nil {
			return fail(err)
		}
		current, err := store.get(pid)
		if err != nil {
			return fail(err)
		}
		ok := current.matches(text)
		current.clear()
		if !ok {
			return fail(fmt.Errorf("property %d readback mismatch", pid))
		}
	}
	w.log("Taskbar properties read back successfully: AlbenoirStudio.Marchine.Dev")
	return id
}

func (id *taskbarIdentity) close() {
	for _, pid := range propOrder {
		text, ok := id.written[pid]
		if !ok || !id.window.valid() {
			continue
		}
		current, err := id.store.get(pid)
		if err != nil {
			continue
		}
		match := current.matches(text)
		current.clear()
		if match {
			if err := id.store.set(pid, id.original[pid]); err != nil {
				id.window.log("Property %d restore: %v", pid, err)
			}
		}
	}
	for _, old := range id.original {
		old.clear()
	}
	syscall.SyscallN(id.store.Vtbl.Release, uintptr(unsafe.Pointer(id.store)))
	coUninit.Call()
}

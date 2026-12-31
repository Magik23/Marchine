//go:build windows

package winhost

import (
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestTaskbarVariantMatchesExactUTF16(t *testing.T) {
	const text = "Marchine – 游戏"
	wide, err := windows.UTF16PtrFromString(text)
	if err != nil {
		t.Fatal(err)
	}
	var pin runtime.Pinner
	pin.Pin(wide)
	defer pin.Unpin()
	// This test variant borrows pinned Go memory; do not PropVariantClear it.
	v := variant{VT: 31, Data: [2]uintptr{uintptr(unsafe.Pointer(wide)), 0}}
	for _, tc := range []struct {
		text string
		want bool
	}{
		{text, true},
		{"Marchine", false},
		{text + " extra", false},
		{"marchine – 游戏", false},
		{"", false},
		{"Marchine\x00", false},
	} {
		if got := v.matches(tc.text); got != tc.want {
			t.Errorf("matches(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
	for _, v := range []variant{{}, {VT: 31}, {VT: 11, Data: [2]uintptr{1, 0}}} {
		if v.matches("") {
			t.Errorf("non-string or null variant matched: %+v", v)
		}
	}
	empty, err := windows.UTF16PtrFromString("")
	if err != nil {
		t.Fatal(err)
	}
	pin.Pin(empty)
	emptyVariant := variant{VT: 31, Data: [2]uintptr{uintptr(unsafe.Pointer(empty)), 0}}
	if !emptyVariant.matches("") || emptyVariant.matches("Marchine") {
		t.Fatal("empty LPWSTR comparison failed")
	}
}

//go:build windows

//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package logger

import (
	"syscall"
	"unsafe"
)

const enableVirtualTerminalProcessing = 0x0004

func enableConsoleANSI() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getMode := kernel32.NewProc("GetConsoleMode")
	setMode := kernel32.NewProc("SetConsoleMode")
	for _, std := range []int{syscall.STD_OUTPUT_HANDLE, syscall.STD_ERROR_HANDLE} {
		h, err := syscall.GetStdHandle(std)
		if err != nil || h == 0 || h == syscall.InvalidHandle {
			continue
		}
		var mode uint32
		r, _, _ := getMode.Call(uintptr(h), uintptr(unsafe.Pointer(&mode)))
		if r != 0 && (mode&enableVirtualTerminalProcessing) == 0 {
			_, _, _ = setMode.Call(uintptr(h), uintptr(mode|enableVirtualTerminalProcessing))
		}
	}
}

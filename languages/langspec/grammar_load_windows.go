//go:build windows

package langspec

import (
	"fmt"
	"syscall"
	"unsafe"
)

func loadGrammarLanguage(libPath, symbol string) (unsafe.Pointer, error) {
	dll, err := syscall.LoadDLL(libPath)
	if err != nil {
		return nil, fmt.Errorf("LoadDLL: %w", err)
	}
	proc, err := dll.FindProc(symbol)
	if err != nil {
		_ = dll.Release()
		return nil, fmt.Errorf("FindProc %s: %w", symbol, err)
	}
	addr, _, _ := proc.Call()
	if addr == 0 {
		_ = dll.Release()
		return nil, fmt.Errorf("entry point %s returned a nil TSLanguage", symbol)
	}
	return unsafe.Pointer(addr), nil //nolint:govet,unsafeptr
}

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var (
	modUser32  = syscall.MustLoadDLL("user32.dll")
	modKernel32 = syscall.MustLoadDLL("kernel32.dll")
	modShell32  = syscall.MustLoadDLL("shell32.dll")

	procOpenClipboard          = modUser32.MustFindProc("OpenClipboard")
	procCloseClipboard         = modUser32.MustFindProc("CloseClipboard")
	procEmptyClipboard         = modUser32.MustFindProc("EmptyClipboard")
	procSetClipboardData       = modUser32.MustFindProc("SetClipboardData")
	procGetClipboardData       = modUser32.MustFindProc("GetClipboardData")
	procIsClipboardFormatAvail = modUser32.MustFindProc("IsClipboardFormatAvailable")

	procGlobalAlloc  = modKernel32.MustFindProc("GlobalAlloc")
	procGlobalLock   = modKernel32.MustFindProc("GlobalLock")
	procGlobalUnlock = modKernel32.MustFindProc("GlobalUnlock")
	procGlobalFree   = modKernel32.MustFindProc("GlobalFree")

	procDragQueryFileW = modShell32.MustFindProc("DragQueryFileW")

	cfDrop       = uintptr(15) // CF_HDROP
	gmemMoveable = uintptr(0x0002)
)

const dropFilesHeaderSize = 20

type FileData struct {
	Extension string
	Data      []byte
}

func clipboardTempDir() string {
	dir := filepath.Join(os.TempDir(), "clipboard-files")
	os.MkdirAll(dir, 0700)
	return dir
}

func cleanupClipboardFiles() {
	dir := clipboardTempDir()
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		os.Remove(filepath.Join(dir, e.Name()))
	}
}

func putFileOnClipboard(ext string, data []byte) error {
	dir := clipboardTempDir()
	name := fmt.Sprintf("clip_%d%s", time.Now().UnixNano(), ext)
	filePath := filepath.Join(dir, name)

	if err := os.WriteFile(filePath, data, 0600); err != nil {
		return fmt.Errorf("write temp file: %w", err)
	}

	pathUTF16, err := syscall.UTF16FromString(filePath)
	if err != nil {
		return fmt.Errorf("encode path: %w", err)
	}

	pathByteLen := len(pathUTF16) * 2
	totalSize := dropFilesHeaderSize + pathByteLen

	hMem, _, _ := procGlobalAlloc.Call(gmemMoveable, uintptr(totalSize))
	if hMem == 0 {
		return fmt.Errorf("GlobalAlloc failed")
	}

	pMem, _, _ := procGlobalLock.Call(hMem)
	if pMem == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("GlobalLock failed")
	}

	*(*uint32)(unsafe.Pointer(pMem)) = uint32(dropFilesHeaderSize)
	*(*int32)(unsafe.Pointer(pMem + 4)) = 0
	*(*int32)(unsafe.Pointer(pMem + 8)) = 0
	*(*int32)(unsafe.Pointer(pMem + 12)) = 0
	*(*int32)(unsafe.Pointer(pMem + 16)) = 1

	for i, ch := range pathUTF16 {
		*(*uint16)(unsafe.Pointer(pMem + uintptr(dropFilesHeaderSize+i*2))) = ch
	}

	procGlobalUnlock.Call(hMem)

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	for {
		r, _, _ := procOpenClipboard.Call(0)
		if r != 0 {
			break
		}
	}
	defer procCloseClipboard.Call(0)

	procEmptyClipboard.Call(0)

	r, _, callErr := procSetClipboardData.Call(cfDrop, hMem)
	if r == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("SetClipboardData failed: %v", callErr)
	}

	return nil
}

func getFileFromClipboard() (*FileData, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	r, _, _ := procIsClipboardFormatAvail.Call(cfDrop)
	if r == 0 {
		return nil, fmt.Errorf("no file data on clipboard")
	}

	for {
		r, _, _ := procOpenClipboard.Call(0)
		if r != 0 {
			break
		}
	}
	defer procCloseClipboard.Call(0)

	hMem, _, _ := procGetClipboardData.Call(cfDrop)
	if hMem == 0 {
		return nil, fmt.Errorf("GetClipboardData failed")
	}

	count, _, _ := procDragQueryFileW.Call(hMem, 0xFFFFFFFF, 0, 0)
	if count == 0 {
		return nil, fmt.Errorf("no files in clipboard drop")
	}

	pathLen, _, _ := procDragQueryFileW.Call(hMem, 0, 0, 0)
	buf := make([]uint16, pathLen+1)
	procDragQueryFileW.Call(hMem, 0, uintptr(unsafe.Pointer(&buf[0])), pathLen+1)
	filePath := syscall.UTF16ToString(buf)

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file %s: %w", filePath, err)
	}

	ext := filepath.Ext(filePath)
	return &FileData{Extension: ext, Data: data}, nil
}

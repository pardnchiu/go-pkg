package filesystem

import (
	"bytes"
	"path/filepath"
	"syscall"
	"unsafe"
)

const (
	O_EVTONLY  = 0x8000
	MAXPATHLEN = 1024
)

func diskPath(path string) (string, bool) {
	fd, err := syscall.Open(path, O_EVTONLY|syscall.O_NONBLOCK|syscall.O_NOCTTY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return "", false
	}
	defer syscall.Close(fd)

	var buf [MAXPATHLEN]byte
	if _, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_GETPATH, uintptr(unsafe.Pointer(&buf[0]))); errno != 0 {
		return "", false
	}
	raw, _, _ := bytes.Cut(buf[:], []byte{0})
	return string(raw), len(raw) > 0
}

func realName(path string) string {
	parent := filepath.Dir(path)
	if parent == path {
		return path
	}

	dir, ok := diskPath(parent)
	if !ok {
		dir = realName(parent)
	}
	base := filepath.Base(path)
	if disk, ok := diskPath(path); ok {
		if name := filepath.Base(disk); foldName(name) == foldName(base) {
			base = name
		}
	}
	return filepath.Join(dir, base)
}

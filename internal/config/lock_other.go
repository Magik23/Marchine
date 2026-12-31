//go:build !windows

package config

import (
	"golang.org/x/sys/unix"
	"os"
)

func lockConfig(f *os.File) (func(), error) {
	fd := int(f.Fd())
	err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB)
	return func() { _ = unix.Flock(fd, unix.LOCK_UN) }, err
}

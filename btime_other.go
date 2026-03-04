//go:build !linux

package main

import (
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// fileTimes returns (birthtime, mtime) for path.
// On Darwin/BSD, unix.Stat_t has Birthtimespec.
// Falls back to mtime if unavailable.
func fileTimes(path string, fi os.FileInfo) (birthtime, mtime time.Time) {
	mtime = fi.ModTime()
	var st unix.Stat_t
	if err := unix.Stat(path, &st); err != nil {
		return mtime, mtime
	}
	// Birthtimespec is available on Darwin, FreeBSD, etc.
	sec := st.Birthtimespec.Sec
	nsec := st.Birthtimespec.Nsec
	if sec == 0 {
		return mtime, mtime
	}
	return time.Unix(sec, nsec), mtime
}

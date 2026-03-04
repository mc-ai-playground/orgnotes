//go:build linux

package main

import (
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// fileTimes returns (birthtime, mtime) for path.
// Uses statx(2) via x/sys/unix to get btime. Falls back to mtime if
// statx fails or the filesystem returns a zero birthtime.
func fileTimes(path string, fi os.FileInfo) (birthtime, mtime time.Time) {
	mtime = fi.ModTime()
	var stx unix.Statx_t
	err := unix.Statx(
		unix.AT_FDCWD,
		path,
		unix.AT_STATX_SYNC_AS_STAT,
		unix.STATX_BTIME|unix.STATX_MTIME,
		&stx,
	)
	if err != nil || stx.Btime.Sec == 0 {
		return mtime, mtime
	}
	return time.Unix(stx.Btime.Sec, int64(stx.Btime.Nsec)), mtime
}

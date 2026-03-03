package memos

import (
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

func placeholder(info os.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && st.Flags&unix.SF_DATALESS != 0
}

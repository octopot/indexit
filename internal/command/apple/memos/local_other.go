//go:build !darwin

package memos

import "os"

func placeholder(os.FileInfo) bool { return false }

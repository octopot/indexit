package memos

import (
	"encoding/binary"
	"io"
)

// Walk bounded QuickTime atom headers. Skip payloads, especially mdat.
// A movie duration and non-empty media data are evidence of a local file,
// not a guarantee that a particular decoder understands every track.
func atoms(f io.ReaderAt, start, end int64, visit func(string, int64, int64)) bool {
	var buf [16]byte
	topLevel := start == 0
	for count := 0; start < end; count++ {
		if count >= 4096 || end-start < 8 {
			return false
		}
		if _, err := f.ReadAt(buf[:8], start); err != nil {
			return false
		}
		size := int64(binary.BigEndian.Uint32(buf[:4]))
		header := int64(8)
		switch size {
		case 0:
			size = end - start
		case 1:
			if _, err := f.ReadAt(buf[8:], start+8); err != nil {
				return false
			}
			size = int64(binary.BigEndian.Uint64(buf[8:]))
			header = 16
		}
		if size < header || size > end-start {
			return false
		}
		kind := string(buf[4:8])
		visit(kind, start+header, start+size)
		start += size
		// Some Voice Memos files end with a few stray text bytes after
		// a complete moov. Never relax the bounds of a declared atom.
		if n := end - start; topLevel && kind == "moov" && n > 0 && n < 8 {
			if _, err := f.ReadAt(buf[:n], start); err != nil {
				return false
			}
			for _, b := range buf[:n] {
				if b < ' ' || b > '~' {
					return false
				}
			}
			return true
		}
	}
	return true
}

func mediaDuration(f io.ReaderAt, size int64) float64 {
	var media, header bool
	var seconds float64
	ok := atoms(f, 0, size, func(kind string, start, end int64) {
		switch kind {
		case "mdat":
			media = media || end > start
		case "moov":
			header = atoms(f, start, end, func(key string, a, b int64) {
				if key != "mvhd" || b-a < 20 {
					return
				}
				var buf [32]byte
				if _, err := f.ReadAt(buf[:min(32, b-a)], a); err != nil {
					return
				}
				var scale uint32
				var duration uint64
				switch buf[0] {
				case 0:
					scale = binary.BigEndian.Uint32(buf[12:16])
					duration = uint64(binary.BigEndian.Uint32(buf[16:20]))
					if duration == 1<<32-1 {
						return
					}
				case 1:
					if b-a < 32 {
						return
					}
					scale = binary.BigEndian.Uint32(buf[20:24])
					duration = binary.BigEndian.Uint64(buf[24:32])
					if duration == 1<<64-1 {
						return
					}
				}
				if scale != 0 {
					seconds = float64(duration) / float64(scale)
				}
			})
		}
	})
	if !ok || !media || !header {
		return 0
	}
	return seconds
}

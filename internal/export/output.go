// Package export writes private files and formats document metadata.
package export

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

func Filename(id, title, fallback, format string) string {
	stem := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, title)
	runes := []rune(stem)
	stem = strings.Trim(string(runes[:min(40, len(runes))]), "-")
	if stem == "" {
		stem = fallback
	}
	ext := map[string]string{"markdown": "md", "text": "txt"}[format]
	if ext == "" {
		ext = format
	}
	sum := sha256.Sum256([]byte(id))
	return fmt.Sprintf("%s-%x.%s", stem, sum[:8], ext)
}

// YAML treats raw NEL as a line break and rejects several other C1 controls.
func YAMLQuote(s string) string {
	raw, _ := json.Marshal(s)
	var escaped strings.Builder
	for _, r := range string(raw) {
		if r >= 0x7f && r <= 0x9f {
			fmt.Fprintf(&escaped, "\\u%04x", r)
		} else {
			escaped.WriteRune(r)
		}
	}
	return escaped.String()
}

func File(root *os.Root, name string, write func(io.Writer) error) error {
	f, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	original, err := f.Stat()
	if err == nil {
		err = write(f)
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return errors.Join(err, RemoveIfSame(root, name, original))
	}
	return nil
}

// RemoveIfSame checks that a failed export still owns the path. Another
// process may have moved our file and created a new one under that name.
func RemoveIfSame(root *os.Root, name string, original os.FileInfo) error {
	current, err := root.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if original == nil || !os.SameFile(original, current) {
		return nil
	}
	return root.Remove(name)
}

package launch

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"strings"
)

const promptLine = "prompt for credentials:i:1"

// AllowSavedCredentials turns off "Always ask for credentials" in the
// Default.rdp at path. `mstsc /v:` takes every setting it is not given from
// that file, and with this one on it asks for the login even though the
// launcher has just saved it (2026-12-07). mstsc has no argument for it, and
// an .rdp file of our own would raise a security warning.
//
// Only the digit is overwritten, in place: the rest of the person's settings,
// the encoding and the hidden attribute stay as they are. A missing file is
// fine (mstsc's default is not to ask) and is not created.
func AllowSavedCredentials(path string) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	offsets := promptDigits(data)
	if len(offsets) == 0 {
		return nil
	}
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	for _, off := range offsets {
		if _, err := f.WriteAt([]byte{'0'}, off); err != nil {
			_ = f.Close()
			return err
		}
	}
	return f.Close()
}

// promptDigits returns the byte offset of the "1" in every promptLine that is
// a whole line. mstsc writes UTF-16LE with a BOM; a file edited by hand may be
// plain text.
func promptDigits(data []byte) []int64 {
	start, width := 0, 1
	if bytes.HasPrefix(data, []byte{0xFF, 0xFE}) {
		start, width = 2, 2
	}
	var offsets []int64
	var line []byte
	lineStart := start
	flush := func() {
		if strings.EqualFold(strings.TrimRight(string(line), "\r"), promptLine) {
			offsets = append(offsets, int64(lineStart+(len(promptLine)-1)*width))
		}
		line = line[:0]
	}
	for i := start; i+width <= len(data); i += width {
		c := data[i]
		if width == 2 && data[i+1] != 0 {
			c = 0 // not Latin, so not part of the line looked for
		}
		if c == '\n' {
			flush()
			lineStart = i + width
			continue
		}
		line = append(line, c)
	}
	flush()
	return offsets
}

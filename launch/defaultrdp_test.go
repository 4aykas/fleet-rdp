package launch

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf16"
)

// utf16File encodes s the way mstsc writes Default.rdp: UTF-16LE with a BOM.
func utf16File(s string) []byte {
	out := []byte{0xFF, 0xFE}
	for _, u := range utf16.Encode([]rune(s)) {
		out = binary.LittleEndian.AppendUint16(out, u)
	}
	return out
}

func plainFile(s string) []byte { return []byte(s) }

func TestAllowSavedCredentials(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"on", "full address:s:сервер\r\nprompt for credentials:i:1\r\nuse multimon:i:0\r\n", "full address:s:сервер\r\nprompt for credentials:i:0\r\nuse multimon:i:0\r\n"},
		{"first line", "prompt for credentials:i:1\r\n", "prompt for credentials:i:0\r\n"},
		{"last line without a newline", "a:i:1\r\nprompt for credentials:i:1", "a:i:1\r\nprompt for credentials:i:0"},
		{"other case", "Prompt For Credentials:i:1\r\n", "Prompt For Credentials:i:0\r\n"},
		{"given twice", "prompt for credentials:i:1\nprompt for credentials:i:1\n", "prompt for credentials:i:0\nprompt for credentials:i:0\n"},
		{"already off", "prompt for credentials:i:0\r\n", "prompt for credentials:i:0\r\n"},
		{"absent", "use multimon:i:1\r\n", "use multimon:i:1\r\n"},
		{"inside another value", "alternate shell:s:prompt for credentials:i:1\r\n", "alternate shell:s:prompt for credentials:i:1\r\n"},
		{"another number", "prompt for credentials:i:10\r\n", "prompt for credentials:i:10\r\n"},
		{"empty", "", ""},
	}
	for enc, encode := range map[string]func(string) []byte{"utf16": utf16File, "plain": plainFile} {
		for _, c := range cases {
			t.Run(enc+"/"+c.name, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "Default.rdp")
				if err := os.WriteFile(path, encode(c.in), 0o600); err != nil {
					t.Fatal(err)
				}
				if err := AllowSavedCredentials(path); err != nil {
					t.Fatal(err)
				}
				got, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(got, encode(c.want)) {
					t.Errorf("got %q, want %q", got, encode(c.want))
				}
			})
		}
	}
}

func TestAllowSavedCredentialsMissingFileIsNotCreated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Default.rdp")
	if err := AllowSavedCredentials(path); err != nil {
		t.Fatalf("got %v, want nil", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the file must not be created: %v", err)
	}
}

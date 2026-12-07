//go:build windows

package launch

import (
	"path/filepath"

	"golang.org/x/sys/windows"
)

// DefaultRdpPath is where mstsc keeps its default settings. The known folder,
// not %USERPROFILE%\Documents: OneDrive and folder redirection move it.
func DefaultRdpPath() (string, error) {
	dir, err := windows.KnownFolderPath(windows.FOLDERID_Documents, windows.KF_FLAG_DEFAULT)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Default.rdp"), nil
}

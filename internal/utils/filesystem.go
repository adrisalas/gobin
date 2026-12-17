package utils

import (
	"net/http"
	"path/filepath"
)

type NeuteredFileSystem struct {
	FS http.FileSystem
}

// Disable file directory listing (default behaviour for http.Dir())
func (nfs NeuteredFileSystem) Open(path string) (http.File, error) {
	f, err := nfs.FS.Open(path)
	if err != nil {
		return nil, err
	}

	s, err := f.Stat()
	if err != nil {
		return nil, err
	}

	if s.IsDir() {
		index := filepath.Join(path, "index.html")
		if _, err := nfs.FS.Open(index); err != nil {
			closeErr := f.Close()
			if closeErr != nil {
				return nil, closeErr
			}

			return nil, err
		}
	}

	return f, nil
}

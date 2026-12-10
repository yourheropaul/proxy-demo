package proxytest

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"

	"github.com/yourheropaul/proxy-demo"
)

type FileStore map[string][]byte

func NewFileStoreFS(root fs.FS, path string) (FileStore, error) {
	store := FileStore{}

	re, err := regexp.Compile(`--8<-- "(.+)"`)
	if err != nil {
		return nil, err
	}

	if err := fs.WalkDir(root, path, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		if filepath.Ext(path) != ".md" {
			return nil
		}

		file, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}

		for _, matches := range re.FindAllStringSubmatch(string(file), -1) {
			content, err := fs.ReadFile(root, matches[1])
			if err != nil {
				return fmt.Errorf("failed to load %s: %s", matches[1], err.Error())
			}

			store[filepath.Base(matches[1])] = content
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return store, nil
}

func NewDocsFileStore() (FileStore, error) {
	return NewFileStoreFS(core.DocsFS, ".")
}

func (f FileStore) Get(key string) ([]byte, error) {
	value, ok := f[key]
	if !ok {
		return []byte{}, fmt.Errorf("no value for '%s'", key)
	}
	return value, nil
}

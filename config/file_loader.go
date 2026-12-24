package config

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/alioth-center/cornerstone/concurrent"
	"github.com/alioth-center/cornerstone/utils/values"
	"golang.org/x/sync/errgroup"
)

type fileLoader struct {
	initLock     atomic.Bool
	deserializer Deserializer
	loadLock     sync.Once
	files        map[string]*os.File
	namespaces   concurrent.Map[string, *bytes.Buffer]
}

func (l *fileLoader) LoadDir(path string) (err error) {
	l.loadLock.Do(func() {
		info, checkErr := os.Stat(path)
		if checkErr != nil {
			err = checkErr

			return
		}
		if !info.IsDir() {
			err = ErrFileNotExist

			return
		}

		entries, readErr := os.ReadDir(path)
		if readErr != nil {
			err = readErr

			return
		}

		type fileEntry struct {
			file      *os.File
			namespace string
		}
		files := make([]fileEntry, len(entries))
		eg := errgroup.Group{}
		for idx, entry := range entries {
			eg.Go(func() error {
				if entry.IsDir() {
					return nil
				}

				filename := entry.Name()
				ext := filepath.Ext(filename)
				if ext != l.deserializer.Extension() {
					return nil
				}

				conf, readFileErr := os.Open(filepath.Join(path, filename))
				if readFileErr != nil {
					return readFileErr
				}
				namespace := strings.TrimSuffix(filename, ext)
				files[idx] = fileEntry{file: conf, namespace: namespace}

				return nil
			})
		}

		if loadErr := eg.Wait(); loadErr != nil {
			for _, entry := range files {
				if entry.file != nil {
					values.IgnoreError(entry.file.Close())
				}
			}
			err = loadErr

			return
		}

		for _, entry := range files {
			if entry.file == nil {
				continue
			}
			l.files[entry.namespace] = entry.file
		}

		l.initLock.Store(true)
	})

	return err
}

func (l *fileLoader) GetByNamespace(namespace string, receiver any) (err error) {
	if !l.initLock.Load() {
		return ErrConcurrentNotAllowed
	}

	file, existFile := l.files[namespace]
	if !existFile || file == nil {
		return ErrNamespaceNotExist
	}
	if buffer, existBuffer := l.namespaces.Get(namespace); existBuffer {
		return l.deserializer.Decode(bytes.NewBuffer(buffer.Bytes()), receiver)
	}

	content, readErr := io.ReadAll(file)
	if readErr != nil {
		return readErr
	}
	values.IgnoreError(file.Close())
	buffer := bytes.NewBuffer(content)
	l.namespaces.Set(namespace, buffer)

	return l.deserializer.Decode(bytes.NewBuffer(content), receiver)
}

func NewYamlFileLoader() FileLoader {
	return &fileLoader{
		deserializer: &yamlDeserializer{},
		loadLock:     sync.Once{},
		files:        map[string]*os.File{},
		namespaces:   concurrent.NewRwMap[string, *bytes.Buffer](),
	}
}

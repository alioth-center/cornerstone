package storage

import (
	"bytes"
	"context"
	"os"
	"path/filepath"

	srvlog "github.com/alioth-center/cornerstone/logger/service"
	"github.com/alioth-center/cornerstone/utils/values"
)

type fileStorage struct {
	wd     string
	logger srvlog.ServiceLogger
}

func (f *fileStorage) ReadFile(ctx context.Context, path string) (content *bytes.Buffer, err error) {
	if exist, checkErr := f.Exists(ctx, path); checkErr != nil {
		f.logger.Error(srvlog.NewField(ctx).ErrorWithCause(checkErr, CauseReasonFileSystem, "failed to check read file existence"))

		return nil, ErrStorageReadFailed
	} else if !exist {
		f.logger.Info(srvlog.NewField(ctx).Messagef("file does not exist").Data(path))

		return nil, ErrStorageResourceNotExist
	}

	file, readErr := os.ReadFile(filepath.Join(f.wd, path))
	if readErr != nil {
		f.logger.Error(srvlog.NewField(ctx).ErrorWithCause(readErr, CauseReasonFileSystem, "failed to read local file"))

		return nil, ErrStorageReadFailed
	}

	return bytes.NewBuffer(file), nil
}

func (f *fileStorage) WriteFile(ctx context.Context, path string, content *bytes.Buffer) (err error) {
	if writeErr := os.WriteFile(filepath.Join(f.wd, path), content.Bytes(), 0o755); writeErr != nil {
		f.logger.Error(srvlog.NewField(ctx).ErrorWithCause(writeErr, CauseReasonFileSystem, "failed to write local file"))

		return ErrStorageWriteFailed
	}

	return nil
}

func (f *fileStorage) Exists(ctx context.Context, path string) (exist bool, err error) {
	_, checkErr := os.Stat(filepath.Join(f.wd, path))
	if checkErr == nil {
		return true, nil
	}
	if os.IsNotExist(checkErr) {
		return false, nil
	}
	f.logger.Error(srvlog.NewField(ctx).ErrorWithCause(checkErr, CauseReasonFileSystem, "failed to check existence of local file"))

	return false, ErrStorageReadFailed
}

func (f *fileStorage) ListFiles(ctx context.Context, prefix string) (files []string, err error) {
	dirPath := filepath.Join(f.wd, prefix)

	entries, readErr := os.ReadDir(dirPath)
	if readErr != nil {
		if os.IsNotExist(readErr) {
			f.logger.Info(srvlog.NewField(ctx).Messagef("directory does not exist").Data(dirPath))

			return nil, ErrStorageResourceNotExist
		}
		f.logger.Error(srvlog.NewField(ctx).ErrorWithCause(readErr, CauseReasonFileSystem, "failed to read local directory"))

		return nil, ErrStorageReadFailed
	}

	files = make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			files = append(files, entry.Name())
		}
	}

	return files, nil
}

func NewFileStorage(workDirectory string, logger srvlog.ServiceLogger) (storage Storage, err error) {
	fileInfo, checkErr := os.Stat(workDirectory)
	if checkErr == nil {
		if fileInfo.IsDir() {
			return &fileStorage{wd: workDirectory, logger: logger}, nil
		}

		return nil, ErrStorageUnavailable
	}
	if os.IsNotExist(checkErr) {
		values.IgnoreError(os.MkdirAll(workDirectory, os.ModePerm))

		return &fileStorage{wd: workDirectory, logger: logger}, nil
	}

	return nil, checkErr
}

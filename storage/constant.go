package storage

import "errors"

const (
	CauseReasonS3Storage  = "s3_storage"
	CauseReasonFileSystem = "file_system"
)

var (
	ErrStorageUnavailable      = errors.New("storage unavailable")
	ErrStorageResourceNotExist = errors.New("storage resource does not exist")
	ErrStorageReadFailed       = errors.New("storage read failed")
	ErrStorageWriteFailed      = errors.New("storage write failed")
)

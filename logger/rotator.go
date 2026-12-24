package logger

import (
	"path/filepath"
	"time"
)

type normalRotator struct {
	basePath string
}

func (r *normalRotator) IndexKey() string {
	return r.basePath
}

// NewNormalRotator creates a new normal rotator
func NewNormalRotator(basePath string) Rotator {
	return &normalRotator{
		basePath: basePath,
	}
}

type timeRotator struct {
	basePath     string
	namingPrefix string
	timeLayout   string
}

func (r *timeRotator) IndexKey() string {
	return filepath.Join(r.basePath, r.namingPrefix+time.Now().Format(r.timeLayout))
}

// NewTimeRotator creates a new time-based rotator
func NewTimeRotator(basePath, namingPrefix, timeLayout string) Rotator {
	return &timeRotator{
		basePath:     basePath,
		namingPrefix: namingPrefix,
		timeLayout:   timeLayout,
	}
}

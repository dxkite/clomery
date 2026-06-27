package fsx

import (
	"context"
	"clomery/pkg/logx"
	"io/fs"
	"os"
)

type candidateFs struct {
	fs         fs.FS
	candidates []string
}

func NewCandidateFs(fs fs.FS, candidate ...string) fs.FS {
	return &candidateFs{
		fs:         fs,
		candidates: candidate,
	}
}

func (c *candidateFs) Open(name string) (fs.File, error) {
	logx.G(context.TODO()).WithField("name", name).Info("Open")
	f, err := c.fs.Open(name)
	if err == nil {
		return f, nil
	}

	for _, candidate := range c.candidates {
		f, err := c.fs.Open(candidate)
		if err == nil {
			return f, nil
		}
	}

	return nil, os.ErrNotExist
}

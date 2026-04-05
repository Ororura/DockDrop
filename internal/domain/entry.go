package domain

import "time"

type Entry struct {
	Name         string
	RelativePath string
	IsDir        bool
	Size         int64
	ModTime      time.Time
}

type Directory struct {
	Path       string
	ParentPath string
	Entries    []Entry
}

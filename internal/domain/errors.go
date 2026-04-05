package domain

import "errors"

var (
	ErrInvalidPath      = errors.New("invalid path")
	ErrInvalidName      = errors.New("invalid name")
	ErrNotFound         = errors.New("not found")
	ErrConflict         = errors.New("conflict")
	ErrForbidden        = errors.New("forbidden")
	ErrExpired          = errors.New("expired")
	ErrIsDirectory      = errors.New("path points to a directory")
	ErrNotDirectory     = errors.New("path is not a directory")
	ErrInvalidOperation = errors.New("invalid operation")
)

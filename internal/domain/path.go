package domain

import (
	"path"
	"strings"
	"unicode"
)

func CleanRelativePath(input string) (string, error) {
	if strings.ContainsRune(input, 0) {
		return "", ErrInvalidPath
	}

	cleaned := strings.ReplaceAll(input, "\\", "/")
	if strings.HasPrefix(cleaned, "/") {
		return "", ErrInvalidPath
	}

	cleaned = path.Clean(cleaned)
	if cleaned == "." {
		return "", nil
	}
	if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", ErrInvalidPath
	}

	for _, segment := range strings.Split(cleaned, "/") {
		if err := ValidateName(segment); err != nil {
			return "", ErrInvalidPath
		}
	}

	return cleaned, nil
}

func ValidateName(name string) error {
	if name == "" || name == "." || name == ".." {
		return ErrInvalidName
	}
	if strings.ContainsAny(name, `/\`) {
		return ErrInvalidName
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return ErrInvalidName
		}
	}
	return nil
}

func SanitizeUploadName(raw string) (string, error) {
	cleaned := strings.ReplaceAll(raw, "\\", "/")
	name := path.Base(cleaned)
	if err := ValidateName(name); err != nil {
		return "", err
	}
	return name, nil
}

func JoinRelative(base, name string) (string, error) {
	base, err := CleanRelativePath(base)
	if err != nil {
		return "", err
	}
	if err := ValidateName(name); err != nil {
		return "", err
	}
	return CleanRelativePath(path.Join(base, name))
}

func ParentPath(rel string) string {
	if rel == "" {
		return ""
	}
	parent := path.Dir(rel)
	if parent == "." {
		return ""
	}
	return parent
}

func BaseName(rel string) string {
	if rel == "" {
		return ""
	}
	return path.Base(rel)
}

package double

import (
	"context"
	"path"
	"strings"
)

type Files struct {
	Texts   map[string]string
	Backups map[string]string
	Writes  []string
	Err     error
}

func NewFiles(texts map[string]string) *Files {
	return &Files{Texts: texts, Backups: map[string]string{}}
}

func (f *Files) Read(
	_ context.Context,
	name string,
) (string, bool, error) {
	if f.Err != nil {
		return "", false, f.Err
	}

	text, exists := f.Texts[name]

	return text, exists, nil
}

func (f *Files) Exists(_ context.Context, name string) bool {
	if _, found := f.Texts[name]; found {
		return true
	}

	for key := range f.Texts {
		if strings.HasPrefix(key, name+"/") {
			return true
		}
	}

	return false
}

func (f *Files) Write(_ context.Context, name, content string) error {
	if f.Err != nil {
		return f.Err
	}

	f.Texts[name] = content
	f.Writes = append(f.Writes, name)

	return nil
}

func (f *Files) Remove(_ context.Context, name string) error {
	if f.Err != nil {
		return f.Err
	}

	delete(f.Texts, name)
	f.Writes = append(f.Writes, "remove "+name)

	return nil
}

func (f *Files) Backup(
	_ context.Context,
	stamp, name, content string,
) error {
	if f.Err != nil {
		return f.Err
	}

	f.Backups[path.Join(stamp, name)] = content

	return nil
}

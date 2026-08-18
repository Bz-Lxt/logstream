package segment

import (
	"os"
	"path/filepath"
)

func Write(dir, name string, body []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, name), body, 0o644)
}

func Read(dir, name string) ([]byte, error) {
	return os.ReadFile(filepath.Join(dir, name))
}

func Remove(dir, name string) error {
	return os.Remove(filepath.Join(dir, name))
}

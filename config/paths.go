package config

import "path/filepath"

func SQLitePath(dir string) string { return filepath.Join(dir, "relay.sqlite") }

func WALPath(dir string) string { return filepath.Join(dir, "journal.wal") }

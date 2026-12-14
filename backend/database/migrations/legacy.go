package migrations

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
	"sync"
)

const migrationLockID int64 = 724016849341

//go:embed sql/000[1-5]_*.sql
var migrationFiles embed.FS

type migration struct {
	version  int64
	name     string
	checksum string
	sql      string
}

// Only the historical SQL bridge is checksum tracked. New migrations use the
// standard Go migration generator and Laravel's native ledger.
var loadMigrations = sync.OnceValues(func() ([]migration, error) {
	entries, err := fs.ReadDir(migrationFiles, "sql")
	if err != nil {
		return nil, err
	}
	result := make([]migration, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		versionText, _, _ := strings.Cut(name, "_")
		version, err := strconv.ParseInt(versionText, 10, 64)
		if err != nil {
			return nil, err
		}
		content, err := migrationFiles.ReadFile("sql/" + name)
		if err != nil {
			return nil, fmt.Errorf("read migration %q: %w", name, err)
		}
		digest := sha256.Sum256(content)
		result = append(result, migration{version: version, name: name, checksum: hex.EncodeToString(digest[:]), sql: string(content)})
	}
	return result, nil
})

package migrations

import (
	"embed"
	"fmt"
	"sort"

	"gorm.io/gorm"
)

//go:embed sql/*.sql
var migrationFiles embed.FS

func Run(db *gorm.DB) error {
	entries, err := migrationFiles.ReadDir("sql")
	if err != nil {
		return fmt.Errorf("read migrations directory: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)

	for _, name := range names {
		content, readErr := migrationFiles.ReadFile("sql/" + name)
		if readErr != nil {
			return fmt.Errorf("read migration %s: %w", name, readErr)
		}

		if execErr := db.Exec(string(content)).Error; execErr != nil {
			return fmt.Errorf("apply migration %s: %w", name, execErr)
		}
	}

	return nil
}


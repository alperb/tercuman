package storage

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// The schema is owned by these SQL migrations, not by the GORM models: GORM
// can't express the row-level security policies or the composite tenant
// foreign keys.
//
//go:embed migrations/*.sql
var migrationFiles embed.FS

// The api and worker can both migrate on start; this advisory lock key
// ("tercuman" in ASCII) makes them take turns.
const migrationLockKey int64 = 0x7465_7263_756d_616e

type Migration struct {
	Version int
	Name    string
	SQL     string
}

type modelSchemaMigration struct {
	Version   int `gorm:"primaryKey;autoIncrement:false"`
	Name      string
	AppliedAt time.Time `gorm:"autoCreateTime"`
}

func (modelSchemaMigration) TableName() string { return "schema_migrations" }

func Migrations() ([]Migration, error) {
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		return nil, err
	}
	migrations := make([]Migration, 0, len(entries))
	namesByVersion := map[int]string{}
	for _, entry := range entries {
		name := entry.Name()
		versionText, _, isFound := strings.Cut(name, "_")
		version, err := strconv.Atoi(versionText)
		if !isFound || err != nil || version <= 0 {
			return nil, fmt.Errorf("migration %q: name must be NNNN_description.sql", name)
		}
		if previous, isDuplicate := namesByVersion[version]; isDuplicate {
			return nil, fmt.Errorf("migrations %q and %q share version %d", previous, name, version)
		}
		namesByVersion[version] = name
		content, err := migrationFiles.ReadFile(path.Join("migrations", name))
		if err != nil {
			return nil, err
		}
		migrations = append(migrations, Migration{Version: version, Name: name, SQL: string(content)})
	}
	sort.Slice(migrations, func(left, right int) bool { return migrations[left].Version < migrations[right].Version })
	return migrations, nil
}

// Migrate applies each pending migration in its own transaction. Extra steps,
// such as the job queue's own migrations, run afterwards under the same lock.
func (database *Database) Migrate(ctx context.Context, logger *slog.Logger, extraSteps ...func(context.Context) error) error {
	migrations, err := Migrations()
	if err != nil {
		return err
	}

	// A session advisory lock belongs to one connection, so everything below
	// runs on a single pinned connection.
	return database.gorm.WithContext(ctx).Connection(func(connection *gorm.DB) error {
		if err := connection.Exec("SELECT pg_advisory_lock(?)", migrationLockKey).Error; err != nil {
			return fmt.Errorf("acquire migration lock: %w", err)
		}
		defer connection.WithContext(context.WithoutCancel(ctx)).Exec("SELECT pg_advisory_unlock(?)", migrationLockKey)

		if err := connection.AutoMigrate(&modelSchemaMigration{}); err != nil {
			return err
		}
		var appliedVersions []int
		if err := connection.Model(&modelSchemaMigration{}).Pluck("version", &appliedVersions).Error; err != nil {
			return err
		}

		for _, migration := range migrations {
			if slices.Contains(appliedVersions, migration.Version) {
				continue
			}
			err := connection.Transaction(func(transaction *gorm.DB) error {
				if err := transaction.Exec(migration.SQL).Error; err != nil {
					return err
				}
				return transaction.Create(&modelSchemaMigration{Version: migration.Version, Name: migration.Name}).Error
			})
			if err != nil {
				return fmt.Errorf("migration %s: %w", migration.Name, err)
			}
			logger.Info("applied migration", "migration", migration.Name)
		}

		for _, step := range extraSteps {
			if err := step(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

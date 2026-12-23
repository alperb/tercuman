package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

var (
	// ErrorNotFound also covers rows hidden by row-level security, so callers
	// can't tell another tenant's row apart from a missing one.
	ErrorNotFound = errors.New("storage: not found")
	ErrorConflict = errors.New("storage: conflict")
	ErrorInvalid  = errors.New("storage: invalid")
)

type Database struct {
	gorm *gorm.DB
}

func Open(ctx context.Context, url string, logger *slog.Logger) (*Database, error) {
	connection, err := gorm.Open(postgres.Open(url), &gorm.Config{
		TranslateError: true,
		Logger: gormlogger.NewSlogLogger(logger, gormlogger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  gormlogger.Warn,
			IgnoreRecordNotFoundError: true,
		}),
	})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	database := &Database{gorm: connection}
	if err := database.Ping(ctx); err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	return database, nil
}

// SQL is for infrastructure that needs a database/sql handle, such as the job queue.
// Tenant data must go through InOrganization.
func (database *Database) SQL() (*sql.DB, error) { return database.gorm.DB() }

func (database *Database) Ping(ctx context.Context) error {
	connection, err := database.gorm.DB()
	if err != nil {
		return err
	}
	return connection.PingContext(ctx)
}

func (database *Database) Close() error {
	connection, err := database.gorm.DB()
	if err != nil {
		return err
	}
	return connection.Close()
}

type Transaction struct {
	gorm           *gorm.DB
	organizationID uuid.UUID
}

func (transaction *Transaction) OrganizationID() uuid.UUID { return transaction.organizationID }

// SQL lets infrastructure such as the job queue enlist in the same transaction.
func (transaction *Transaction) SQL() (*sql.Tx, error) {
	sqlTransaction, isTransaction := transaction.gorm.Statement.ConnPool.(*sql.Tx)
	if !isTransaction {
		return nil, errors.New("storage: transaction is not backed by *sql.Tx")
	}
	return sqlTransaction, nil
}

// InOrganization commits when run returns nil and rolls back otherwise. Every
// query inside sees only organizationID's rows, enforced by row-level security.
func (database *Database) InOrganization(ctx context.Context, organizationID uuid.UUID, run func(*Transaction) error) error {
	if organizationID == uuid.Nil {
		return errors.New("storage: InOrganization requires an organization id")
	}
	return database.gorm.WithContext(ctx).Transaction(func(gormTransaction *gorm.DB) error {
		// is_local = true scopes the setting to this transaction, so it can't
		// leak to the next user of the pooled connection.
		if err := gormTransaction.Exec("SELECT set_config('tercuman.organization_id', ?, true)", organizationID.String()).Error; err != nil {
			return err
		}
		return run(&Transaction{gorm: gormTransaction, organizationID: organizationID})
	})
}

func translateError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrorNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return fmt.Errorf("%w: %v", ErrorConflict, err)
	case errors.Is(err, gorm.ErrForeignKeyViolated), errors.Is(err, gorm.ErrCheckConstraintViolated):
		return fmt.Errorf("%w: %v", ErrorInvalid, err)
	}
	return err
}

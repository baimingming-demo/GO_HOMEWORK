package testutil

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var (
	envLoaded bool
	envOnce   sync.Once
)

type DBType string

const (
	DBTypeSQLite   DBType = "sqlite"
	DBTypePostgres DBType = "postgres"
	DBTypeMySQL    DBType = "mysql"
)

func loadEnv() {
	envOnce.Do(
		func() {
			_, currentFile, _, ok := runtime.Caller(0)
			if !ok {
				return
			}

			testutilDir := filepath.Dir(currentFile)
			examplesDir := filepath.Dir(testutilDir)

			envPath := filepath.Join(examplesDir, ".env")
			if err := godotenv.Load(envPath); err != nil {
				return
			}
			envLoaded = true
		})
}

func getDBType() DBType {
	loadEnv()
	dbType := os.Getenv("TEST_DB_TYPE")
	switch dbType {
	case "mysql":
		return DBTypeMySQL
	case "postgres", "postgresql":
		return DBTypePostgres
	default:
		return DBTypeSQLite
	}
}

func getDBDir() (string, error) {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		return "", os.ErrInvalid
	}

	testutilDir := filepath.Dir(currentFile)
	examplesDir := filepath.Dir(testutilDir)

	dbDir := filepath.Join(examplesDir, "db")

	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return "", err
	}
	return dbDir, nil
}

func NewTestDB(t *testing.T, filename string) *gorm.DB {
	t.Helper()
	dbType := getDBType()
	var db *gorm.DB
	var err error

	switch dbType {
	case DBTypeSQLite:
		db, err = newSQLiteDB(t, filename)
	case DBTypePostgres:
		db, err = newPostgresDB(t)
	case DBTypeMySQL:
		db, err = newMySQLDB(t)
	default:
		t.Fatalf("Unsupported database type: %s", dbType)
	}
	if err != nil {
		t.Fatalf("open database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get generic db: %v", err)
	}

	sqlDB.SetMaxIdleConns(2)
	sqlDB.SetMaxOpenConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	t.Cleanup(func() {
		_ = sqlDB.Close()
	})
	return db
}

func newMySQLDB(t *testing.T) (*gorm.DB, error) {
	loadEnv()
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		dsn = "root:bmm19961120@tcp(localhost:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local"
		t.Logf("using default MySQL DSN, set TEST_MYSQL_DSN in .env file or environment variable to override")
	}

	return gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),

		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   "",
			SingularTable: false,
			NoLowerCase:   false,
		},
	})
}

func newPostgresDB(t *testing.T) (*gorm.DB, error) {
	loadEnv()
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=password dbname=testdb port=5432 sslmode=disable TimeZone=Asia/Shanghai"
		t.Logf("using default PostgreSQL DSN, set TEST_POSTGRES_DSN in .env file or environment variable to override")
	}

	return gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),

		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   "",
			SingularTable: false,
			NoLowerCase:   false,
		},
	})
}

func newSQLiteDB(t *testing.T, filename string) (*gorm.DB, error) {
	// Get the db directory where SQLite files should be stored
	dbDir, err := getDBDir()
	if err != nil {
		return nil, err
	}

	// Ensure filename contains "sqlite"
	if filename == "" {
		filename = "test.sqlite.db"
	} else {
		// Extract base name and extension
		ext := filepath.Ext(filename)
		if ext == "" {
			ext = ".db"
		}
		base := filename[:len(filename)-len(ext)]
		if base == "" {
			base = "test"
		}
		// Check if "sqlite" is already in the filename (case-insensitive check)
		baseLower := strings.ToLower(base)
		if !strings.Contains(baseLower, "sqlite") {
			filename = base + "_sqlite" + ext
		} else {
			filename = base + ext
		}
	}

	dbPath := filepath.Join(dbDir, filename)

	return gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		// Logger configuration
		Logger: logger.Default.LogMode(logger.Info),

		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   "",
			SingularTable: false,
			NoLowerCase:   false,
			NameReplacer:  nil,
		},
	})
}

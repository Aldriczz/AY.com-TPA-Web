// Package testdb gives integration tests an isolated Postgres schema.
package testdb

import (
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Open connects to TEST_DATABASE_URL (a postgres:// URL) and skips the test when it is unset.
// The service migrations drop their tables first, so each test works in a schema of its own.
func Open(t *testing.T) *gorm.DB {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	admin, err := gorm.Open(postgres.Open(url), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	schema := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if err := admin.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatal(err)
	}

	separator := "?"
	if strings.Contains(url, "?") {
		separator = "&"
	}
	db, err := gorm.Open(postgres.Open(url+separator+"search_path="+schema), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		closeDB(db)
		if err := admin.Exec("DROP SCHEMA " + schema + " CASCADE").Error; err != nil {
			t.Error(err)
		}
		closeDB(admin)
	})
	return db
}

// Unreachable returns a database whose every query fails, as in an outage.
func Unreachable(t *testing.T) *gorm.DB {
	t.Helper()
	config := &gorm.Config{DisableAutomaticPing: true}
	// PreferSimpleProtocol connects on the first query, so that one fails instead of the setup.
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=127.0.0.1 port=1 connect_timeout=1", PreferSimpleProtocol: true}), config)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func closeDB(db *gorm.DB) {
	if conn, err := db.DB(); err == nil {
		conn.Close()
	}
}

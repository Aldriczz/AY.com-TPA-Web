package utils

import (
	"bytes"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestFailedSQLIsLoggedWithoutItsValues(t *testing.T) {
	var out bytes.Buffer
	config := GormConfig(&out)
	config.DisableAutomaticPing = true
	// PreferSimpleProtocol opens lazily, so the query fails instead of the setup.
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=127.0.0.1 port=1 connect_timeout=1", PreferSimpleProtocol: true}), config)
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()

	if db.Exec("INSERT INTO messages (content) VALUES (?)", "a private message").Error == nil {
		t.Fatal("nothing listens on port 1, so the query must fail")
	}
	if !strings.Contains(out.String(), "INSERT INTO messages") {
		t.Fatalf("the failed query was not logged: %s", &out)
	}
	if strings.Contains(out.String(), "a private message") {
		t.Errorf("the log holds the message: %s", &out)
	}
}

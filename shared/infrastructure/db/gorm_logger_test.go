package db

import (
	"bytes"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestGormLoggerDoesNotLeakQueryParameters(t *testing.T) {
	var output bytes.Buffer
	database, err := gorm.Open(
		postgres.New(postgres.Config{DSN: "host=localhost user=test dbname=test sslmode=disable"}),
		&gorm.Config{
			DryRun:               true,
			DisableAutomaticPing: true,
			Logger:               newGormLoggerWithWriter(&output),
		},
	)
	if err != nil {
		t.Fatalf("open dry-run gorm: %v", err)
	}

	const email = "guardian.private@example.com"
	database.Exec("SELECT * FROM accounts WHERE email = ?", email)

	logged := output.String()
	if strings.Contains(logged, email) {
		t.Fatalf("GORM log leaked the email parameter: %q", logged)
	}
	if logged != "" && !strings.Contains(logged, "$1") {
		t.Fatalf("GORM log should use a placeholder, got %q", logged)
	}
}

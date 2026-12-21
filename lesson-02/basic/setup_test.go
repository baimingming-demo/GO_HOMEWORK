package basic

import (
	"testing"
	"time"

	"github.com/baimingming-demo/GO_HOMEWORK/lesson-02/testutil"
)

func TestSetupDemo(t *testing.T) {
	db := testutil.NewTestDB(t, "setup.db")

	type User struct {
		ID        uint      `gorm:"primaryKey"`
		Name      string    `gorm:"size:64;not null"`
		Email     string    `gorm:"size:128;uniqueIndex;not null"`
		Age       uint8     `gorm:"not null"`
		Status    string    `gorm:"size:16;default:active;index"`
		CreatedAt time.Time `gorm:"autoCreateTime"`
		UpdatedAt time.Time `gorm:"autoUpdateTime"`
	}

	if err := db.AutoMigrate(&User{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	if err := db.Exec("DELETE FROM users").Error; err != nil {
		t.Fatalf("clear users table: %v", err)
	}

	users := []User{
		{Name: "Alice", Email: "alice@example.com", Age: 18},
		{Name: "Bob", Email: "bob@example.com", Age: 32},
		{Name: "Celine", Email: "celine@example.com", Age: 25, Status: "inactive"},
	}

	if err := db.CreateInBatches(users, 3).Error; err != nil {
		t.Fatalf("seed users: %v", err)
	}

	var count int64
	if err := db.Model(&User{}).Count(&count).Error; err != nil {
		t.Fatalf("count users: %v", err)
	}

	if count != int64(len(users)) {
		t.Fatalf("expected %d users, got %d", len(users), count)
	}

	t.Logf("created %d users", count)
}

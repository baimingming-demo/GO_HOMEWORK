package basic

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/baimingming-demo/GO_HOMEWORK/lesson-02/testutil"
	"gorm.io/gorm"
)

func TestCRUDDemo(t *testing.T) {
	db := testutil.NewTestDB(t, "crud_mysql.sql")

	type User struct {
		ID        uint      `gorm:"primaryKey"` // Primary key, auto-increment
		Name      string    // Regular field
		Email     string    `gorm:"type:varchar(128);uniqueIndex"` // Unique index for email
		Age       uint8     // Age field
		Status    string    // Status field
		CreatedAt time.Time // GORM will auto-populate on create
		UpdatedAt time.Time
	}

	if err := db.AutoMigrate(&User{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	seed := []User{
		{Name: "Alice", Email: "alice@example.com", Age: 28, Status: "active"},
		{Name: "Alice1", Email: "alice1@example.com", Age: 28, Status: "active"},
		{Name: "Alice2", Email: "alice2@example.com", Age: 28, Status: "inactive"},
		{Name: "Alice3", Email: "alice3@example.com", Age: 28, Status: "inactive"},
		{Name: "Bob", Email: "bob@example.com", Age: 31, Status: "active"},
		{Name: "Bob1", Email: "bob1@example.com", Age: 32, Status: "active"},
		{Name: "Bob2", Email: "bob2@example.com", Age: 33, Status: "inactive"},
		{Name: "Bob3", Email: "bob3example.com", Age: 34, Status: "inactive"},
	}

	if err := db.Create(&seed).Error; err != nil {
		t.Fatalf("seed users: %v", err)
	}

	t.Run("create", func(t *testing.T) {
		u := User{Name: "Diane", Email: "diane@example.com", Age: 30, Status: "active"}
		if err := db.Create(&u).Error; err != nil {
			t.Fatalf("create user: %v", err)
		}
		t.Logf("new user id=%d", u.ID)
	})

	t.Run("query/first", func(t *testing.T) {
		var user User
		if err := db.Where("status = ?", "active").First(&user).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				t.Fatalf("no active user found: %v", err)
			}
			t.Fatalf("query first active user: %v", err)
		}
		t.Logf("first active user: %+v", user)

		var userByID User
		if err := db.First(&userByID, 1).Error; err != nil {
			t.Fatalf("query user by ID: %v", err)
		}
		t.Logf("user by ID 1: %+v", userByID)
	})

	t.Run("query/take", func(t *testing.T) {
		var user User
		if err := db.Take(&user).Error; err != nil {
			t.Fatalf("take user: %v", err)
		}
		t.Logf("take user: %+v", user)

		var activeUser User
		if err := db.Where("status = ?", "inactive").Take(&activeUser).Error; err != nil {
			t.Fatalf("take active user: %v", err)
		}
		t.Logf("take active user: %+v", activeUser)
	})

	t.Run("query/find", func(t *testing.T) {
		var actives []User
		if err := db.Where("status = ?", "active").Order("created_at desc").Find(&actives).Error; err != nil {
			t.Fatalf("query actives: %v", err)
		}

		if len(actives) == 0 {
			t.Fatalf("expected at least one active user")
		}
		t.Logf("active users: %+v", actives)

		var allUsers []User
		if err := db.Find(&allUsers).Error; err != nil {
			t.Fatalf("query all users: %v", err)
		}
		t.Logf("all users count: %d", len(allUsers))
	})

	t.Run("query/scan", func(t *testing.T) {
		type UserSummary struct {
			Name   string
			Email  string
			Status string
		}
		var summaries []UserSummary

		if err := db.Model(&User{}).Select("name", "email", "status").Where("status = ?", "active").Scan(&summaries).Error; err != nil {
			t.Fatalf("scan user summaries: %v", err)
		}
		t.Logf("user summaries: %+v", summaries)

		var result map[string]interface{}
		if err := db.Model(&User{}).Select("name", "email", "status").Where("email = ?", "alice@example.com").Scan(&result).Error; err != nil {
			t.Fatalf("scan to map: %v", err)
		}
		t.Logf("user as map: %+v", result)

		var count int64
		if err := db.Model(&User{}).Where("status = ?", "active").Count(&count).Error; err != nil {
			t.Fatalf("count active users: %v", err)
		}
		t.Logf("active users count: %d", count)
	})

	t.Run("update", func(t *testing.T) {
		var user User
		if err := db.First(&user, "email = ?", "diane@example.com").Error; err != nil {
			t.Errorf("load user: %v", err)
		}
		fmt.Print(&user)

		if err := db.Model(&user).Select("Age", "Status").Where("email = ?", "alice@example.com").Updates(User{Age: 31, Status: "vip"}).Error; err != nil {
			t.Fatalf("update fields: %v", err)
		}

		if err := db.First(&user, 1).Error; err != nil {
			t.Fatalf("reload user: %v", err)
		}
		if user.Age != 31 || user.Status != "vip" {
			t.Fatalf("unexpected user status: %v", user.Status)
		}
	})

	t.Run("bulk update", func(t *testing.T) {
		res := db.Model(&User{}).Where("status = ?", "inactive").Updates(map[string]any{"status": "pending_review"})
		if res.Error != nil {
			t.Fatalf("bulk update: %v", res.Error)
		}

		if res.RowsAffected == 0 {
			t.Fatalf("expected rows to be updated")
		}
	})

	t.Run("delete", func(t *testing.T) {
		var user User
		if err := db.First(&user, "email = ?", "alice@example.com").Error; err != nil {
			t.Fatalf("load user: %v", err)
		}

		if err := db.Delete(&User{}, user.ID).Error; err != nil {
			t.Fatalf("delete user: %v", err)
		}
		err := db.First(&User{}, user.ID).Error
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("expected not found, got %v", err)
		}
	})
}

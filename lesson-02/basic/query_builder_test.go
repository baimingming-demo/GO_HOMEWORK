package basic

import (
	"fmt"
	"testing"
	"time"

	"github.com/baimingming-demo/GO_HOMEWORK/lesson-02/testutil"
	"gorm.io/gorm"
)

func TestQueryBuilderDemo(t *testing.T) {
	db := testutil.NewTestDB(t, "query_mysql.sql")
	type User struct {
		ID        uint
		Name      string
		Email     string
		Age       uint8
		Status    string
		CreatedAt time.Time
	}

	if err := db.AutoMigrate(&User{}); err != nil {
		t.Fatalf("AutoMigrate failed: %v", err)
	}

	data := []User{
		{Name: "Alice", Email: "alice@example.com", Age: 28, Status: "active"},
		{Name: "Bob", Email: "bob@example.com", Age: 35, Status: "pending"},
		{Name: "Celine", Email: "celine@example.com", Age: 25, Status: "active"},
		{Name: "David", Email: "david@example.com", Age: 31, Status: "inactive"},
	}

	if err := db.Create(&data).Error; err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	paged := []User{}

	if err := db.Scopes(paginate(1, 2)).Where("status = ?", "active").Order("created_at desc").Find(&paged).Error; err != nil {
		t.Fatalf("paged query: %v", err)
	}

	if len(paged) != 2 {
		t.Fatalf("expected 2 active users, got %d", len(paged))
	}

	emailUsers := []User{}
	if err := db.Where("email LIKE ?", "a%").Select("id", "name", "email").Find(&emailUsers).Error; err != nil {
		t.Fatalf("email query: %v", err)
	}
	fmt.Print(emailUsers)
	if len(emailUsers) != 1 {
		t.Fatalf("expected 1 email user, got %d", len(emailUsers))
	}

	type StatusCount struct {
		status string
		Total  int64
	}

	counts := []StatusCount{}
	if err := db.Model(&User{}).Select("status, COUNT(*) as total").Group("status").Order("total desc").Scan(&counts).Error; err != nil {
		t.Fatalf("scan counts: %v", err)
	}
	fmt.Print(&counts)
	if len(counts) == 0 {
		t.Fatalf("expected counts result")
	}

	filtered := []User{}

	if err := db.Model(&User{}).Scopes(activeUsers(), ageBetween(20, 32), paginate(1, 3)).Select("id,name,email,age").Scan(&filtered).Error; err != nil {
		t.Fatalf("filter query: %v", err)
	}
	if len(filtered) == 0 {
		t.Fatalf("expected filtered users")
	}
}

func TestRawSQLDemo(t *testing.T) {
	db := testutil.NewTestDB(t, "raw_sql.sql")
	type User struct {
		ID          uint
		Name        string
		Age         uint8
		Status      string
		CreatedAt   time.Time
		LastLoginAt time.Time
	}
	if err := db.AutoMigrate(&User{}); err != nil {
		t.Fatalf("AutoMigrate failed: %v", err)
	}

	now := time.Now()
	data := []User{{Name: "Alice", Age: 28, Status: "active", CreatedAt: now.AddDate(0, 0, -10), LastLoginAt: now.AddDate(0, 0, -5)},
		{Name: "Bob", Age: 35, Status: "pending", CreatedAt: now.AddDate(0, 0, -20), LastLoginAt: now.AddDate(0, 0, -40)},
		{Name: "Celine", Age: 25, Status: "active", CreatedAt: now.AddDate(0, 0, -15), LastLoginAt: now.AddDate(0, 0, -60)},
	}
	if err := db.Create(&data).Error; err != nil {
		t.Fatalf("seed users: %v", err)
	}

	type StatusSummary struct {
		Status string
		Total  int64
		AvgAge float64
	}
	stats := []StatusSummary{}
	start := now.AddDate(0, 0, -60)
	end := now
	if err := db.Raw(`
		SELECT status, COUNT(*) AS total, AVG(age) AS avg_age
		FROM users
        WHERE created_at BETWEEN ? AND ?
        GROUP BY status
	`, start, end).Scan(&stats).Error; err != nil {
		t.Fatalf("raw scan: %v", err)
	}
	if len(stats) == 0 {
		t.Fatalf("expected stats summaries, got 0")
	}
	fmt.Print(stats)

	threshold := now.AddDate(0, 0, -30)
	result := db.Exec("UPDATE users SET status = ? WHERE last_login_at < ?", "inactive", threshold)
	if result.Error != nil {
		t.Fatalf("exec update: %v", result.Error)
	}
	if result.RowsAffected == 0 {
		t.Fatalf("expected affected rows")
	}

	var inactiveCount int64
	if err := db.Model(&User{}).Where("status = ?", "inactive").Count(&inactiveCount).Error; err != nil {
		t.Fatalf("get inactive count: %v", err)
	}
	if inactiveCount == 0 {
		t.Fatalf("expected inactive users after exec")
	}
}

func paginate(page, size int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if page <= 0 {
			page = 1
		}
		switch {
		case size > 100:
			size = 100
		case size <= 0:
			size = 10
		}
		offset := (page - 1) * size
		return db.Offset(offset).Limit(size)
	}
}

func activeUsers() func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("status = ?", "active")
	}
}

func ageBetween(min, max int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("age BETWEEN ? AND ?", min, max)
	}
}

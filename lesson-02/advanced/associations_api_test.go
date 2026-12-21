package advanced

import (
	"testing"

	"github.com/baimingming-demo/GO_HOMEWORK/lesson-02/testutil"
	"gorm.io/gorm"
)

func TestAssociationsAPI(t *testing.T) {
	db := testutil.NewTestDB(t, "associations-api_mysql.sql")

	if err := db.AutoMigrate(&user{}, &profile{}, &product{}, &order{}, &orderItem{}, &role{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	db.Exec("PRAGMA foreign_keys = OFF")
	db.Exec("DELETE FROM user_roles")
	db.Exec("DELETE FROM order_items")
	db.Exec("DELETE FROM orders")
	db.Exec("DELETE FROM profiles")
	db.Exec("DELETE FROM users")
	db.Exec("DELETE FROM products")
	db.Exec("DELETE FROM roles")
	db.Exec("PRAGMA foreign_keys = ON")

	roles := []role{
		{Name: "admin", Description: "系统管理员，拥有所有权限"},
		{Name: "editor", Description: "编辑者，可以创建和编辑内容"},
		{Name: "viewer", Description: "查看者，只能查看内容"},
	}
	if err := db.Create(&roles).Error; err != nil {
		t.Fatalf("seed roles: %v", err)
	}

	alice := user{
		Name:  "Alice",
		Email: "alice@example.com",
		Profile: profile{
			Nickname: "阿狸",
			Phone:    "13800000000",
			Address:  "上海市徐汇区漕河泾开发区",
		},
	}
	if err := db.Session(&gorm.Session{FullSaveAssociations: true}).Create(&alice).Error; err != nil {
		t.Fatalf("create alice: %v", err)
	}

	charlie := user{
		Name:  "Charlie",
		Email: "charlie@example.com",
	}
	if err := db.Create(&charlie).Error; err != nil {
		t.Fatalf("create charlie: %v", err)
	}

	if err := db.Model(&alice).Association("Roles").Append(&roles[0], roles[1]); err != nil {
		t.Fatalf("append roles: %v", err)
	}

	roleCount := db.Model(&alice).Association("Roles").Count()
	if roleCount != 2 {
		t.Fatalf("expect alice role count 2, got %d", roleCount)
	}

	var aliceRoles []role
	if err := db.Model(&alice).Association("Roles").Find(&aliceRoles); err != nil {
		t.Fatalf("find alice roles: %v", err)
	}
	if len(aliceRoles) != 2 {
		t.Fatalf("expected 2 roles, got %d", len(aliceRoles))
	}

	if err := db.Model(&charlie).Association("Roles").Replace(&roles[2]); err != nil {
		t.Fatalf("replace charlie roles: %v", err)
	}

	if db.Model(&charlie).Association("Roles").Count() != 1 {
		t.Fatalf("expect charlie to have 1 role")
	}

	if err := db.Model(&alice).Association("Roles").Delete(&roles[1]); err != nil {
		t.Fatalf("delete alice roles: %v", err)
	}
	if db.Model(&alice).Association("Roles").Count() != 1 {
		t.Fatalf("expected alice to have 1 role after deletion")
	}

	if err := db.Model(&charlie).Association("Roles").Clear(); err != nil {
		t.Fatalf("clear charlie roles: %v", err)
	}

	if db.Model(&charlie).Association("Roles").Count() != 0 {
		t.Fatalf("expect charlie to have 0 role after clear")
	}

}

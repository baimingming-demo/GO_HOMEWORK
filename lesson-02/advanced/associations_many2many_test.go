package advanced

import (
	"fmt"
	"testing"

	"github.com/baimingming-demo/GO_HOMEWORK/lesson-02/testutil"
	"gorm.io/gorm"
)

func TestAssociationsManyToMany(t *testing.T) {
	db := testutil.NewTestDB(t, "associations-many2many_mysql.sql")

	if err := db.AutoMigrate(&user{}, &profile{}, &product{}, &order{}, &orderItem{}, &role{}); err != nil {
		t.Fatalf("AutoMigrate failed: %v", err)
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
		t.Fatalf("Create Alice failed: %v", err)
	}

	if err := db.Model(&alice).Association("Roles").Append(&roles[0], &roles[1]); err != nil {
		t.Fatalf("append roles: %v", err)
	}

	bob := user{
		Name:  "Bob",
		Email: "bob@example.com",
		Profile: profile{
			Nickname: "鲍勃",
			Phone:    "13900000000",
			Address:  "北京市海淀区中关村",
		},
		Roles: []role{roles[1], roles[2]},
	}

	if err := db.Session(&gorm.Session{FullSaveAssociations: true}).Create(&bob).Error; err != nil {
		t.Fatalf("Create Bob failed: %v", err)
	}

	var usersWithRoles []user
	if err := db.Preload("Roles").Find(&usersWithRoles).Error; err != nil {
		t.Fatalf("preload users with roles: %v", err)
	}
	fmt.Println(usersWithRoles)

	var aliceEithRoles user
	if err := db.Preload("Roles").First(&aliceEithRoles, "email = ?", "alice@example.com").Error; err != nil {
		t.Fatalf("preload alice with roles: %v", err)
	}

	if len(aliceEithRoles.Roles) != 2 {
		t.Fatalf("expected alice to have 2 roles, have %d", len(aliceEithRoles.Roles))
	}

	var adminUsers []user
	if err := db.Preload("Roles", "name = ?", "admin").Find(&adminUsers).Error; err != nil {
		t.Fatalf("preload admin roles: %v", err)
	}

	var rolesWithUsers []role
	if err := db.Preload("Users").Find(&rolesWithUsers).Error; err != nil {
		t.Fatalf("preload roles with users: %v", err)
	}

	var adminRole role
	if err := db.Preload("Users").First(&adminRole, "name = ?", "admin").Error; err != nil {
		t.Fatalf("preload admin roles users: %v", err)
	}
	if len(adminRole.Users) == 0 {
		t.Fatalf("expected admin role to have at least one user")
	}
}

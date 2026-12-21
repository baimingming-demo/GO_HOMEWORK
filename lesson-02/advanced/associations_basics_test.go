package advanced

import (
	"testing"

	"github.com/baimingming-demo/GO_HOMEWORK/lesson-02/testutil"
	"gorm.io/gorm"
)

func TestAssociationsBasic(t *testing.T) {
	db := testutil.NewTestDB(t, "associations_basics_mysql.sql")

	if err := db.AutoMigrate(&user{}, &profile{}, &order{}, &orderItem{}, &role{}); err != nil {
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

	products := []product{
		{Name: "Go 语言圣经", Price: 10800, SKU: "BOOK-001"},
		{Name: "机械键盘", Price: 39900, SKU: "GEAR-201"},
		{Name: "人体工学椅", Price: 129900, SKU: "GEAR-301"},
	}
	if err := db.Create(&products).Error; err != nil {
		t.Fatalf("seed products: %v", err)
	}

	u := user{
		Name:  "Alice",
		Email: "alice@example.com",
		Profile: profile{
			Nickname: "阿狸",
			Phone:    "13800000000",
			Address:  "上海市徐汇区漕河泾开发区",
		},
		Orders: []order{
			{
				OrderNo:    "ORDER-20241001-001",
				Status:     "PAID",
				TotalPrice: 10800 + 39900,
				// Has Many: OrderItems within Order
				Items: []orderItem{
					{ProductID: products[0].ID, Quantity: 1, UnitPrice: products[0].Price},
					{ProductID: products[1].ID, Quantity: 1, UnitPrice: products[1].Price},
				},
			},
			{
				OrderNo:    "ORDER-20241002-002",
				Status:     "PENDING",
				TotalPrice: 2*products[2].Price + products[0].Price,
				Items: []orderItem{
					{ProductID: products[2].ID, Quantity: 2, UnitPrice: products[2].Price},
					{ProductID: products[0].ID, Quantity: 1, UnitPrice: products[0].Price},
				},
			},
		},
	}
	if err := db.Session(&gorm.Session{FullSaveAssociations: true}).Create(&u).Error; err != nil {
		t.Fatalf("seed users: %v", err)
	}

	var result user

	if err := db.Preload("Profile").Preload("Orders").Preload("Orders.Items").First(&result, "email = ?", u.Email).Error; err != nil {
		t.Fatalf("preload query: %v", err)
	}

	if result.Profile.Nickname != "阿狸" {
		t.Fatalf("profile should be loaded")
	}
	if len(result.Orders) != 2 {
		t.Fatalf("expected 2 orders, got %d", len(result.Orders))
	}
}

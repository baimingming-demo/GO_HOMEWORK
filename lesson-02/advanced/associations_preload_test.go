package advanced

import (
	"testing"

	"github.com/baimingming-demo/GO_HOMEWORK/lesson-02/testutil"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func TestAssociationsPreload(t *testing.T) {
	db := testutil.NewTestDB(t, "associations_preload.sql")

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
	if err := db.Preload("Profile").Preload("Orders", "status = ?", "PAID").Preload("Orders.Items.Product").First(&result, "email = ?", u.Email).Error; err != nil {
		t.Fatalf("preload user: %v", err)
	}

	if len(result.Orders) != 1 {
		t.Fatalf("expected 1 paid order, got %d", len(result.Orders))
	}

	var orders []order

	//Preload(clause.Associations)自动预加载当前模型中定义的所有直接关联关系
	if err := db.Model(&order{}).Preload(clause.Associations).Where("status = ?", "PAID").Find(&orders).Error; err != nil {
		t.Fatalf("load paid orders: %v", err)
	}
	if len(orders) == 0 {
		t.Fatalf("expected paid orders")
	}

	//Preload("Items", "quantity >= ?", 2)条件预加载
	//Preload("Items.Product")嵌套预加载
	var filtered []order
	if err := db.Preload("Items", "quantity >= ?", 2).Preload("Items.Product").Find(&filtered).Error; err != nil {
		t.Fatalf("conditional preload: %v", err)
	}
	if len(filtered) == 0 {
		t.Fatalf("expected paid orders")
	}
}

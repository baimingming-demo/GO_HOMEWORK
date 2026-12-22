package project

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"testing"
	"time"

	"github.com/baimingming-demo/GO_HOMEWORK/lesson-02/testutil"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 业务错误定义
var (
	errNoItems          = errors.New("order must contain at least one item")
	errOutOfStock       = errors.New("product stock is insufficient")
	errOrderAlreadyPaid = errors.New("order already paid")
)

// 用户模型
type User struct {
	ID        uint64 `gorm:"primarykey"`
	Email     string `gorm:"size:128;uniqueIndex;not null"`
	Name      string `gorm:"size:64;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// 商品模型
type Product struct {
	ID        uint   `gorm:"primarykey"`
	Name      string `gorm:"size:128;not null"`
	SKU       string `gorm:"size:32;uniqueIndex;not null"`
	Price     int64  `gorm:"not null"`
	Stock     int    `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// 订单模型
type Order struct {
	ID          uint        `gorm:"primarykey"`
	OrderNo     string      `gorm:"size:32;uniqueIndex;not null"`
	UserID      uint        `gorm:"index;not null"`
	TotalAmount int64       `gorm:"not null"` //订单总金额
	Status      string      `gorm:"size:16;index;not null"`
	PaidAt      *time.Time  `gorm:"index"` //订单支付时间
	Item        []OrderItem //订单关联项
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// 订单项模型  订单中的商品明细，记录每个商品购买的数量和单价
type OrderItem struct {
	ID        uint64 `gorm:"primarykey"`
	OrderID   uint   `gorm:"index;not null"`
	ProductID uint   `gorm:"index;not null"`
	Product   Product
	Quantity  int   `gorm:"not null"` //购买数量
	UnitPrice int64 `gorm:"not null"` //单价
	CreatedAt time.Time
	UpdatedAt time.Time
}

// 订单项输入结构
type OrderItemInput struct {
	ProductID uint
	Quantity  int
}

// 销售报表汇总结构
type SalesSummary struct {
	Day         string //销售日期
	OrderCount  int64  //订单数量
	ItemCount   int64  //商品数量
	TotalAmount int64  //销售总额
}

// 电商系统完整流程测试
// 数据模型初始化
// 初始化数据
// 下单流程
// 库存不足场景处理
// 订单支付流程
// 订单查询与预加载
// 销售报表聚合查询
func TestEcommerceFlow(t *testing.T) {
	ctx := context.Background()

	db := testutil.NewTestDB(t, "ecommerce_mysql.sql")

	if err := migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	if err := seedData(db); err != nil {
		t.Fatalf("seed data: %v", err)
	}

	//展示初始库存状态
	t.Log("== 初始库存 ==")
	products := fetchProducts(t, db)
	for _, p := range products {
		t.Logf(" - %s 库存:%d 价格:%.2f", p.Name, p.Stock, float64(p.Price)/100)
	}

	//下单流程
	t.Log("== 下单流程 ==")
	order, err := CreateOrder(ctx, db, 1, []OrderItemInput{
		{ProductID: products[0].ID, Quantity: 1},
		{ProductID: products[1].ID, Quantity: 2},
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	logOrder(t, db, order.OrderNo)

	//验证库存扣减，查询更新后的库存
	t.Log("== 库存回查 ==")
	updated := fetchProducts(t, db)
	for _, p := range updated {
		t.Logf(" - %s 库存:%d", p.Name, p.Stock)
	}

	//库存不足场景
	t.Log("== 库存不足 ==")
	_, err = CreateOrder(ctx, db, 1, []OrderItemInput{
		{ProductID: products[1].ID, Quantity: 100},
	})
	if !errors.Is(err, errOutOfStock) {
		t.Fatalf("expected out of stock, got %v", err)
	}

	//订单支付流程
	t.Log("== 标记订单支付 ==")
	if err := MarkOrderPaid(ctx, db, order.OrderNo); err != nil {
		t.Fatalf("MarkOrderPaid: %v", err)
	}
	//再次打印订单详情，验证状态和支付时间已更新
	logOrder(t, db, order.OrderNo)

	//订单总览
	t.Log("== 订单总览 ==")
	orders := fetchOrders(t, db)
	for _, o := range orders {
		t.Logf("- %s [%s] items=%d", o.OrderNo, o.Status, len(o.Item))
	}

	//销售报表
	t.Log("== 销售报表 ==")
	report, err := SalesReport(db)
	if err != nil {
		t.Fatalf("SalesReport: %v", err)
	}
	for _, row := range report {
		t.Logf("%s -> 订单:%d 商品:%d 销售额:%.2f",
			row.Day, row.OrderCount, row.ItemCount, float64(row.TotalAmount)/100)
	}
}

// 创建订单
func CreateOrder(ctx context.Context, db *gorm.DB, userID uint, items []OrderItemInput) (*Order, error) {
	//校验：订单必须包含至少一个商品
	if len(items) == 0 {
		return nil, errNoItems
	}

	var order Order
	//使用事务包装整个下单流程
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		//加载用户信息
		var user User
		if err := tx.First(&user, userID).Error; err != nil {
			return fmt.Errorf("load user: %w", err)
		}

		//收集需要查询的商品ID
		productIDs := make([]uint, 0, len(items))
		for _, item := range items {
			productIDs = append(productIDs, item.ProductID)
		}

		//锁定并加载商品信息  加锁
		var products []Product
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id in ?", productIDs).
			Find(&products).Error; err != nil {
			return fmt.Errorf("load products: %w", err)
		}

		//构建商品ID到商品对象的映射，便于快速查询
		productMap := make(map[uint]Product, len(products))
		for _, product := range products {
			productMap[product.ID] = product
		}

		//校验库存并扣减，同时计算订单总金额
		var total int64
		orderItems := make([]OrderItem, 0, len(items))
		for _, item := range items {
			//校验商品是否存在
			p, ok := productMap[item.ProductID]
			if !ok {
				return fmt.Errorf("product %d not found", item.ProductID)
			}

			//校验购买数量是否有效
			if item.Quantity <= 0 {
				return fmt.Errorf("invalid quantity for product %d", item.ProductID)
			}
			//校验库存是否充足
			if p.Stock < item.Quantity {
				return fmt.Errorf("%w: %s (需要 %d, 当前 %d)", errOutOfStock, p.Name, item.Quantity, p.Stock)
			}
			//扣减库存
			if err := tx.Model(&Product{}).
				Where("id = ?", p.ID).
				UpdateColumn("stock", gorm.Expr("stock - ?", item.Quantity)).Error; err != nil {
				return fmt.Errorf("update product: %w", err)
			}
			//计算订单项金额并累加到总金额
			line := int64(item.Quantity) * p.Price
			total += line
			//构建订单项
			orderItems = append(orderItems, OrderItem{
				ProductID: p.ID,
				Quantity:  item.Quantity,
				UnitPrice: p.Price,
			})
		}

		//生成订单号并创建订单
		order = Order{
			OrderNo:     generateOrderNo(),
			UserID:      userID,
			TotalAmount: total,
			Status:      "pending", //初始状态为待支付
			Item:        orderItems,
		}

		if err := tx.Create(&order).Error; err != nil {
			return fmt.Errorf("create order: %w", err)
		}
		return nil
	})
	// 事务失败
	if err != nil {
		return nil, err
	}
	// 事务成功
	return &order, nil
}

// 标记订单为已支付
func MarkOrderPaid(ctx context.Context, db *gorm.DB, orderNo string) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var order Order
		// 锁定并加载订单：使用 FOR UPDATE 防止并发支付
		// 如果多个请求同时支付同一订单，只有一个会成功
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("order_no = ?", orderNo).
			First(&order).Error; err != nil {
			return fmt.Errorf("mark order paid: %w", err)
		}

		//幂等性检查，如果订单已经支付，返回错误
		if order.Status == "paid" {
			return errOrderAlreadyPaid
		}

		//更新订单状态和支付时间
		now := time.Now()
		return tx.Model(&order).Updates(map[string]any{
			"status":  "paid",
			"paid_at": &now,
		}).Error
	})
}

// 销售报表
// 按日期聚合已支付订单的销售数据
// 返回每天的订单数量、商品数量和销售总额
//
// 查询逻辑：
// 1. 使用 Table 指定主表（orders）
// 2. 使用 Joins 关联订单项表（order_items）
// 3. 使用 Where 过滤已支付订单
// 4. 使用 Select 指定聚合字段：
//   - strftime: SQLite 日期格式化函数（MySQL 使用 DATE，PostgreSQL 使用 TO_CHAR）
//   - COUNT(DISTINCT): 统计不重复的订单数量
//   - SUM: 统计商品数量和销售总额
//
// 5. 使用 Group 按日期分组
// 6. 使用 Order 按日期升序排序
// 7. 使用 Scan 将结果映射到 SalesSummary 结构体
func SalesReport(db *gorm.DB) ([]SalesSummary, error) {
	var rows []SalesSummary
	err := db.Table("orders").
		Select(`DATE_FORMAT(orders.created_at,'%Y-%m-%d') AS day,
			COUNT(DISTINCT orders.id) AS order_count,
			SUM(order_items.quantity) AS item_count,
			SUM(order_items.quantity * order_items.unit_price) AS total_amount`).
		Joins("JOIN order_items ON order_items.order_id = orders.id").
		Where("orders.status = ?", "paid").
		Group("day").
		Order("day ASC").
		Scan(&rows).Error
	return rows, err
}

// 数据模型初始化
func migrate(db *gorm.DB) error {
	return db.AutoMigrate(&User{}, &Product{}, &Order{}, &OrderItem{})
}

// 初始化测试数据
func seedData(db *gorm.DB) error {
	//初始化用户数据
	var count int64
	if err := db.Model(&User{}).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		users := []User{
			{Name: "Alice", Email: "alice@example.com"},
			{Name: "Bob", Email: "bob@example.com"},
		}
		if err := db.Create(&users).Error; err != nil {
			return err
		}
	}

	//初始化商品数据
	if err := db.Model(&Product{}).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		products := []Product{
			{Name: "Go 语言权威指南", SKU: "BOOK-001", Price: 13800, Stock: 50},
			{Name: "机械键盘", SKU: "GEAR-201", Price: 39900, Stock: 20},
			{Name: "人体工学鼠标", SKU: "GEAR-301", Price: 22900, Stock: 15},
		}
		if err := db.Create(&products).Error; err != nil {
			return err
		}
	}
	return nil
}

// 生成订单号
func generateOrderNo() string {
	return fmt.Sprintf("ORD-%s-%04d", time.Now().Format("20060102"), rand.Intn(10000))
}

// 查询所有商品
func fetchProducts(t *testing.T, db *gorm.DB) []Product {
	t.Helper()
	var products []Product
	if err := db.Order("id").Find(&products).Error; err != nil {
		t.Fatalf("list products: %v", err)
	}
	return products
}

// 查询所有订单
func fetchOrders(t *testing.T, db *gorm.DB) []Order {
	t.Helper()
	var orders []Order
	if err := db.Preload("Item.Product").Order("created_at desc").Find(&orders).Error; err != nil {
		t.Fatalf("list orders: %v", err)
	}
	return orders
}

// 打印订单详情
func logOrder(t *testing.T, db *gorm.DB, orderNo string) {
	t.Helper()
	var order Order
	if err := db.Preload("Item.Product").
		First(&order, "order_no = ?", orderNo).Error; err != nil {
		t.Fatalf("query order: %v", err)
	}
	//打印订单基本信息
	t.Logf("订单 %s 状态:%s 总额:%.2f", order.OrderNo, order.Status, float64(order.TotalAmount)/100)
	//打印订单项详情
	for _, item := range order.Item {
		t.Logf("   * %s x%d 单价:%.2f", item.Product.Name, item.Quantity, float64(item.UnitPrice)/100)
	}
}

package gormsnippet

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func init() {
	if err := godotenv.Load("../.env"); err != nil {
		log.Println("no .env file found, skip")
	}
}

// OrderService 订单服务
type OrderService struct {
	db *gorm.DB
}

// NewOrderService 创建订单服务实例
func NewOrderService(db *gorm.DB) *OrderService {
	return &OrderService{db: db}
}

// BatchUpdateOrderStatus 批量更新用户订单状态
func (s *OrderService) BatchUpdateOrderStatus(updates map[int64][]string) error {
	// 使用 GORM 的事务
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 遍历Map执行批量更新
		for userID, orderIDs := range updates {
			if len(orderIDs) == 0 {
				continue // 跳过空的订单ID列表
			}

			// 构建 IN 子句的占位符：?, ?, ?
			placeholders := strings.Repeat("?,", len(orderIDs))
			placeholders = placeholders[:len(placeholders)-1] // 移除最后一个逗号

			// 构建参数列表：userID + orderIDs
			args := make([]interface{}, 0, len(orderIDs)+1)
			args = append(args, userID)
			for _, orderID := range orderIDs {
				args = append(args, orderID)
			}

			// 执行更新
			query := fmt.Sprintf("UPDATE t_order SET status = 'canceled' WHERE user_id = ? AND order_id IN (%s)", placeholders)
			if err := tx.Exec(query, args...).Error; err != nil {
				return fmt.Errorf("更新用户 %d 的订单失败: %w", userID, err)
			}
		}
		return nil
	})
}

// BatchUpdateOrderStatusSorted 批量更新用户订单状态（方案1：按固定顺序处理，避免死锁）
// 核心思路：对 user_id 排序，确保所有 goroutine 都以相同顺序获取锁
func (s *OrderService) BatchUpdateOrderStatusSorted(updates map[int64][]string) error {
	// 方案1：按固定顺序处理 - 对 user_id 排序，确保所有 goroutine 都以相同顺序获取锁
	// 这样可以避免死锁，因为所有事务都会以相同的顺序获取锁
	userIDs := make([]int64, 0, len(updates))
	for userID := range updates {
		userIDs = append(userIDs, userID)
	}
	sort.Slice(userIDs, func(i, j int) bool {
		return userIDs[i] < userIDs[j] // 按 user_id 升序排序
	})

	// 使用 GORM 的事务
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 按排序后的顺序遍历，而不是直接遍历 map
		for _, userID := range userIDs {
			orderIDs := updates[userID]
			if len(orderIDs) == 0 {
				continue // 跳过空的订单ID列表
			}

			// 构建 IN 子句的占位符：?, ?, ?
			placeholders := strings.Repeat("?,", len(orderIDs))
			placeholders = placeholders[:len(placeholders)-1] // 移除最后一个逗号

			// 构建参数列表：userID + orderIDs
			args := make([]interface{}, 0, len(orderIDs)+1)
			args = append(args, userID)
			for _, orderID := range orderIDs {
				args = append(args, orderID)
			}

			// 执行更新
			query := fmt.Sprintf("UPDATE t_order SET status = 'canceled' WHERE user_id = ? AND order_id IN (%s)", placeholders)
			if err := tx.Exec(query, args...).Error; err != nil {
				return fmt.Errorf("更新用户 %d 的订单失败: %w", userID, err)
			}
		}
		return nil
	})
}

// BatchUpdateOrderStatusWithOrder 批量更新用户订单状态（按指定顺序处理，用于模拟死锁）
// 这个方法会按照 map 遍历的顺序依次更新，由于 map 无序性，不同 goroutine 可能以不同顺序获取锁
func (s *OrderService) BatchUpdateOrderStatusWithOrder(updates map[int64][]string, goroutineID int) error {
	// 使用 GORM 的事务
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 遍历Map执行批量更新 - 注意：map 的遍历顺序是随机的！
		// 不同 goroutine 遍历同一个 map 时，可能以不同顺序访问 userID
		// 这会导致它们以不同顺序获取数据库行锁，从而可能产生死锁
		for userID, orderIDs := range updates {
			if len(orderIDs) == 0 {
				continue
			}

			// 添加随机延迟，增加竞争条件发生的概率
			time.Sleep(time.Millisecond * time.Duration(10+goroutineID*5))

			// 构建 IN 子句的占位符
			placeholders := strings.Repeat("?,", len(orderIDs))
			placeholders = placeholders[:len(placeholders)-1]

			// 构建参数列表
			args := make([]interface{}, 0, len(orderIDs)+1)
			args = append(args, userID)
			for _, orderID := range orderIDs {
				args = append(args, orderID)
			}

			// 执行更新 - 这里会获取对应 user_id 的行锁
			// 由于 map 遍历顺序随机，不同 goroutine 可能以不同顺序获取锁
			// 例如：
			// Goroutine 1: 先锁 user_id=1001，再锁 user_id=1002
			// Goroutine 2: 先锁 user_id=1002，再锁 user_id=1001
			// 这就形成了死锁条件
			query := fmt.Sprintf("UPDATE t_order SET status = 'canceled' WHERE user_id = ? AND order_id IN (%s)", placeholders)
			if err := tx.Exec(query, args...).Error; err != nil {
				return fmt.Errorf("Goroutine %d: 更新用户 %d 的订单失败: %w", goroutineID, userID, err)
			}

			log.Printf("Goroutine %d: 更新用户 %d 的订单成功", goroutineID, userID)
		}
		return nil
	})
}

func TestBatchUpdateOrderStatus(t *testing.T) {
	// 连接数据库
	dsn := os.Getenv("GORM_SNIPPET_DSN")
	if dsn == "" {
		t.Fatal("GORM_SNIPPET_DSN 环境变量未设置")
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("连接数据库失败: %v", err)
	}

	// 创建服务实例
	service := NewOrderService(db)

	// 测试数据：userID -> orderIDs
	// 注意：这个 map 会被多个 goroutine 共享，但由于 map 遍历顺序随机，
	// 不同 goroutine 可能以不同顺序访问这些 userID
	updates := map[int64][]string{
		1001: {"order001", "order002", "order003"},
		1002: {"order004", "order005"},
		1003: {"order006"},
		1004: {"order007", "order008"},
		1005: {"order009"},
	}

	// 执行批量更新
	if err := service.BatchUpdateOrderStatus(updates); err != nil {
		t.Fatalf("批量更新失败: %v", err)
	}

	t.Log("批量更新成功")
}

// TestConcurrentMapDeadlock 模拟 map 无序性导致的并发死锁场景
func TestConcurrentMapDeadlock(t *testing.T) {
	// 连接数据库
	dsn := os.Getenv("GORM_SNIPPET_DSN")
	if dsn == "" {
		t.Fatal("GORM_SNIPPET_DSN 环境变量未设置")
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("连接数据库失败: %v", err)
	}

	// 创建服务实例
	service := NewOrderService(db)

	// 共享的 map - 多个 goroutine 都会遍历这个 map
	// 关键问题：map 的遍历顺序是随机的！
	// 不同 goroutine 遍历同一个 map 时，可能以不同顺序访问键值对
	sharedUpdates := map[int64][]string{
		1001: {"order001", "order002"},
		1002: {"order003", "order004"},
		1003: {"order005"},
		1004: {"order006", "order007"},
		1005: {"order008"},
	}

	// 并发 goroutine 数量
	goroutineCount := 5
	var wg sync.WaitGroup
	var mu sync.Mutex
	errors := make([]error, 0)

	// 启动多个 goroutine，每个都遍历同一个 map
	for i := 0; i < goroutineCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// 每个 goroutine 都遍历同一个 map
			// 由于 map 遍历顺序随机，不同 goroutine 可能以不同顺序访问 userID
			// 这会导致它们以不同顺序获取数据库行锁，从而可能产生死锁
			err := service.BatchUpdateOrderStatusWithOrder(sharedUpdates, id)
			if err != nil {
				mu.Lock()
				errors = append(errors, fmt.Errorf("Goroutine %d: %v", id, err))
				mu.Unlock()
				t.Logf("Goroutine %d 执行失败: %v", id, err)
			} else {
				t.Logf("Goroutine %d 执行成功", id)
			}
		}(i)
	}

	// 等待所有 goroutine 完成
	done := make(chan bool)
	go func() {
		wg.Wait()
		close(done)
	}()

	// 设置超时，防止死锁导致测试永远挂起
	select {
	case <-done:
		t.Log("所有 goroutine 执行完成")
	case <-time.After(30 * time.Second):
		t.Fatal("测试超时：可能存在死锁！")
	}

	// 检查是否有错误
	if len(errors) > 0 {
		t.Logf("检测到 %d 个错误（可能包含死锁错误）:", len(errors))
		for _, err := range errors {
			t.Logf("  - %v", err)
		}
		// 注意：这里不直接 Fail，因为死锁错误正是我们要测试的场景
	}
}

// TestConcurrentMapSorted 测试方案1（按固定顺序处理）是否能避免死锁
func TestConcurrentMapSorted(t *testing.T) {
	// 连接数据库
	dsn := os.Getenv("GORM_SNIPPET_DSN")
	if dsn == "" {
		t.Fatal("GORM_SNIPPET_DSN 环境变量未设置")
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("连接数据库失败: %v", err)
	}

	// 创建服务实例
	service := NewOrderService(db)

	// 共享的 map - 多个 goroutine 都会遍历这个 map
	// 修复后：即使 map 遍历顺序随机，我们也会先排序再处理
	sharedUpdates := map[int64][]string{
		1001: {"order001", "order002"},
		1002: {"order003", "order004"},
		1003: {"order005"},
		1004: {"order006", "order007"},
		1005: {"order008"},
	}

	// 并发 goroutine 数量
	goroutineCount := 5
	var wg sync.WaitGroup
	var mu sync.Mutex
	errors := make([]error, 0)
	successCount := 0

	// 启动多个 goroutine，使用修复后的方法
	for i := 0; i < goroutineCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// 使用方案1：按固定顺序处理
			// 所有 goroutine 都会按 user_id 升序处理，避免死锁
			err := service.BatchUpdateOrderStatusSorted(sharedUpdates)
			if err != nil {
				mu.Lock()
				errors = append(errors, fmt.Errorf("Goroutine %d: %v", id, err))
				mu.Unlock()
				t.Logf("Goroutine %d 执行失败: %v", id, err)
			} else {
				mu.Lock()
				successCount++
				mu.Unlock()
				t.Logf("Goroutine %d 执行成功", id)
			}
		}(i)
	}

	// 等待所有 goroutine 完成
	done := make(chan bool)
	go func() {
		wg.Wait()
		close(done)
	}()

	// 设置超时
	select {
	case <-done:
		t.Logf("所有 goroutine 执行完成，成功: %d, 失败: %d", successCount, len(errors))
	case <-time.After(30 * time.Second):
		t.Fatal("测试超时：可能存在死锁或其他问题！")
	}

	// 检查是否有错误
	if len(errors) > 0 {
		t.Logf("检测到 %d 个错误:", len(errors))
		for _, err := range errors {
			t.Logf("  - %v", err)
		}
		// 如果有错误，测试失败
		t.Fatalf("测试失败：期望没有错误，但检测到 %d 个错误", len(errors))
	} else {
		t.Log("✅ 所有 goroutine 都成功执行，没有死锁！方案1验证通过。")
	}
}

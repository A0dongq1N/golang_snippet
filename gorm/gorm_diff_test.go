package gormsnippet

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

// FieldDiff 描述单个字段的差异
type FieldDiff struct {
	Field    string
	OldValue any
	NewValue any
}

func (d FieldDiff) String() string {
	return fmt.Sprintf("[%s] %v -> %v", d.Field, d.OldValue, d.NewValue)
}

// DiffStructs 通过反射比较两个相同类型的 struct，返回有差异的字段列表。
// 支持传入需要跳过比较的字段名（如 UpdatedAt 等）。
func DiffStructs(old, new any, skipFields ...string) ([]FieldDiff, error) {
	oldVal := reflect.ValueOf(old)
	newVal := reflect.ValueOf(new)

	if oldVal.Kind() == reflect.Ptr {
		oldVal = oldVal.Elem()
	}
	if newVal.Kind() == reflect.Ptr {
		newVal = newVal.Elem()
	}

	if oldVal.Type() != newVal.Type() {
		return nil, fmt.Errorf("type mismatch: %s vs %s", oldVal.Type(), newVal.Type())
	}
	if oldVal.Kind() != reflect.Struct {
		return nil, fmt.Errorf("expected struct, got %s", oldVal.Kind())
	}

	skipSet := make(map[string]struct{}, len(skipFields))
	for _, f := range skipFields {
		skipSet[f] = struct{}{}
	}

	var diffs []FieldDiff
	t := oldVal.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}
		if _, skip := skipSet[field.Name]; skip {
			continue
		}

		oldField := oldVal.Field(i).Interface()
		newField := newVal.Field(i).Interface()

		if !reflect.DeepEqual(oldField, newField) {
			diffs = append(diffs, FieldDiff{
				Field:    field.Name,
				OldValue: oldField,
				NewValue: newField,
			})
		}
	}
	return diffs, nil
}

// SliceDiffResult 描述两个切片的差异
type SliceDiffResult[T any] struct {
	Added    []T          // new 中有、old 中没有
	Removed  []T          // old 中有、new 中没有
	Modified []ModifiedItem[T]
}

type ModifiedItem[T any] struct {
	Old    T
	New    T
	Diffs  []FieldDiff
}

// DiffSlices 比较两个相同类型的 struct 切片，通过 keyFunc 提取唯一键来匹配记录。
// keyFunc 通常返回主键，如 func(u User) uint { return u.ID }
func DiffSlices[T any, K comparable](oldSlice, newSlice []T, keyFunc func(T) K, skipFields ...string) (*SliceDiffResult[T], error) {
	oldMap := make(map[K]T, len(oldSlice))
	for _, item := range oldSlice {
		oldMap[keyFunc(item)] = item
	}

	newMap := make(map[K]T, len(newSlice))
	for _, item := range newSlice {
		newMap[keyFunc(item)] = item
	}

	result := &SliceDiffResult[T]{}

	for key, oldItem := range oldMap {
		newItem, exists := newMap[key]
		if !exists {
			result.Removed = append(result.Removed, oldItem)
			continue
		}
		diffs, err := DiffStructs(oldItem, newItem, skipFields...)
		if err != nil {
			return nil, fmt.Errorf("diff key=%v failed: %w", key, err)
		}
		if len(diffs) > 0 {
			result.Modified = append(result.Modified, ModifiedItem[T]{
				Old:   oldItem,
				New:   newItem,
				Diffs: diffs,
			})
		}
	}

	for key, newItem := range newMap {
		if _, exists := oldMap[key]; !exists {
			result.Added = append(result.Added, newItem)
		}
	}

	return result, nil
}

// TestDiffGormObjects 演示比较两个 GORM 对象的差异
func TestDiffGormObjects(t *testing.T) {
	now := time.Now()

	oldUser := User{
		ID:        1,
		Name:      "张三",
		Email:     "zhangsan@example.com",
		CreatedAt: now,
	}

	newUser := User{
		ID:        1,
		Name:      "李四",
		Email:     "lisi@example.com",
		CreatedAt: now,
	}

	diffs, err := DiffStructs(oldUser, newUser)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}

	if len(diffs) == 0 {
		t.Log("两个对象完全相同，没有差异")
		return
	}

	t.Logf("共发现 %d 处差异:", len(diffs))
	for _, d := range diffs {
		t.Logf("  %s", d)
	}
}

// TestDiffSlices 演示比较两个 GORM 对象切片的差异
func TestDiffSlices(t *testing.T) {
	now := time.Now()

	oldUsers := []User{
		{ID: 1, Name: "张三", Email: "zhangsan@example.com", CreatedAt: now},
		{ID: 2, Name: "李四", Email: "lisi@example.com", CreatedAt: now},
		{ID: 3, Name: "王五", Email: "wangwu@example.com", CreatedAt: now},
	}

	newUsers := []User{
		{ID: 1, Name: "张三", Email: "zhangsan_new@example.com", CreatedAt: now}, // Email 变了
		{ID: 2, Name: "李四", Email: "lisi@example.com", CreatedAt: now},          // 没变
		// ID=3 被删除了
		{ID: 4, Name: "赵六", Email: "zhaoliu@example.com", CreatedAt: now}, // 新增
	}

	result, err := DiffSlices(oldUsers, newUsers, func(u User) uint { return u.ID })
	if err != nil {
		t.Fatalf("diff slices failed: %v", err)
	}

	t.Logf("新增 %d 条:", len(result.Added))
	for _, item := range result.Added {
		t.Logf("  + ID=%d Name=%s", item.ID, item.Name)
	}

	t.Logf("删除 %d 条:", len(result.Removed))
	for _, item := range result.Removed {
		t.Logf("  - ID=%d Name=%s", item.ID, item.Name)
	}

	t.Logf("修改 %d 条:", len(result.Modified))
	for _, m := range result.Modified {
		t.Logf("  ~ ID=%d", m.Old.ID)
		for _, d := range m.Diffs {
			t.Logf("    %s", d)
		}
	}
}

// TestDiffGormObjects_SkipFields 演示跳过特定字段的比较
func TestDiffGormObjects_SkipFields(t *testing.T) {
	oldUser := User{
		ID:        1,
		Name:      "张三",
		Email:     "zhangsan@example.com",
		CreatedAt: time.Now(),
	}

	newUser := User{
		ID:        1,
		Name:      "李四",
		Email:     "lisi@example.com",
		CreatedAt: time.Now().Add(time.Hour),
	}

	diffs, err := DiffStructs(oldUser, newUser, "CreatedAt")
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}

	t.Logf("跳过 CreatedAt 后，共发现 %d 处差异:", len(diffs))
	for _, d := range diffs {
		t.Logf("  %s", d)
	}
}

// TestDiffGormObjects_Pointer 演示支持指针类型的对象比较
func TestDiffGormObjects_Pointer(t *testing.T) {
	now := time.Now()

	oldUser := &User{ID: 1, Name: "张三", Email: "zhangsan@example.com", CreatedAt: now}
	newUser := &User{ID: 1, Name: "张三", Email: "zhangsan_new@example.com", CreatedAt: now}

	diffs, err := DiffStructs(oldUser, newUser)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}

	t.Logf("共发现 %d 处差异:", len(diffs))
	for _, d := range diffs {
		t.Logf("  %s", d)
	}
}

// TestDiffGormObjects_NoDiff 演示两个完全相同的对象
func TestDiffGormObjects_NoDiff(t *testing.T) {
	now := time.Now()
	user := User{ID: 1, Name: "张三", Email: "zhangsan@example.com", CreatedAt: now}

	diffs, err := DiffStructs(user, user)
	if err != nil {
		t.Fatalf("diff failed: %v", err)
	}

	if len(diffs) != 0 {
		t.Fatalf("expected no diffs, got %d", len(diffs))
	}
	t.Log("两个对象完全相同，验证通过")
}

// ---------------------------------------------------------------------------
// 以下是实际业务场景的用法示例
// ---------------------------------------------------------------------------

// Order 模拟一个有复合业务键的 GORM 模型
type Order struct {
	ID        uint   `gorm:"primarykey"`
	UserID    int64
	OrderID   string
	Status    string
	Amount    float64
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TestExample_DiffStructs_审计日志 模拟业务场景：记录用户修改前后的变更日志
func TestExample_DiffStructs_审计日志(t *testing.T) {
	now := time.Now()

	// 模拟: 修改前从 DB 查出的记录
	before := User{ID: 1, Name: "张三", Email: "zhangsan@old.com", CreatedAt: now}
	// 模拟: 用户提交修改后的记录
	after := User{ID: 1, Name: "张三丰", Email: "zhangsanfeng@new.com", CreatedAt: now}

	diffs, err := DiffStructs(before, after)
	if err != nil {
		t.Fatal(err)
	}

	// 实际业务中可以把 diffs 写入审计日志表
	t.Log("=== 审计日志：用户信息变更 ===")
	t.Logf("记录ID: %d", before.ID)
	for _, d := range diffs {
		t.Logf("  字段[%s]: \"%v\" => \"%v\"", d.Field, d.OldValue, d.NewValue)
	}
	// 输出:
	//   字段[Name]: "张三" => "张三丰"
	//   字段[Email]: "zhangsan@old.com" => "zhangsanfeng@new.com"
}

// TestExample_DiffSlices_数据对账 模拟业务场景：两次查询对账，找出新增/删除/修改的订单
func TestExample_DiffSlices_数据对账(t *testing.T) {
	now := time.Now()

	// 模拟: T1 时刻从 DB 查出的订单快照
	// 实际业务: db.Where("user_id = ?", 1001).Find(&snapshotT1)
	snapshotT1 := []Order{
		{ID: 1, UserID: 1001, OrderID: "ORD-001", Status: "pending", Amount: 100.0, CreatedAt: now, UpdatedAt: now},
		{ID: 2, UserID: 1001, OrderID: "ORD-002", Status: "pending", Amount: 200.0, CreatedAt: now, UpdatedAt: now},
		{ID: 3, UserID: 1001, OrderID: "ORD-003", Status: "paid", Amount: 300.0, CreatedAt: now, UpdatedAt: now},
	}

	// 模拟: T2 时刻从 DB 查出的订单快照
	later := now.Add(time.Hour)
	snapshotT2 := []Order{
		{ID: 1, UserID: 1001, OrderID: "ORD-001", Status: "paid", Amount: 100.0, CreatedAt: now, UpdatedAt: later},     // Status 变了
		{ID: 2, UserID: 1001, OrderID: "ORD-002", Status: "canceled", Amount: 200.0, CreatedAt: now, UpdatedAt: later}, // Status 变了
		// ID=3 被删除了
		{ID: 4, UserID: 1001, OrderID: "ORD-004", Status: "pending", Amount: 450.0, CreatedAt: later, UpdatedAt: later}, // 新增
	}

	// 用主键 ID 匹配，跳过时间字段
	result, err := DiffSlices(snapshotT1, snapshotT2,
		func(o Order) uint { return o.ID },
		"CreatedAt", "UpdatedAt",
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Log("=== 订单数据对账报告 ===")

	t.Logf("[新增] %d 条:", len(result.Added))
	for _, o := range result.Added {
		t.Logf("  + %s (金额=%.2f)", o.OrderID, o.Amount)
	}

	t.Logf("[删除] %d 条:", len(result.Removed))
	for _, o := range result.Removed {
		t.Logf("  - %s (金额=%.2f)", o.OrderID, o.Amount)
	}

	t.Logf("[修改] %d 条:", len(result.Modified))
	for _, m := range result.Modified {
		t.Logf("  ~ %s:", m.Old.OrderID)
		for _, d := range m.Diffs {
			t.Logf("      %s: %v => %v", d.Field, d.OldValue, d.NewValue)
		}
	}
	// 输出:
	//   [新增] 1 条:  + ORD-004 (金额=450.00)
	//   [删除] 1 条:  - ORD-003 (金额=300.00)
	//   [修改] 2 条:
	//     ~ ORD-001:  Status: pending => paid
	//     ~ ORD-002:  Status: pending => canceled
}

// TestExample_DiffSlices_复合主键 演示复合主键场景下的用法
func TestExample_DiffSlices_复合主键(t *testing.T) {
	now := time.Now()

	oldOrders := []Order{
		{ID: 1, UserID: 1001, OrderID: "ORD-001", Status: "pending", Amount: 100, CreatedAt: now},
		{ID: 2, UserID: 1002, OrderID: "ORD-002", Status: "pending", Amount: 200, CreatedAt: now},
	}

	newOrders := []Order{
		{ID: 1, UserID: 1001, OrderID: "ORD-001", Status: "paid", Amount: 100, CreatedAt: now},
		{ID: 2, UserID: 1002, OrderID: "ORD-002", Status: "pending", Amount: 250, CreatedAt: now},
	}

	// 用 UserID+OrderID 组合作为唯一键
	result, err := DiffSlices(oldOrders, newOrders,
		func(o Order) string {
			return fmt.Sprintf("%d_%s", o.UserID, o.OrderID)
		},
		"CreatedAt",
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Log("=== 复合主键场景 ===")
	t.Logf("新增=%d, 删除=%d, 修改=%d", len(result.Added), len(result.Removed), len(result.Modified))
	for _, m := range result.Modified {
		t.Logf("  ~ UserID=%d OrderID=%s:", m.Old.UserID, m.Old.OrderID)
		for _, d := range m.Diffs {
			t.Logf("      %s: %v => %v", d.Field, d.OldValue, d.NewValue)
		}
	}
	// 输出:
	//   ~ UserID=1001 OrderID=ORD-001:  Status: pending => paid
	//   ~ UserID=1002 OrderID=ORD-002:  Amount: 200 => 250
}

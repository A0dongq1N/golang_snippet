package lo

import (
	"testing"

	"github.com/samber/lo"
)

func TestLoMap(t *testing.T) {
	arr := []int{1, 2, 3, 4, 5}
	newArr := lo.Map(arr, func(item int, _ int) int {
		return item * 2
	})
	t.Log(newArr)
}

func TestLoUniq(t *testing.T) {
	arr := []int{1, 2, 3, 3, 4}
	newArr := lo.Uniq(arr)
	t.Log(newArr)
}

// 模拟 GORM 查出的模型（与 gorm 包里的 User 结构类似）
type userRow struct {
	ID   uint
	Name string
}

// TestLoFilterGormLike 演示：GORM 查出 []T 后，用 lo 在内存中过滤
// 实际用法：db.Find(&users) 得到 []User，再用 lo.Filter / lo.Map 等处理
func TestLoFilterGormLike(t *testing.T) {
	// 模拟 GORM 查询结果：db.Find(&users) -> []userRow
	users := []userRow{
		{ID: 1, Name: "张三"},
		{ID: 2, Name: "李四"},
		{ID: 3, Name: "王五"},
		{ID: 4, Name: "张三"},
	}

	// 用 lo.Filter 按条件过滤：只保留 Name == "张三"
	matched := lo.Filter(users, func(item userRow, _ int) bool {
		return item.Name == "张三"
	})
	t.Logf("Filter Name==张三: %+v", matched)

	// 多条件：ID > 2 且 Name 不为空
	filtered := lo.Filter(users, func(item userRow, _ int) bool {
		return item.ID > 2 && item.Name != ""
	})
	t.Logf("Filter ID>2: %+v", filtered)

	// 用 lo.Map 只取 ID 列表（例如拿去再查关联表）
	ids := lo.Map(users, func(item userRow, _ int) uint {
		return item.ID
	})
	t.Logf("Map to IDs: %v", ids)

	// 用 lo.UniqBy 按 Name 去重（保留第一个）
	uniqByName := lo.UniqBy(users, func(item userRow) string {
		return item.Name
	})
	t.Logf("UniqBy Name: %+v", uniqByName)
}

// 更优雅方式一：能用 GORM 在 DB 层过滤就尽量用，不把整表拉进内存再 filter。
// 例如：db.Where("name = ?", "张三").Find(&users) 或 db.Where("id > ?", 2).Find(&users)

// 更优雅方式二：泛型 Filter，谓词只关心元素本身，不传 index，可读性更好
func filterSlice[T any](s []T, keep func(T) bool) []T {
	return lo.Filter(s, func(item T, _ int) bool { return keep(item) })
}

// 更优雅方式三：给切片类型加方法，链式/领域化写法
type userSlice []userRow

func (s userSlice) Filter(keep func(userRow) bool) userSlice {
	return userSlice(lo.Filter(s, func(item userRow, i int) bool { return keep(item) }))
}

func TestLoFilterElegant(t *testing.T) {
	users := []userRow{
		{ID: 1, Name: "张三"},
		{ID: 2, Name: "李四"},
		{ID: 3, Name: "王五"},
	}

	// 泛型 Filter：只传「保留谁」的逻辑
	matched := filterSlice(users, func(u userRow) bool {
		return u.Name == "张三"
	})
	t.Logf("filterSlice: %+v", matched)

	// 类型方法：users.Filter(...)，语义更贴近业务
	var list userSlice = users
	list = list.Filter(func(u userRow) bool { return u.ID >= 2 })
	t.Logf("userSlice.Filter: %+v", list)
}

package yamlsnippet

import (
	"testing"

	yaml "gopkg.in/yaml.v2" // 1. 使用 v2 版本以支持 MapSlice
)

type Config struct {
	Name  string `yaml:"name"`
	Age   int    `yaml:"age"`
	Email string `yaml:"email"`
}

func TestParse(t *testing.T) {
	// 2. 将变量名由 yaml 改为 yamlData，避免与包名冲突
	yamlData := `
name: test
age: 18
email: test@example.com`

	var config Config
	// 3. 使用 yaml.Unmarshal 调用包函数
	err := yaml.Unmarshal([]byte(yamlData), &config)
	if err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	t.Logf("config: %+v", config)
}

func TestMapslice(t *testing.T) {
	// MapSlice 用于保持 YAML 中键值对的顺序
	// 序列化示例
	ms := yaml.MapSlice{
		{Key: "name", Value: "Alice"},
		{Key: "age", Value: 30},
		{Key: "city", Value: "Beijing"},
	}

	// 将 MapSlice 序列化为 YAML
	data, err := yaml.Marshal(&ms)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	t.Logf("Serialized YAML:\n%s", string(data))

	// 反序列化示例
	yamlData := `
name: Bob
age: 25
city: Shanghai
country: China
`
	var result yaml.MapSlice
	err = yaml.Unmarshal([]byte(yamlData), &result)
	if err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	t.Logf("Deserialized MapSlice:")
	for _, item := range result {
		t.Logf("  %v: %v", item.Key, item.Value)
	}

	// 验证顺序被保持
	if len(result) > 0 && result[0].Key != "name" {
		t.Errorf("expected first key to be 'name', got '%v'", result[0].Key)
	}
}

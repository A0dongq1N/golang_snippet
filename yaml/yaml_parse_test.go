package yaml

import (
	"testing"

	"gopkg.in/yaml.v3" // 1. 添加此 import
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

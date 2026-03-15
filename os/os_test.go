package os_snippet

import (
	"os"
	"testing"
)

func TestOSExecutable(t *testing.T) {
	//获取可执行文件的绝对路径
	pathex, err := os.Executable()
	if err != nil {
		t.Error(err)
	}
	t.Log(pathex)

	pathargs := os.Args[0]
	t.Log(pathargs)
}

func TestOSGetwd(t *testing.T) {
	//获取当前工作目录
	path, err := os.Getwd()
	if err != nil {
		t.Error(err)
	}
	t.Log(path)
}

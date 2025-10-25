package os_snippet

import (
	"os"
	"testing"
)

func TestOS(t *testing.T) {
	res, err := os.Executable()
	if err != nil {
		t.Error(err)
	}
	t.Log(res)
}

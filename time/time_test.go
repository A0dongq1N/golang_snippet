package timesnippet

import (
	"testing"
	"time"
)

func TestTime(t *testing.T) {
	// 周期性触发
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	//只触发一次
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()

	for {
		select {
		case <-ticker.C:
			t.Log("定时触发分支")
		case <-timer.C:
			t.Log("定时器触发分支")
		default:
			t.Log("非定时分支")
			time.Sleep(time.Second)
		}

	}
}

func TestUnix(t *testing.T) {
	now := time.Now()
	t.Log(now.Unix())
	t.Log(now.Format("2006-01-02 15:04:05"))
	r := float64(now.Second()) + float64(now.Nanosecond())/1e9
	t.Log(r)
}

func TestParseDuration(t *testing.T) {
	d, err := time.ParseDuration("1.5h")
	if err != nil {
		t.Fatal(err)
	}
	t.Log(d.Minutes())
}

func TestTimeFunc(t *testing.T) {
	time.AfterFunc(1*time.Second, func() {
		t.Log("1秒后执行")
	})
	time.Sleep(2 * time.Second)
}

func TestTimeFormat(t *testing.T) {
	now := time.Now()
	t.Log(now)

}

func TestStringToTime(t *testing.T) {
	timeStr := "1000-01-01 00:00:00"
	// 使用与字符串一致的 layout：年-月-日 时:分:秒
	layout := "2006-01-02 15:04:05"
	parsedTime, err := time.Parse(layout, timeStr)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(parsedTime)
}

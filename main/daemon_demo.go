package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// 检查是否已经是守护进程
	if len(os.Args) > 1 && os.Args[1] == "--daemon" {
		// 已经是守护进程，直接运行主逻辑
		runDaemon()
		return
	}

	// 创建守护进程
	if err := daemon(); err != nil {
		log.Fatal("创建守护进程失败:", err)
	}
}

func daemon() error {
	// 获取当前可执行文件的绝对路径
	executable, err := os.Executable()
	if err != nil {
		return err
	}

	// 使用 os.StartProcess 创建子进程
	args := append([]string{executable}, os.Args[1:]...)
	args = append(args, "--daemon")

	procAttr := &os.ProcAttr{
		Dir:   "/",
		Env:   os.Environ(),
		Files: []*os.File{nil, nil, nil}, // 关闭标准输入输出
	}

	process, err := os.StartProcess(executable, args, procAttr)
	if err != nil {
		return err
	}

	// 父进程退出
	log.Printf("守护进程已启动，PID: %d", process.Pid)
	os.Exit(0)
	return nil
}

func runDaemon() {
	// 创建新的会话
	if _, err := syscall.Setsid(); err != nil {
		log.Fatal("创建会话失败:", err)
	}

	// 改变工作目录到根目录
	if err := os.Chdir("/"); err != nil {
		log.Fatal("改变工作目录失败:", err)
	}

	// 设置文件权限掩码
	syscall.Umask(0)

	// 重定向标准输入输出到 /dev/null
	devNull, err := os.OpenFile("/dev/null", os.O_RDWR, 0)
	if err != nil {
		log.Fatal("无法打开 /dev/null:", err)
	}
	defer devNull.Close()

	// 重定向标准输入输出
	syscall.Dup2(int(devNull.Fd()), int(os.Stdin.Fd()))
	syscall.Dup2(int(devNull.Fd()), int(os.Stdout.Fd()))
	syscall.Dup2(int(devNull.Fd()), int(os.Stderr.Fd()))

	// 设置信号处理
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)

	// 创建日志文件
	logFile, err := os.OpenFile("/var/log/mydaemon.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		// 如果无法创建 /var/log 下的文件，尝试在 /tmp 下创建
		logFile, err = os.OpenFile("/tmp/mydaemon.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return // 静默退出，因为标准输出已经重定向
		}
	}
	defer logFile.Close()

	log.SetOutput(logFile)
	log.Println("守护进程启动")

	// 主循环
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			log.Println("守护进程正在运行...")
		case sig := <-sigChan:
			log.Printf("收到信号 %v，准备退出", sig)
			return
		}
	}
}

package main

import (
	"fmt"
	"log"
	"path/filepath"
	"os"
	"os/exec"
	
	"github.com/kardianos/service"
)

var (
    phpCmd      *exec.Cmd
    caddyCmd    *exec.Cmd
    wsserverCmd *exec.Cmd
)

type program struct{}

func (p *program) Start(s service.Service) error {
    go start();
    return nil
}

func (p *program) Stop(s service.Service) error {
    stop()
    return nil
}

func start() {
	
	phpCmd      = exec.Command("PHP\\php-cgi.exe", "-b", "127.0.0.1:9000")
	wsserverCmd = exec.Command("PHP\\php.exe", "weiw-server\\websocketserver\\index.php")
	caddyCmd    = exec.Command("caddy\\caddy_windows_amd64.exe", "run", "--config", "caddy\\caddyfile")
	
	if service.Interactive() {
		wsserverCmd.Stdout = os.Stdout
		wsserverCmd.Stderr = os.Stdout
		phpCmd.Stdout = os.Stdout
		phpCmd.Stderr = os.Stdout
		caddyCmd.Stdout = os.Stdout
		caddyCmd.Stderr = os.Stdout
	} else {
		file, err := os.OpenFile(
			"webservermanage.log",
			os.O_CREATE|os.O_WRONLY|os.O_APPEND,
			0644,
		)
		if err != nil {
			log.Fatal(err)
		}
		defer file.Close()
		
		
		os.Stdout = file
		os.Stderr = file
		
		wsserverCmd.Stdout = file
		wsserverCmd.Stderr = file
		
		phpCmd.Stdout = file
		phpCmd.Stderr = file
		
		caddyCmd.Stdout = file
		caddyCmd.Stderr = file
	}
	
	
	if err := wsserverCmd.Start(); err != nil {
		fmt.Println("Failed to start WebSocketServer: ", err)
		return
	}
	
	if err := phpCmd.Start(); err != nil {
		fmt.Println("Failed to start PHP CGI: ", err)
		return
	}
	
	if err := caddyCmd.Start(); err != nil {
		fmt.Println("Failed to start Caddy: ", err)
		return
	}
	
	go func(){
		err := wsserverCmd.Wait()
	    if err != nil {
			fmt.Printf("WebSocketServer: %v\n", err)
		}
		
		stop()
		if !service.Interactive() {
			os.Exit(1)
		}
	}()
	
	go func(){
		err := phpCmd.Wait()
	    if err != nil {
			fmt.Printf("PHP CGI: %v\n", err)
		}
		
		stop()
		if !service.Interactive() {
			os.Exit(1)
		}
	}()
	
	go func(){
		err := caddyCmd.Wait()
	    if err != nil {
			fmt.Printf("Caddy: %v\n", err)
		}
		
		stop()
		if !service.Interactive() {
			os.Exit(1)
		}
	}()
}

func stop() {
	if wsserverCmd != nil && wsserverCmd.Process != nil {
		wsserverCmd.Process.Kill()
		wsserverCmd = nil
	}
	
	if phpCmd != nil && phpCmd.Process != nil {
		phpCmd.Process.Kill()
		phpCmd = nil
	}
	
	if caddyCmd != nil && caddyCmd.Process != nil {
		caddyCmd.Process.Kill()
		caddyCmd = nil
	}
}

func main() {
	// 设置 PHP 环境变量
	if(os.Getenv("PHP_FCGI_CHILDREN") == "") {
		os.Setenv("PHP_FCGI_CHILDREN", "8")
	}
	
	if(os.Getenv("PHP_FCGI_MAX_REQUESTS") == "") {
		os.Setenv("PHP_FCGI_MAX_REQUESTS", "0")
	}
	
	// 获取 exe 所在目录并切换工作目录
	exePath, err := os.Executable()
	if err != nil {
		log.Fatal("无法获取可执行文件路径:", err)
	}
	exeDir := filepath.Dir(exePath)
	
	if err := os.Chdir(exeDir); err != nil {
		log.Fatal("无法切换工作目录到 exe 目录:", err)
	}
	
	svcConfig := &service.Config{
		Name:        "webservermanage", // 服务名称（必须唯一）
		DisplayName: "webservermanage", // 显示名称
		Description: "",
	}
	
	s, err := service.New(&program{}, svcConfig)
	if err != nil {
		log.Fatal(err)
	}
	
	if service.Interactive() {
		fmt.Printf("PHP_FCGI_CHILDREN=%v\n", os.Getenv("PHP_FCGI_CHILDREN"))
		fmt.Printf("PHP_FCGI_MAX_REQUESTS=%v\n", os.Getenv("PHP_FCGI_MAX_REQUESTS"))
		
		fmt.Println("")
		fmt.Println("")
		fmt.Println("------------------")
		fmt.Println("0. 退出程序")
		fmt.Println("1. 运行WEB服务端")
		fmt.Println("------------------")
		fmt.Println("2. 启动服务")
		fmt.Println("3. 停止服务")
		fmt.Println("4. 重启服务")
		fmt.Println("5. 安装服务")
		fmt.Println("6. 卸载服务")
		fmt.Println("------------------")
		
		fmt.Println("")
		fmt.Println("")
		fmt.Print("请输入对应的数字：")
		
		for {
			var input string
			
			fmt.Scanln(&input)
			
			switch input {
			case "0":
				stop()
				return
			case "1":
				start()
			case "2":
				s.Start()
			case "3":
				s.Stop()
			case "4":
				s.Restart()
			case "5":
				if err := s.Install(); err != nil {
					fmt.Println("安装失败:", err)
				} else {
					fmt.Println("服务安装成功")
				}
			case "6":
				if err := s.Uninstall(); err != nil {
					fmt.Println("卸载失败:", err)
				} else {
					fmt.Println("服务卸载成功")
				}
			default:
				fmt.Println("无效选项")
			}
		}
	} else {
		err = s.Run()
		if err != nil {
			log.Println("服务运行错误:", err)
		}
	}
}

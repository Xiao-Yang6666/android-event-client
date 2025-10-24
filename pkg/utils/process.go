package utils

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

// CheckAndKillExistingProcess 检查是否已有相同程序在运行，如果有则关闭它
func CheckAndKillExistingProcess() error {
	// 获取当前进程ID
	currentPID := os.Getpid()
	
	// 获取当前可执行文件名
	execPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("无法获取可执行文件路径: %v", err)
	}
	execName := filepath.Base(execPath)
	
	// 在Windows上使用tasklist命令查找进程
	if runtime.GOOS == "windows" {
		cmd := exec.Command("tasklist", "/FO", "CSV", "/NH")
		output, err := cmd.Output()
		if err != nil {
			return fmt.Errorf("无法执行tasklist命令: %v", err)
		}
		
		// 解析输出，查找相同名称的进程
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.TrimSpace(line) == "" {
				continue
			}
			
			// 解析CSV格式
			fields := strings.Split(line, ",")
			if len(fields) < 2 {
				continue
			}
			
			// 去除引号
			procName := strings.Trim(fields[0], "\"")
			pidStr := strings.Trim(fields[1], "\"")
			
			// 检查是否是相同的程序
			if strings.EqualFold(procName, execName) {
				pid, err := strconv.Atoi(pidStr)
				if err != nil {
					continue
				}
				
				// 跳过当前进程
				if pid == currentPID {
					continue
				}
				
				// 终止找到的进程
				proc, err := os.FindProcess(pid)
				if err != nil {
					continue
				}
				
				fmt.Printf("发现已运行的实例 (PID: %d)，正在终止...\n", pid)
				err = proc.Kill()
				if err != nil {
					// 尝试使用taskkill命令强制终止
					killCmd := exec.Command("taskkill", "/F", "/PID", strconv.Itoa(pid))
					killCmd.Run()
				}
			}
		}
	} else {
		// 在类Unix系统上使用ps命令
		cmd := exec.Command("ps", "-e", "-o", "pid,comm")
		output, err := cmd.Output()
		if err != nil {
			return fmt.Errorf("无法执行ps命令: %v", err)
		}
		
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			
			pidStr := fields[0]
			procName := filepath.Base(fields[1])
			
			if strings.EqualFold(procName, execName) {
				pid, err := strconv.Atoi(pidStr)
				if err != nil {
					continue
				}
				
				// 跳过当前进程
				if pid == currentPID {
					continue
				}
				
				// 终止找到的进程
				proc, err := os.FindProcess(pid)
				if err != nil {
					continue
				}
				
				fmt.Printf("发现已运行的实例 (PID: %d)，正在终止...\n", pid)
				err = proc.Signal(syscall.SIGTERM)
				if err != nil {
					proc.Kill()
				}
			}
		}
	}
	
	return nil
}

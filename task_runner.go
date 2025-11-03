package main

import (
	"bufio"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// TaskInfo 任务信息
type TaskInfo struct {
	Tenant      string
	VersionCode int
	Version     string // 1.0.{versionCode}
	Index       int    // 任务索引（从1开始）
	Total       int    // 总任务数
}

// RunTask 执行单个打包任务
// 返回：下载的文件路径和错误信息
func RunTask(task TaskInfo, workDir string, projectRoot string) (string, error) {
	// 显示任务开始信息
	fmt.Printf("\n")
	fmt.Printf("═══════════════════════════════════════════════════════════════\n")
	fmt.Printf("📦 任务 [%d/%d] 开始执行\n", task.Index, task.Total)
	fmt.Printf("   租户: %s\n", task.Tenant)
	fmt.Printf("   版本: %s (code: %d)\n", task.Version, task.VersionCode)
	fmt.Printf("═══════════════════════════════════════════════════════════════\n")

	// 构建npm命令
	command := "npm"
	args := []string{"run", fmt.Sprintf("b:%s", task.Tenant), "--", 
		fmt.Sprintf("--version=%s", task.Version), 
		fmt.Sprintf("--code=%d", task.VersionCode)}

	fmt.Printf("执行命令: %s %s\n", command, strings.Join(args, " "))
	cmd := exec.Command(command, args...)
	cmd.Dir = workDir // 设置命令的工作目录

	// 设置命令输出
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("创建标准输出管道失败: %v", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", fmt.Errorf("创建标准错误管道失败: %v", err)
	}

	// 启动命令
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("启动命令失败: %v", err)
	}

	// 实时读取并打印输出
	var allOutput strings.Builder
	var outputMutex sync.Mutex
	urlRegex := regexp.MustCompile(`下载地址:\s*(https://[^\s]+)`)

	var wg sync.WaitGroup

	// 读取标准输出
	wg.Add(1)
	go func() {
		defer wg.Done()
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			fmt.Println(line)
			outputMutex.Lock()
			allOutput.WriteString(line + "\n")
			outputMutex.Unlock()
		}
	}()

	// 读取标准错误
	wg.Add(1)
	go func() {
		defer wg.Done()
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			line := scanner.Text()
			fmt.Println(line)
			outputMutex.Lock()
			allOutput.WriteString(line + "\n")
			outputMutex.Unlock()
		}
	}()

	// 等待命令执行完成
	cmdErr := cmd.Wait()

	// 等待所有输出读取完成
	wg.Wait()

	if cmdErr != nil {
		fmt.Printf("⚠️  命令执行出错: %v\n", cmdErr)
		// 继续尝试提取URL，即使命令有错误
	}

	// 从输出中提取下载地址
	output := allOutput.String()
	matches := urlRegex.FindStringSubmatch(output)

	var downloadURL string
	if len(matches) > 1 {
		downloadURL = matches[1]
		fmt.Printf("\n✅ 提取到下载地址: %s\n", downloadURL)
	} else {
		// 尝试其他可能的格式
		altRegex := regexp.MustCompile(`(https://app\.liuyingyong\.cn/build/download/[^\s\)]+)`)
		altMatches := altRegex.FindStringSubmatch(output)
		if len(altMatches) > 1 {
			downloadURL = altMatches[1]
			fmt.Printf("\n✅ 提取到下载地址: %s\n", downloadURL)
		}
	}

	// 如果没有找到下载地址，返回错误
	if downloadURL == "" {
		return "", fmt.Errorf("未能从输出中提取到下载地址")
	}

	// 构建下载目录和文件名
	downloadDir := filepath.Join(projectRoot, "download", task.Version)
	filename := fmt.Sprintf("%s.%s.apk", task.Tenant, task.Version)

	// 下载文件
	fmt.Printf("\n📥 开始下载文件...\n")
	filePath, err := DownloadFileWithName(downloadURL, downloadDir, filename)
	if err != nil {
		return "", fmt.Errorf("下载失败: %v", err)
	}

	fmt.Printf("\n✅ 任务 [%d/%d] 完成！\n", task.Index, task.Total)
	fmt.Printf("   文件已保存: %s\n", filePath)
	fmt.Printf("═══════════════════════════════════════════════════════════════\n")

	return filePath, nil
}


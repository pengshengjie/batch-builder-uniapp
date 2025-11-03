package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// getExecutableDir 获取可执行文件所在目录（打包后也能正确获取）
func getExecutableDir() (string, error) {
	execPath, err := os.Executable()
	if err != nil {
		// 如果无法获取可执行文件路径，使用当前工作目录
		return os.Getwd()
	}

	// 处理符号链接
	if runtime.GOOS == "windows" {
		// Windows下直接使用
		return filepath.Dir(execPath), nil
	}

	// Unix系统下解析符号链接
	realPath, err := filepath.EvalSymlinks(execPath)
	if err != nil {
		return filepath.Dir(execPath), nil
	}

	return filepath.Dir(realPath), nil
}

// getConfigDir 获取配置文件所在目录
// 优先使用可执行文件目录，如果是临时目录（go run）则使用当前工作目录
func getConfigDir() (string, error) {
	execDir, err := getExecutableDir()
	if err != nil {
		// 如果获取失败，使用当前工作目录
		return os.Getwd()
	}

	// 检测是否是临时目录（go run 会在临时目录执行）
	// Windows: 通常包含 AppData\Local\Temp\go-build
	// 如果是临时目录，使用当前工作目录
	execDirLower := strings.ToLower(execDir)
	if strings.Contains(execDirLower, "temp") ||
		strings.Contains(execDirLower, "go-build") ||
		strings.Contains(execDirLower, "tmp") {
		// 使用当前工作目录（源代码目录）
		return os.Getwd()
	}

	// 检查配置文件是否存在
	configPath := filepath.Join(execDir, "config.toml")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		// 配置文件不存在，尝试使用当前工作目录
		return os.Getwd()
	}

	// 配置文件存在，使用可执行文件目录
	return execDir, nil
}

func main() {
	// 获取配置文件所在目录（优先使用可执行文件目录，打包后也能正确获取）
	configDir, err := getConfigDir()
	if err != nil {
		fmt.Printf("❌ 获取配置目录失败: %v\n", err)
		return
	}

	// 配置文件路径
	configPath := filepath.Join(configDir, "config.toml")

	// 加载配置
	fmt.Printf("📄 加载配置文件: %s\n", configPath)
	config, err := LoadTOMLConfig(configPath)
	if err != nil {
		fmt.Printf("❌ 加载配置失败: %v\n", err)
		return
	}

	fmt.Printf("✅ 配置加载成功\n")
	fmt.Printf("   版本号: %d\n", config.VersionCode)
	fmt.Printf("   版本: 1.0.%d\n", config.VersionCode)

	// 验证必需配置项
	if config.WorkDir == "" {
		fmt.Printf("❌ 配置错误: workDir 必须配置\n")
		fmt.Printf("   请在 config.toml 中添加 workDir = \"你的工作目录路径\"\n")
		return
	}

	fmt.Printf("   工作目录: %s\n", config.WorkDir)

	// 收集所有租户到单个列表
	var allTenants []string
	for _, tenantGroup := range config.Tenants {
		allTenants = append(allTenants, tenantGroup...)
	}

	if len(allTenants) == 0 {
		fmt.Printf("❌ 配置中没有找到租户列表\n")
		return
	}

	// 显示任务列表
	fmt.Printf("\n📋 任务列表（共 %d 个）:\n", len(allTenants))
	for i, tenant := range allTenants {
		fmt.Printf("   %d. %s\n", i+1, tenant)
	}

	// 配置参数
	workDir := config.WorkDir
	versionCode := config.VersionCode
	version := fmt.Sprintf("1.0.%d", versionCode)

	fmt.Printf("\n🚀 开始执行打包任务...\n")
	fmt.Printf("   工作目录: %s\n", workDir)
	fmt.Printf("   版本: %s (code: %d)\n", version, versionCode)
	fmt.Printf("   总任务数: %d\n", len(allTenants))

	// 串行执行所有任务
	successCount := 0
	failCount := 0
	var failedTasks []string

	for i, tenant := range allTenants {
		task := TaskInfo{
			Tenant:      tenant,
			VersionCode: versionCode,
			Version:     version,
			Index:       i + 1,
			Total:       len(allTenants),
		}

		filePath, err := RunTask(task, workDir, configDir)
		if err != nil {
			failCount++
			failedTasks = append(failedTasks, tenant)
			fmt.Printf("\n❌ 任务 [%d/%d] 失败: %s - %v\n",
				task.Index, task.Total, tenant, err)
		} else {
			successCount++
			fmt.Printf("\n✅ 任务 [%d/%d] 成功: %s -> %s\n",
				task.Index, task.Total, tenant, filePath)
		}
	}

	// 显示最终统计
	fmt.Printf("\n")
	fmt.Printf("═══════════════════════════════════════════════════════════════\n")
	fmt.Printf("📊 任务执行完成统计\n")
	fmt.Printf("═══════════════════════════════════════════════════════════════\n")
	fmt.Printf("   总任务数: %d\n", len(allTenants))
	fmt.Printf("   ✅ 成功: %d\n", successCount)
	fmt.Printf("   ❌ 失败: %d\n", failCount)

	if len(failedTasks) > 0 {
		fmt.Printf("\n   失败的任务:\n")
		for _, tenant := range failedTasks {
			fmt.Printf("      - %s\n", tenant)
		}
	}

	fmt.Printf("═══════════════════════════════════════════════════════════════\n")

	if failCount > 0 {
		os.Exit(1)
	}
}

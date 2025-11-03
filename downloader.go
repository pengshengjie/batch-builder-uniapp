package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// DownloadFile 下载文件到指定目录
// url: 要下载的文件URL
// downloadDir: 保存文件的目录路径
// 返回: 下载的文件路径和错误信息
func DownloadFile(url, downloadDir string) (string, error) {
	// 创建download目录（如果不存在）
	if err := os.MkdirAll(downloadDir, 0755); err != nil {
		return "", fmt.Errorf("创建目录失败: %v", err)
	}

	// 从URL中提取文件名，如果没有则使用默认名称
	filename := getFilenameFromURL(url)
	if filename == "" {
		filename = "downloaded_file"
	}

	filePath := filepath.Join(downloadDir, filename)

	fmt.Printf("开始下载: %s\n", url)
	fmt.Printf("保存到: %s\n", filePath)

	// 发送HTTP GET请求
	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("下载失败: %v", err)
	}
	defer resp.Body.Close()

	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载失败，HTTP状态码: %d", resp.StatusCode)
	}

	// 从Content-Disposition头中获取文件名（如果存在）
	if contentDisposition := resp.Header.Get("Content-Disposition"); contentDisposition != "" {
		if extractedFilename := extractFilenameFromHeader(contentDisposition); extractedFilename != "" {
			filename = extractedFilename
			filePath = filepath.Join(downloadDir, filename)
		}
	}

	// 创建文件
	out, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("创建文件失败: %v", err)
	}
	defer out.Close()

	// 复制响应体到文件
	written, err := io.Copy(out, resp.Body)
	if err != nil {
		return "", fmt.Errorf("写入文件失败: %v", err)
	}

	fmt.Printf("下载完成！文件大小: %d 字节\n", written)
	fmt.Printf("文件已保存到: %s\n", filePath)

	return filePath, nil
}

// DownloadFileWithName 下载文件到指定目录并指定文件名
// url: 要下载的文件URL
// downloadDir: 保存文件的目录路径
// filename: 指定的文件名
// 返回: 下载的文件路径和错误信息
func DownloadFileWithName(url, downloadDir, filename string) (string, error) {
	// 创建download目录（如果不存在）
	if err := os.MkdirAll(downloadDir, 0755); err != nil {
		return "", fmt.Errorf("创建目录失败: %v", err)
	}

	filePath := filepath.Join(downloadDir, filename)

	fmt.Printf("开始下载: %s\n", url)
	fmt.Printf("保存到: %s\n", filePath)

	// 发送HTTP GET请求
	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("下载失败: %v", err)
	}
	defer resp.Body.Close()

	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载失败，HTTP状态码: %d", resp.StatusCode)
	}

	// 创建文件
	out, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("创建文件失败: %v", err)
	}
	defer out.Close()

	// 复制响应体到文件
	written, err := io.Copy(out, resp.Body)
	if err != nil {
		return "", fmt.Errorf("写入文件失败: %v", err)
	}

	fmt.Printf("下载完成！文件大小: %d 字节\n", written)
	fmt.Printf("文件已保存到: %s\n", filePath)

	return filePath, nil
}

// 从URL中提取文件名
func getFilenameFromURL(url string) string {
	parts := strings.Split(url, "/")
	if len(parts) > 0 {
		lastPart := parts[len(parts)-1]
		// 移除查询参数
		if idx := strings.Index(lastPart, "?"); idx != -1 {
			lastPart = lastPart[:idx]
		}
		if lastPart != "" {
			return lastPart
		}
	}
	return ""
}

// 从Content-Disposition头中提取文件名
func extractFilenameFromHeader(header string) string {
	// 查找 filename= 或 filename*=
	lowerHeader := strings.ToLower(header)

	// 先尝试 filename*=UTF-8''
	if idx := strings.Index(lowerHeader, "filename*=utf-8''"); idx != -1 {
		start := idx + len("filename*=utf-8''")
		end := strings.Index(header[start:], ";")
		if end == -1 {
			end = len(header) - start
		}
		return header[start : start+end]
	}

	// 再尝试 filename=
	if idx := strings.Index(lowerHeader, "filename="); idx != -1 {
		start := idx + len("filename=")
		// 跳过可能的引号
		if header[start] == '"' {
			start++
			end := strings.Index(header[start:], "\"")
			if end != -1 {
				return header[start : start+end]
			}
		} else {
			end := strings.Index(header[start:], ";")
			if end == -1 {
				end = len(header) - start
			}
			return strings.TrimSpace(header[start : start+end])
		}
	}

	return ""
}

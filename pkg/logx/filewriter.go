package logx

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// FileWriter 文件日志写入器，支持按日期自动归档压缩
type FileWriter struct {
	mu       sync.Mutex
	path     string   // 当前日志文件路径，如 /path/to/latest.json
	file     *os.File // 当前打开的文件句柄
	fileDate string   // 当前文件对应的日期（YYYY-MM-DD），用于触发轮转
}

// NewFileWriter 创建文件写入器。
// path 为日志文件完整路径，父目录不存在时自动创建。
// 如果当前 latest 文件的修改日期早于今天，会先归档压缩再创建新文件。
func NewFileWriter(path string) (*FileWriter, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return nil, fmt.Errorf("logx: create log dir %s: %w", dir, err)
	}

	fw := &FileWriter{
		path: path,
	}

	if err := fw.rotate(time.Now()); err != nil {
		return nil, err
	}

	return fw, nil
}

// Write 实现 io.Writer，线程安全。若跨越零点则自动归档并重建文件。
func (fw *FileWriter) Write(p []byte) (n int, err error) {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	now := time.Now()
	today := now.Format("2006-01-02")
	if fw.fileDate != "" && fw.fileDate != today {
		// 跨天，归档旧文件并打开新文件
		if err = fw.archiveLocked(fw.fileDate); err != nil {
			return 0, err
		}
		fw.fileDate = today
	}

	return fw.file.Write(p)
}

// Close 关闭底层文件句柄
func (fw *FileWriter) Close() error {
	fw.mu.Lock()
	defer fw.mu.Unlock()
	if fw.file != nil {
		err := fw.file.Close()
		fw.file = nil
		return err
	}
	return nil
}

// rotate 在启动时检测是否需要归档历史日志，然后打开/创建 latest 文件。
func (fw *FileWriter) rotate(now time.Time) error {
	today := now.Format("2006-01-02")

	info, err := os.Stat(fw.path)
	if err == nil {
		// 文件存在，检查最后修改日期
		fileDate := info.ModTime().Format("2006-01-02")
		if fileDate != today {
			// 历史文件，先归档
			if err = fw.archiveLocked(fileDate); err != nil {
				return err
			}
		} else {
			fw.fileDate = today
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("logx: stat log file %s: %w", fw.path, err)
	}

	f, err := os.OpenFile(fw.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("logx: open log file %s: %w", fw.path, err)
	}

	fw.file = f
	fw.fileDate = today
	return nil
}

// archiveLocked 将当前 latest 文件压缩为 <date>.zip 后删除原文件，再重置 fw.file。
// 调用前必须已持有 fw.mu 或处于初始化阶段（尚无并发）。
func (fw *FileWriter) archiveLocked(date string) error {
	// 关闭旧句柄（初始化阶段 fw.file 为 nil）
	if fw.file != nil {
		_ = fw.file.Close()
		fw.file = nil
	}

	src := fw.path
	if _, err := os.Stat(src); os.IsNotExist(err) {
		return nil
	}

	dir := filepath.Dir(src)
	base := filepath.Base(src)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)

	zipPath := filepath.Join(dir, fmt.Sprintf("%s-%s%s.zip", stem, date, ext))

	if err := compressToZip(src, zipPath, fmt.Sprintf("%s-%s%s", stem, date, ext)); err != nil {
		return fmt.Errorf("logx: archive log %s -> %s: %w", src, zipPath, err)
	}

	return os.Remove(src)
}

// compressToZip 将 src 文件写入 zipPath 压缩包，压缩包内文件名为 entryName。
func compressToZip(src, zipPath, entryName string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	zf, err := os.Create(zipPath)
	if err != nil {
		return err
	}
	defer zf.Close()

	zw := zip.NewWriter(zf)
	defer zw.Close()

	w, err := zw.Create(entryName)
	if err != nil {
		return err
	}

	_, err = io.Copy(w, srcFile)
	return err
}

package runpy

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

var (
	scriptMgr *ScriptManager
	mgrOnce   sync.Once
)

type ScriptManager struct {
	cacheDir string
	mu       sync.RWMutex
}

func GetScriptManager() *ScriptManager {
	mgrOnce.Do(func() {
		dir := filepath.Join(os.TempDir(), "mockserver_scripts")
		os.MkdirAll(dir, 0755)
		scriptMgr = &ScriptManager{
			cacheDir: dir,
		}
	})
	return scriptMgr
}

// PrepareScript 计算脚本 MD5 并确保文件存在于缓存目录
func (m *ScriptManager) PrepareScript(script string) (string, string, error) {
	h := md5.Sum([]byte(script))
	md5Str := hex.EncodeToString(h[:])
	path := filepath.Join(m.cacheDir, md5Str+".py")

	// 检查文件是否存在
	m.mu.RLock()
	_, err := os.Stat(path)
	m.mu.RUnlock()

	if err == nil {
		return md5Str, path, nil
	}

	// 写入文件
	m.mu.Lock()
	defer m.mu.Unlock()

	// 双检锁
	if _, err := os.Stat(path); err == nil {
		return md5Str, path, nil
	}

	if err := os.WriteFile(path, []byte(script), 0644); err != nil {
		return "", "", fmt.Errorf("write script cache failed: %w", err)
	}

	return md5Str, path, nil
}

func (m *ScriptManager) GetCacheDir() string {
	return m.cacheDir
}

// GetScriptByMD5 根据 MD5 获取脚本内容
func (m *ScriptManager) GetScriptByMD5(md5Str string) (string, error) {
	path := filepath.Join(m.cacheDir, md5Str+".py")
	m.mu.RLock()
	defer m.mu.RUnlock()

	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read script cache failed: %w", err)
	}
	return string(content), nil
}

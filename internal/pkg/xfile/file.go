package xfile

import (
	"os"
	"path/filepath"
)

// GetFilenameWithoutExt 는 주어진 파일명에서 확장자를 제거합니다.
func GetFilenameWithoutExt(filename string) string {
	ext := filepath.Ext(filename)
	return filename[:len(filename)-len(ext)]
}

// ReplaceExt 는 주어진 파일명의 확장자를 교체합니다.
// 확장자가 없는 경우, 확장자를 추가합니다.
func ReplaceExt(filename string, ext string) string {
	basename := GetFilenameWithoutExt(filename)
	return basename + ext
}

// Exists 는 주어진 파일이 존재하는지 확인합니다.
func Exists(filepath string) bool {
	if _, err := os.Stat(filepath); err == nil {
		return true
	}
	return false
}

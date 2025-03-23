package filepathx

import "os"

// Exists 는 주어진 파일이 존재하는지 확인합니다.
func Exists(filepath string) bool {
	if _, err := os.Stat(filepath); err == nil {
		return true
	}
	return false
}

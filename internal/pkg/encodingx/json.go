package encodingx

import (
	"bytes"
	"encoding/json"
)

// MarshalJSON 함수는 주어진 객체를 JSON 형식으로 직렬화합니다.
// escapeHTML이 true로 설정된 경우, 특수 HTML 문자를 이스케이프 처리합니다.
func MarshalJSON(v interface{}, escapeHTML bool) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(escapeHTML)
	if err := encoder.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

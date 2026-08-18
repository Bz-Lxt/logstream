package export

import (
	"bytes"
	"encoding/json"
)

func JSONL(rows []any) ([]byte, error) {
	var buf bytes.Buffer
	for _, row := range rows {
		b, err := json.Marshal(row)
		if err != nil {
			return nil, err
		}
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return buf.Bytes(), nil
}

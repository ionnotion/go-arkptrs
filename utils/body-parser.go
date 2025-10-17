package utils

import (
	"encoding/json"
	"io"
)

func ParseBody(r *io.ReadCloser) (map[string]interface{}, error) {
	b := map[string]interface{}{}

	if err := json.NewDecoder(*r).Decode(&b); err != nil {
		return b, err
	}

	return b, nil
}

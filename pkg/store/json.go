package store

import "encoding/json"

func jsonMarshal(v any) ([]byte, error) { return json.Marshal(v) }

func jsonUnmarshal(s string, v any) error { return json.Unmarshal([]byte(s), v) }

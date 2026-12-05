package loop

import (
	"encoding/json"
	"os"
)

func jsonMarshalIndent(v any) []byte {
	data, _ := json.MarshalIndent(v, "", "  ")
	return data
}

func writeFile(path string, data []byte) {
	tmp := path + ".tmp"
	os.WriteFile(tmp, data, 0644)
	os.Rename(tmp, path)
}

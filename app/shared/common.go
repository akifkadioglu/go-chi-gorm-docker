package shared

import (
	"encoding/json"
	"log"
)

func StructToMap(object any) (map[string]any, error) {
	var newMap map[string]any
	data, err := json.Marshal(object)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(data, &newMap)
	if err != nil {
		return nil, err
	}
	return newMap, err
}

func MapToStruct(mapData map[string]any, structData any) {
	jsonStr, err := json.Marshal(mapData)
	if err != nil {
		log.Println(err)
	}
	if err := json.Unmarshal(jsonStr, structData); err != nil {
		log.Println(err)
	}
}

func JSONB(content any) []byte {
	if content == nil {
		return nil
	}
	data, err := json.Marshal(content)
	if err != nil {
		log.Println("JSONB marshal error:", err)
		return nil
	}
	return data
}

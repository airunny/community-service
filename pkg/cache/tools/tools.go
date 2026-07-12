package tools

import (
	"encoding/json"
	"fmt"
	"strconv"

	"git.kuainiujinke.com/ma/channel-service/pkg/cache/errors"
)

func CanConvertToNumber(in interface{}) bool {
	switch value := in.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return true
	case string:
		_, err := strconv.ParseFloat(value, 64)
		return err == nil
	case []byte:
		_, err := strconv.ParseFloat(string(value), 64)
		return err == nil
	}
	return false
}

func ToFloat(input interface{}) (float64, error) {
	switch value := input.(type) {
	case int:
		return float64(value), nil
	case uint:
		return float64(value), nil
	case int8:
		return float64(value), nil
	case uint8:
		return float64(value), nil
	case int16:
		return float64(value), nil
	case uint16:
		return float64(value), nil
	case int32:
		return float64(value), nil
	case uint32:
		return float64(value), nil
	case int64:
		return float64(value), nil
	case uint64:
		return float64(value), nil
	case float32:
		return float64(value), nil
	case float64:
		return value, nil
	case string:
		return strconv.ParseFloat(value, 64)
	case []byte:
		return strconv.ParseFloat(string(value), 64)
	}
	return 0, errors.ErrInvalidValue
}

func ToString(input interface{}) (string, error) {
	switch value := input.(type) {
	case string:
		return value, nil
	case []byte:
		return string(value), nil
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return fmt.Sprintf("%v", value), nil
	case bool:
		if value {
			return "1", nil
		}
		return "0", nil
	default:
		str, err := json.Marshal(input)
		if err != nil {
			return "", err
		}
		return string(str), nil
	}
}

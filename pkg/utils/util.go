package utils

import (
	"reflect"
	"strconv"
	"strings"
)

func GetObjectValueByKey(data interface{}, key string) (interface{}, bool) {
	key = strings.TrimSpace(key)
	if key == "." || key == "" {
		return data, true
	}

	segments := strings.Split(key, ".")
	if len(segments) <= 0 {
		return data, true
	}

	for index := 0; index < len(segments); {
		seg := segments[index]
		if data == nil {
			return nil, false
		}

		seg = strings.TrimSpace(seg)
		switch reflect.TypeOf(data).Kind() {
		case reflect.Map:
			if v, ok := data.(map[string]interface{}); ok {
				if data, ok = v[seg]; !ok {
					return nil, false
				}
			} else {
				return nil, false
			}
		case reflect.Array, reflect.Slice:
			value := reflect.ValueOf(data)
			if i, err := strconv.Atoi(seg); err != nil {
				return nil, false
			} else if i < 0 || i >= value.Len() {
				return nil, false
			} else {
				data = value.Index(i).Interface()
			}
		case reflect.Struct:
			var (
				value     = reflect.ValueOf(data)
				valueType = reflect.TypeOf(data)
			)

			f := value.FieldByName(seg)
			if !f.IsValid() {
				existsJson := false
				for i := 0; i < valueType.NumField(); i++ {
					tf := valueType.Field(i)
					if tf.Tag.Get("json") == seg {
						existsJson = true
						f = value.Field(i)
						break
					}
				}

				if !existsJson {
					return nil, false
				}
			}
			data = f.Interface()
		case reflect.Ptr:
			data = reflect.ValueOf(data).Elem().Interface()
			continue
		default:
			return nil, false
		}
		index++
	}
	return data, true
}

func GetString(obj interface{}) string {
	if obj == nil {
		return ""
	}

	switch v := obj.(type) {
	case bool:
		if v {
			return "true"
		}
		return "false"
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case int:
		return strconv.FormatInt(int64(v), 10)
	case int8:
		return strconv.FormatInt(int64(v), 10)
	case int16:
		return strconv.FormatInt(int64(v), 10)
	case int32:
		return strconv.FormatInt(int64(v), 10)
	case int64:
		return strconv.FormatInt(v, 10)
	case uint:
		return strconv.FormatInt(int64(v), 10)
	case uint8:
		return strconv.FormatInt(int64(v), 10)
	case uint16:
		return strconv.FormatInt(int64(v), 10)
	case uint32:
		return strconv.FormatInt(int64(v), 10)
	case uint64:
		return strconv.FormatInt(int64(v), 10)
	case string:
		return v
	default:
		return ""
	}
}

package cache

import (
	"bytes"
	"reflect"

	"google.golang.org/protobuf/proto"
)

type Decoder func(interface{}) (interface{}, error)

func typeFromModel(model interface{}) reflect.Type {
	typ := reflect.TypeOf(model)
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	return typ
}

func ProtoDecode(model interface{}) Decoder {
	return func(data interface{}) (interface{}, error) {
		var byteData []byte
		switch value := data.(type) {
		case []byte:
			byteData = value
		case string:
			byteData = []byte(value)
		default:
			return data, nil
		}

		ret := reflect.New(typeFromModel(model))
		err := proto.Unmarshal(byteData, ret.Interface().(proto.Message))
		if err != nil {
			return nil, err
		}
		return ret.Interface(), nil
	}
}

func JSONDecode(model interface{}) Decoder {
	return func(data interface{}) (interface{}, error) {
		var byteData []byte
		switch value := data.(type) {
		case []byte:
			byteData = value
		case string:
			byteData = []byte(value)
		default:
			return data, nil
		}

		ret := reflect.New(typeFromModel(model))
		err := json.NewDecoder(bytes.NewBuffer(byteData)).Decode(ret.Interface())
		if err != nil {
			return nil, err
		}
		return ret.Interface(), nil
	}
}

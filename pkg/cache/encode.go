package cache

import (
	"git.kuainiujinke.com/ma/channel-service/pkg/cache/errors"
	"google.golang.org/protobuf/proto"
)

type encoder func(interface{}) ([]byte, error)

func protoEncode(value interface{}) ([]byte, error) {
	mes, ok := value.(proto.Message)
	if !ok {
		return nil, errors.ErrInvalidValue
	}
	return proto.Marshal(mes)
}

func JSONEncode(value interface{}) ([]byte, error) {
	return json.Marshal(value)
}

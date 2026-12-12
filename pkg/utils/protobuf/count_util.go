package protobuf

import (
	"google.golang.org/protobuf/proto"
)

// CountRepeated 返回响应中第一个 repeated 字段的长度。
func CountRepeated(source proto.Message) int64 {
	if source == nil {
		return 0
	}
	message := source.ProtoReflect()
	fields := message.Descriptor().Fields()
	for i := 0; i < fields.Len(); i++ {
		field := fields.Get(i)
		if field.IsList() {
			return int64(message.Get(field).List().Len())
		}
	}
	return 0
}

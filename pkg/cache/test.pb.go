// nolint
package cache

// versions:
// 	protoc-gen-go v1.36.11
// 	protoc        v6.33.2
// source: rights/v1/test.proto

import (
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"

	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
)

const (
	// Verify that this generated code is sufficiently up-to-date.
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
	// Verify that runtime/protoimpl is sufficiently up-to-date.
	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type TempModelPb struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	IsMember      bool                   `protobuf:"varint,1,opt,name=isMember,proto3" json:"isMember"`
	ExpireAt      int64                  `protobuf:"varint,2,opt,name=expireAt,proto3" json:"expireAt"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *TempModelPb) Reset() {
	*x = TempModelPb{}
	mi := &file_rights_v1_test_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *TempModelPb) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*TempModelPb) ProtoMessage() {}

func (x *TempModelPb) ProtoReflect() protoreflect.Message {
	mi := &file_rights_v1_test_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use TempModelPb.ProtoReflect.Descriptor instead.
func (*TempModelPb) Descriptor() ([]byte, []int) {
	return file_rights_v1_test_proto_rawDescGZIP(), []int{0}
}

func (x *TempModelPb) GetIsMember() bool {
	if x != nil {
		return x.IsMember
	}
	return false
}

func (x *TempModelPb) GetExpireAt() int64 {
	if x != nil {
		return x.ExpireAt
	}
	return 0
}

var File_rights_v1_test_proto protoreflect.FileDescriptor

const file_rights_v1_test_proto_rawDesc = "" +
	"\n" +
	"\x14rights/v1/test.proto\x12\trights.v1\"E\n" +
	"\vTempModelPb\x12\x1a\n" +
	"\bisMember\x18\x01 \x01(\bR\bisMember\x12\x1a\n" +
	"\bexpireAt\x18\x02 \x01(\x03R\bexpireAtB\x12Z\x10rights/api/v1;v1b\x06proto3"

var (
	file_rights_v1_test_proto_rawDescOnce sync.Once
	file_rights_v1_test_proto_rawDescData []byte
)

func file_rights_v1_test_proto_rawDescGZIP() []byte {
	file_rights_v1_test_proto_rawDescOnce.Do(func() {
		file_rights_v1_test_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_rights_v1_test_proto_rawDesc), len(file_rights_v1_test_proto_rawDesc)))
	})
	return file_rights_v1_test_proto_rawDescData
}

var file_rights_v1_test_proto_msgTypes = make([]protoimpl.MessageInfo, 1)
var file_rights_v1_test_proto_goTypes = []any{
	(*TempModelPb)(nil), // 0: rights.v1.TempModelPb
}
var file_rights_v1_test_proto_depIdxs = []int32{
	0, // [0:0] is the sub-list for method output_type
	0, // [0:0] is the sub-list for method input_type
	0, // [0:0] is the sub-list for extension type_name
	0, // [0:0] is the sub-list for extension extendee
	0, // [0:0] is the sub-list for field type_name
}

func init() { file_rights_v1_test_proto_init() }
func file_rights_v1_test_proto_init() {
	if File_rights_v1_test_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_rights_v1_test_proto_rawDesc), len(file_rights_v1_test_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   1,
			NumExtensions: 0,
			NumServices:   0,
		},
		GoTypes:           file_rights_v1_test_proto_goTypes,
		DependencyIndexes: file_rights_v1_test_proto_depIdxs,
		MessageInfos:      file_rights_v1_test_proto_msgTypes,
	}.Build()
	File_rights_v1_test_proto = out.File
	file_rights_v1_test_proto_goTypes = nil
	file_rights_v1_test_proto_depIdxs = nil
}

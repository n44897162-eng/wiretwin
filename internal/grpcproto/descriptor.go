package grpcproto

import (
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

const descriptorProtoSrc = `syntax = "proto3";
package google.protobuf;

message FileDescriptorSet { repeated FileDescriptorProto file = 1; }
message FileDescriptorProto {
  string name = 1;
  string package = 2;
  repeated string dependency = 3;
  repeated DescriptorProto message_type = 4;
  repeated EnumDescriptorProto enum_type = 5;
  repeated ServiceDescriptorProto service = 6;
  string syntax = 12;
}
message DescriptorProto {
  string name = 1;
  repeated FieldDescriptorProto field = 2;
  repeated DescriptorProto nested_type = 3;
  repeated EnumDescriptorProto enum_type = 4;
  MessageOptions options = 7;
}
message MessageOptions { bool map_entry = 7; }
message FieldDescriptorProto {
  string name = 1;
  int32 number = 3;
  int32 label = 4;
  int32 type = 5;
  string type_name = 6;
  string default_value = 7;
  int32 oneof_index = 9;
  string json_name = 10;
  bool proto3_optional = 17;
}
message EnumDescriptorProto {
  string name = 1;
  repeated EnumValueDescriptorProto value = 2;
}
message EnumValueDescriptorProto { string name = 1; int32 number = 2; }
message ServiceDescriptorProto {
  string name = 1;
  repeated MethodDescriptorProto method = 2;
}
message MethodDescriptorProto {
  string name = 1;
  string input_type = 2;
  string output_type = 3;
  bool client_streaming = 5;
  bool server_streaming = 6;
}
`

var (
	descOnce   sync.Once
	descSchema *Schema
	descErr    error
)

func descriptorSchema() (*Schema, error) {
	descOnce.Do(func() {
		f, err := ParseString("google/protobuf/descriptor.proto", descriptorProtoSrc)
		if err != nil {
			descErr = err
			return
		}
		s := NewSchema()
		s.addFile(f)
		if err := s.Resolve(); err != nil {
			descErr = err
			return
		}
		descSchema = s
	})
	return descSchema, descErr
}

var fieldTypeNumbers = map[string]int32{
	"double": 1, "float": 2, "int64": 3, "uint64": 4, "int32": 5, "fixed64": 6,
	"fixed32": 7, "bool": 8, "string": 9, "message": 11, "bytes": 12,
	"uint32": 13, "enum": 14, "sfixed32": 15, "sfixed64": 16, "sint32": 17, "sint64": 18,
}

var fieldTypeNames = map[int32]string{
	1: "double", 2: "float", 3: "int64", 4: "uint64", 5: "int32", 6: "fixed64",
	7: "fixed32", 8: "bool", 9: "string", 11: "message", 12: "bytes",
	13: "uint32", 14: "enum", 15: "sfixed32", 16: "sfixed64", 17: "sint32", 18: "sint64",
}

func descriptorFileName(f *File) string {
	if f == nil {
		return "unknown.proto"
	}
	name := f.Name
	if filepath.IsAbs(name) {
		name = filepath.Base(name)
	}
	if name == "" {
		return "unknown.proto"
	}
	return strings.ReplaceAll(name, "\\", "/")
}

func fileDescriptorMap(f *File) map[string]any {
	deps := make([]any, 0, len(f.Imports))
	for _, d := range f.Imports {
		deps = append(deps, d)
	}
	msgs := make([]any, 0, len(f.Messages))
	for _, m := range f.Messages {
		msgs = append(msgs, messageDescriptorMap(m, f))
	}
	enums := make([]any, 0, len(f.Enums))
	for _, e := range f.Enums {
		enums = append(enums, enumDescriptorMap(e))
	}
	svcs := make([]any, 0, len(f.Services))
	for _, svc := range f.Services {
		methods := make([]any, 0, len(svc.Methods))
		for _, m := range svc.Methods {
			methods = append(methods, map[string]any{
				"name": m.Name, "input_type": qualifiedTypeRef(m.Input, m.InputName),
				"output_type": qualifiedTypeRef(m.Output, m.OutputName),
				"client_streaming": m.ClientStreaming, "server_streaming": m.ServerStreaming,
			})
		}
		svcs = append(svcs, map[string]any{"name": svc.Name, "method": methods})
	}
	return map[string]any{
		"name": descriptorFileName(f), "package": f.Package, "dependency": deps,
		"message_type": msgs, "enum_type": enums, "service": svcs, "syntax": f.Syntax,
	}
}

func qualifiedTypeRef(m *Message, raw string) string {
	if m != nil {
		return "." + m.FullName
	}
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.HasPrefix(raw, ".") {
		return raw
	}
	return "." + raw
}

func messageDescriptorMap(m *Message, file *File) map[string]any {
	nested := make([]any, 0, len(m.Nested))
	for _, n := range m.Nested {
		nested = append(nested, messageDescriptorMap(n, file))
	}
	// Synthesize map entry descriptors for map fields.
	for _, f := range m.Fields {
		if f.Map {
			nested = append(nested, mapEntryDescriptor(m, f))
		}
	}
	enums := make([]any, 0, len(m.Enums))
	for _, e := range m.Enums {
		enums = append(enums, enumDescriptorMap(e))
	}
	fields := make([]any, 0, len(m.Fields))
	for _, f := range m.Fields {
		fields = append(fields, fieldDescriptorMap(m, f))
	}
	out := map[string]any{"name": m.Name, "field": fields, "nested_type": nested, "enum_type": enums}
	if m.MapEntry {
		out["options"] = map[string]any{"map_entry": true}
	}
	return out
}

func mapEntryDescriptor(parent *Message, f *Field) map[string]any {
	entryName := mapEntryName(f)
	entryFull := parent.FullName + "." + entryName
	keyField := map[string]any{"name": "key", "number": int32(1), "label": int32(1), "type": fieldTypeNumbers[mapScalarType(f.MapKey)], "json_name": "key"}
	if !scalarTypes[f.MapKey] {
		keyField["type"] = int32(9)
	}
	valField := map[string]any{"name": "value", "number": int32(2), "label": int32(1), "json_name": "value"}
	valField["type"], valField["type_name"] = descriptorTypeForMapValue(parent.File, f)
	return map[string]any{
		"name": entryName, "field": []any{keyField, valField},
		"options": map[string]any{"map_entry": true},
		"_full_name": entryFull,
	}
}

func mapEntryName(f *Field) string {
	name := f.Name
	if name == "" {
		name = "field"
	}
	return strings.ToUpper(name[:1]) + name[1:] + "Entry"
}

func mapScalarType(t string) string {
	if scalarTypes[t] {
		return t
	}
	return "string"
}

func descriptorTypeForMapValue(file *File, f *Field) (int32, string) {
	if scalarTypes[f.MapValue] {
		return fieldTypeNumbers[f.MapValue], ""
	}
	if f.Enum != nil {
		return fieldTypeNumbers["enum"], "." + f.Enum.FullName
	}
	if f.Message != nil {
		return fieldTypeNumbers["message"], "." + f.Message.FullName
	}
	return fieldTypeNumbers["string"], ""
}

func fieldDescriptorMap(parent *Message, f *Field) map[string]any {
	label := int32(1)
	if f.Repeated {
		label = 3
	} else if f.Label == "required" {
		label = 2
	}
	fm := map[string]any{"name": f.Name, "number": f.Number, "label": label, "json_name": f.JSONName}
	if f.Map {
		fm["type"] = fieldTypeNumbers["message"]
		fm["type_name"] = "." + parent.FullName + "." + mapEntryName(f)
		return fm
	}
	switch {
	case f.Message != nil:
		fm["type"] = fieldTypeNumbers["message"]
		fm["type_name"] = "." + f.Message.FullName
	case f.Enum != nil:
		fm["type"] = fieldTypeNumbers["enum"]
		fm["type_name"] = "." + f.Enum.FullName
	default:
		num, ok := fieldTypeNumbers[f.Type]
		if !ok {
			num = fieldTypeNumbers["string"]
		}
		fm["type"] = num
	}
	if f.Proto3Optional {
		fm["proto3_optional"] = true
	}
	if f.Oneof != "" {
		// oneof_index is omitted; declarations are not required for decoding.
	}
	return fm
}

func enumDescriptorMap(e *Enum) map[string]any {
	nums := make([]int, 0, len(e.Values))
	for n := range e.Values {
		nums = append(nums, int(n))
	}
	sort.Ints(nums)
	vals := make([]any, 0, len(nums))
	for _, n := range nums {
		vals = append(vals, map[string]any{"name": e.Values[int32(n)], "number": int32(n)})
	}
	return map[string]any{"name": e.Name, "value": vals}
}

// BuildDescriptorSet encodes all loaded files as a google.protobuf.FileDescriptorSet.
func BuildDescriptorSet(schema *Schema) ([]byte, error) {
	if schema == nil {
		return nil, errors.New("nil schema")
	}
	ds, err := descriptorSchema()
	if err != nil {
		return nil, err
	}
	msg := ds.Messages["google.protobuf.FileDescriptorSet"]
	files := make([]any, 0, len(schema.Order))
	for _, f := range schema.Order {
		files = append(files, fileDescriptorMap(f))
	}
	return EncodeMessage(msg, map[string]any{"file": files})
}

// BuildFileDescriptorProto encodes one file as a google.protobuf.FileDescriptorProto.
func BuildFileDescriptorProto(schema *Schema, file *File) ([]byte, error) {
	ds, err := descriptorSchema()
	if err != nil {
		return nil, err
	}
	if file == nil {
		return nil, errors.New("nil file")
	}
	msg := ds.Messages["google.protobuf.FileDescriptorProto"]
	return EncodeMessage(msg, fileDescriptorMap(file))
}

// SchemaFromDescriptorSet parses a FileDescriptorSet into a Schema.
func SchemaFromDescriptorSet(data []byte) (*Schema, error) {
	ds, err := descriptorSchema()
	if err != nil {
		return nil, err
	}
	decoded, err := DecodeMessage(ds.Messages["google.protobuf.FileDescriptorSet"], data)
	if err != nil {
		return nil, fmt.Errorf("decode FileDescriptorSet: %w", err)
	}
	filesRaw, _ := decoded["file"].([]any)
	if len(filesRaw) == 0 {
		return nil, errors.New("empty FileDescriptorSet")
	}
	s := NewSchema()
	for _, fr := range filesRaw {
		fm, ok := fr.(map[string]any)
		if !ok {
			continue
		}
		if err := s.addDescriptorFile(fm); err != nil {
			return nil, err
		}
	}
	if err := s.Resolve(); err != nil {
		return nil, err
	}
	return s, nil
}

// SchemaFromDescriptorFiles parses individual FileDescriptorProto bytes (reflection response).
func SchemaFromDescriptorFiles(files [][]byte) (*Schema, error) {
	if len(files) == 0 {
		return nil, errors.New("no file descriptors")
	}
	ds, err := descriptorSchema()
	if err != nil {
		return nil, err
	}
	msg := ds.Messages["google.protobuf.FileDescriptorProto"]
	s := NewSchema()
	for _, fb := range files {
		decoded, err := DecodeMessage(msg, fb)
		if err != nil {
			return nil, fmt.Errorf("decode FileDescriptorProto: %w", err)
		}
		if err := s.addDescriptorFile(decoded); err != nil {
			return nil, err
		}
	}
	if err := s.Resolve(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Schema) addDescriptorFile(fm map[string]any) error {
	name, _ := fm["name"].(string)
	pkg, _ := fm["package"].(string)
	syntax, _ := fm["syntax"].(string)
	if syntax == "" {
		syntax = "proto2"
	}
	f := &File{Name: name, Package: pkg, Syntax: syntax}
	for _, d := range asAnySlice(fm["dependency"]) {
		if ds, ok := d.(string); ok {
			f.Imports = append(f.Imports, ds)
		}
	}
	for _, er := range asAnySlice(fm["enum_type"]) {
		if em, ok := er.(map[string]any); ok {
			f.Enums = append(f.Enums, s.enumFromDescriptor(em, pkg, f))
		}
	}
	for _, mr := range asAnySlice(fm["message_type"]) {
		if mm, ok := mr.(map[string]any); ok {
			f.Messages = append(f.Messages, s.messageFromDescriptor(mm, pkg, f))
		}
	}
	for _, sr := range asAnySlice(fm["service"]) {
		sm, ok := sr.(map[string]any)
		if !ok {
			continue
		}
		svcName, _ := sm["name"].(string)
		svc := &Service{Name: svcName, FullName: fullName(pkg, svcName), File: f}
		for _, mr := range asAnySlice(sm["method"]) {
			mm, ok := mr.(map[string]any)
			if !ok {
				continue
			}
			mName, _ := mm["name"].(string)
			in, _ := mm["input_type"].(string)
			out, _ := mm["output_type"].(string)
			cs, _ := mm["client_streaming"].(bool)
			ss, _ := mm["server_streaming"].(bool)
			svc.Methods = append(svc.Methods, &Method{
				Name: mName, Service: svc.FullName, FullName: svc.FullName + "." + mName,
				InputName: strings.TrimPrefix(in, "."), OutputName: strings.TrimPrefix(out, "."),
				ClientStreaming: cs, ServerStreaming: ss, ServiceRef: svc,
			})
		}
		f.Services = append(f.Services, svc)
	}
	s.addFile(f)
	return nil
}

func (s *Schema) enumFromDescriptor(em map[string]any, scope string, file *File) *Enum {
	name, _ := em["name"].(string)
	en := &Enum{Name: name, FullName: fullName(scope, name), Values: map[int32]string{}, ByName: map[string]int32{}, File: file}
	for _, vr := range asAnySlice(em["value"]) {
		vm, ok := vr.(map[string]any)
		if !ok {
			continue
		}
		vn, _ := vm["name"].(string)
		num := int32(toInt64NoErr(vm["number"]))
		en.Values[num] = vn
		if _, exists := en.ByName[vn]; !exists {
			en.ByName[vn] = num
		}
	}
	return en
}

func (s *Schema) messageFromDescriptor(mm map[string]any, scope string, file *File) *Message {
	name, _ := mm["name"].(string)
	msg := &Message{Name: name, FullName: fullName(scope, name), FieldByNo: map[int32]*Field{}, ByName: map[string]*Field{}, File: file}
	if opts, ok := mm["options"].(map[string]any); ok {
		if me, ok := opts["map_entry"].(bool); ok {
			msg.MapEntry = me
		}
	}
	for _, er := range asAnySlice(mm["enum_type"]) {
		if em, ok := er.(map[string]any); ok {
			msg.Enums = append(msg.Enums, s.enumFromDescriptor(em, msg.FullName, file))
			e := msg.Enums[len(msg.Enums)-1]
			s.Enums[e.FullName] = e
		}
	}
	for _, nr := range asAnySlice(mm["nested_type"]) {
		if nm, ok := nr.(map[string]any); ok {
			nested := s.messageFromDescriptor(nm, msg.FullName, file)
			msg.Nested = append(msg.Nested, nested)
		}
	}
	for _, fr := range asAnySlice(mm["field"]) {
		fm, ok := fr.(map[string]any)
		if !ok {
			continue
		}
		f := &Field{}
		f.Name, _ = fm["name"].(string)
		f.JSONName, _ = fm["json_name"].(string)
		if f.JSONName == "" {
			f.JSONName = jsonName(f.Name)
		}
		f.Number = int32(toInt64NoErr(fm["number"]))
		label := int32(toInt64NoErr(fm["label"]))
		f.Repeated = label == 3
		if label == 2 {
			f.Label = "required"
		} else {
			f.Label = "optional"
		}
		f.Proto3Optional, _ = fm["proto3_optional"].(bool)
		tn, _ := fm["type_name"].(string)
		tn = strings.TrimPrefix(tn, ".")
		tnum := int32(toInt64NoErr(fm["type"]))
		tname := fieldTypeNames[tnum]
		if tname == "message" || tname == "enum" {
			f.Type = "named"
			f.TypeName = tn
		} else if tname == "" {
			f.Type = "string"
		} else {
			f.Type = tname
		}
		msg.Fields = append(msg.Fields, f)
		if f.Number > 0 {
			msg.FieldByNo[f.Number] = f
		}
		msg.ByName[f.Name] = f
	}
	// Convert fields targeting map entry messages into map fields.
	for _, f := range msg.Fields {
		if !f.Repeated || f.Type != "named" {
			continue
		}
		entry := s.Messages[f.TypeName]
		if entry == nil {
			for _, n := range msg.Nested {
				if n.FullName == f.TypeName {
					entry = n
					break
				}
			}
		}
		if entry == nil || !entry.MapEntry {
			continue
		}
		kf := entry.FieldByNo[1]
		vf := entry.FieldByNo[2]
		if kf == nil || vf == nil {
			continue
		}
		f.Map = true
		f.Repeated = true
		f.Type = "message"
		f.MapKey = mapFieldTypeString(kf)
		f.MapValue = mapFieldTypeString(vf)
		if vf.Message != nil {
			f.Message = vf.Message
		} else if vf.Enum != nil {
			f.Enum = vf.Enum
		}
		// Resolve named map value against schema after messages are registered.
		if vf.TypeName != "" {
			if vm := s.Messages[vf.TypeName]; vm != nil {
				f.Message = vm
			} else if ve := s.Enums[vf.TypeName]; ve != nil {
				f.Enum = ve
			}
		}
	}
	s.Messages[msg.FullName] = msg
	return msg
}

func mapFieldTypeString(f *Field) string {
	if f.Type == "named" {
		return f.TypeName
	}
	return f.Type
}

func asAnySlice(v any) []any {
	if v == nil {
		return nil
	}
	if a, ok := v.([]any); ok {
		return a
	}
	return []any{v}
}

func toInt64NoErr(v any) int64 {
	n, err := toInt64(v)
	if err != nil {
		return 0
	}
	return n
}

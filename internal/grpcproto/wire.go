package grpcproto

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

const maxRecursionDepth = 64

// ---------------- protobuf wire primitives ----------------

func readVarint(b []byte) (uint64, int, error) {
	var v uint64
	for i := 0; i < len(b) && i < 10; i++ {
		c := b[i]
		v |= uint64(c&0x7f) << (7 * i)
		if c < 0x80 {
			return v, i + 1, nil
		}
	}
	return 0, 0, errors.New("truncated or overlong varint")
}

func appendVarint(dst []byte, v uint64) []byte {
	for v >= 0x80 {
		dst = append(dst, byte(v)|0x80)
		v >>= 7
	}
	return append(dst, byte(v))
}

func appendTag(dst []byte, num int32, wire int) []byte {
	return appendVarint(dst, uint64(num)<<3|uint64(wire))
}

func appendBytesField(dst []byte, num int32, b []byte) []byte {
	dst = appendTag(dst, num, 2)
	dst = appendVarint(dst, uint64(len(b)))
	return append(dst, b...)
}

func appendStringField(dst []byte, num int32, s string) []byte {
	return appendBytesField(dst, num, []byte(s))
}

func appendVarintField(dst []byte, num int32, v uint64) []byte {
	dst = appendTag(dst, num, 0)
	return appendVarint(dst, v)
}

func appendBoolField(dst []byte, num int32, v bool) []byte {
	if v {
		return appendVarintField(dst, num, 1)
	}
	return appendVarintField(dst, num, 0)
}

func zigzagEncode(v int64) uint64   { return uint64((v << 1) ^ (v >> 63)) }
func zigzagDecode(v uint64) int64   { return int64(v>>1) ^ -int64(v&1) }
func zigzag32Encode(v int32) uint32 { return uint32((v << 1) ^ (v >> 31)) }
func zigzag32Decode(v uint32) int32 { return int32((v >> 1) ^ -(v & 1)) }

func wireTypeFor(f *Field) int {
	switch f.Type {
	case "double", "fixed64", "sfixed64":
		return 1
	case "float", "fixed32", "sfixed32":
		return 5
	case "string", "bytes", "message", "enum":
		if f.Type == "enum" {
			return 0
		}
		return 2
	default:
		return 0
	}
}

func isPackable(f *Field) bool {
	if f.Map || f.Repeated == false {
		return false
	}
	switch f.Type {
	case "string", "bytes", "message":
		return false
	default:
		return true
	}
}

func skipWireValue(data []byte, wire int) (int, error) {
	switch wire {
	case 0:
		_, n, err := readVarint(data)
		return n, err
	case 1:
		if len(data) < 8 {
			return 0, io.ErrUnexpectedEOF
		}
		return 8, nil
	case 2:
		l, n, err := readVarint(data)
		if err != nil {
			return 0, err
		}
		if l > uint64(len(data)-n) {
			return 0, io.ErrUnexpectedEOF
		}
		return n + int(l), nil
	case 5:
		if len(data) < 4 {
			return 0, io.ErrUnexpectedEOF
		}
		return 4, nil
	default:
		return 0, fmt.Errorf("unsupported wire type %d", wire)
	}
}

func readLengthDelimited(data []byte) ([]byte, int, error) {
	l, n, err := readVarint(data)
	if err != nil {
		return nil, 0, err
	}
	if l > uint64(len(data)-n) || l > uint64(256<<20) {
		return nil, 0, io.ErrUnexpectedEOF
	}
	return data[n : n+int(l)], n + int(l), nil
}

// ---------------- decoding ----------------

// DecodeMessage decodes protobuf wire bytes into a JSON-compatible map.
func DecodeMessage(msg *Message, data []byte) (map[string]any, error) {
	if msg == nil {
		return nil, errors.New("nil message descriptor")
	}
	v, err := decodeMessageDepth(msg, data, 0)
	if err != nil {
		return nil, err
	}
	return v, nil
}

func decodeMessageDepth(msg *Message, data []byte, depth int) (map[string]any, error) {
	if depth > maxRecursionDepth {
		return nil, errors.New("protobuf recursion depth exceeded")
	}
	out := map[string]any{}
	pos := 0
	for pos < len(data) {
		tag, n, err := readVarint(data[pos:])
		if err != nil {
			return nil, err
		}
		pos += n
		fieldNum := int32(tag >> 3)
		wire := int(tag & 7)
		if fieldNum <= 0 {
			return nil, fmt.Errorf("invalid field number %d", fieldNum)
		}
		f := msg.FieldByNo[fieldNum]
		if f == nil {
			skip, err := skipWireValue(data[pos:], wire)
			if err != nil {
				return nil, err
			}
			pos += skip
			continue
		}
		if f.Map {
			if wire != 2 {
				return nil, fmt.Errorf("field %s: map expects wire type 2, got %d", f.Name, wire)
			}
			entry, used, err := readLengthDelimited(data[pos:])
			if err != nil {
				return nil, err
			}
			pos += used
			key, val, err := decodeMapEntry(f, entry, depth+1)
			if err != nil {
				return nil, fmt.Errorf("field %s map entry: %w", f.Name, err)
			}
			m, _ := out[f.Name].(map[string]any)
			if m == nil {
				m = map[string]any{}
				out[f.Name] = m
			}
			m[key] = val
			continue
		}
		if f.Repeated && wire == 2 && isPackable(f) {
			payload, used, err := readLengthDelimited(data[pos:])
			if err != nil {
				return nil, err
			}
			pos += used
			arr, _ := out[f.Name].([]any)
			sub := payload
			for len(sub) > 0 {
				val, consumed, err := decodeScalar(f, scalarWire(f.Type), sub, depth+1)
				if err != nil {
					return nil, fmt.Errorf("field %s packed: %w", f.Name, err)
				}
				arr = append(arr, val)
				sub = sub[consumed:]
			}
			out[f.Name] = arr
			continue
		}
		val, used, err := decodeField(f, wire, data[pos:], depth+1)
		if err != nil {
			return nil, fmt.Errorf("field %s (#%d): %w", f.Name, f.Number, err)
		}
		pos += used
		if f.Repeated {
			arr, _ := out[f.Name].([]any)
			arr = append(arr, val)
			out[f.Name] = arr
		} else {
			out[f.Name] = val
		}
	}
	return out, nil
}

func scalarWire(t string) int {
	switch t {
	case "double", "fixed64", "sfixed64":
		return 1
	case "float", "fixed32", "sfixed32":
		return 5
	case "string", "bytes", "message":
		return 2
	default:
		return 0
	}
}

func decodeField(f *Field, wire int, data []byte, depth int) (any, int, error) {
	if f.Type == "message" {
		if wire != 2 {
			return nil, 0, fmt.Errorf("message expects wire type 2, got %d", wire)
		}
		b, used, err := readLengthDelimited(data)
		if err != nil {
			return nil, 0, err
		}
		if f.Message == nil {
			return nil, 0, errors.New("unresolved message type")
		}
		v, err := decodeMessageDepth(f.Message, b, depth)
		if err != nil {
			return nil, 0, err
		}
		return v, used, nil
	}
	if f.Type == "enum" {
		if wire != 0 {
			return nil, 0, fmt.Errorf("enum expects wire type 0, got %d", wire)
		}
		v, n, err := readVarint(data)
		if err != nil {
			return nil, 0, err
		}
		num := int32(v)
		if f.Enum != nil {
			if name, ok := f.Enum.Values[num]; ok {
				return name, n, nil
			}
		}
		return num, n, nil
	}
	return decodeScalar(f, wire, data, depth)
}

func decodeScalar(f *Field, wire int, data []byte, depth int) (any, int, error) {
	if wire != scalarWire(f.Type) {
		return nil, 0, fmt.Errorf("type %s expects wire type %d, got %d", f.Type, scalarWire(f.Type), wire)
	}
	switch f.Type {
	case "string":
		b, used, err := readLengthDelimited(data)
		if err != nil {
			return nil, 0, err
		}
		return string(b), used, nil
	case "bytes":
		b, used, err := readLengthDelimited(data)
		if err != nil {
			return nil, 0, err
		}
		return base64.StdEncoding.EncodeToString(b), used, nil
	case "double":
		if len(data) < 8 {
			return nil, 0, io.ErrUnexpectedEOF
		}
		return math.Float64frombits(binary.LittleEndian.Uint64(data)), 8, nil
	case "float":
		if len(data) < 4 {
			return nil, 0, io.ErrUnexpectedEOF
		}
		return float64(math.Float32frombits(binary.LittleEndian.Uint32(data))), 4, nil
	case "fixed64":
		if len(data) < 8 {
			return nil, 0, io.ErrUnexpectedEOF
		}
		return binary.LittleEndian.Uint64(data), 8, nil
	case "sfixed64":
		if len(data) < 8 {
			return nil, 0, io.ErrUnexpectedEOF
		}
		return int64(binary.LittleEndian.Uint64(data)), 8, nil
	case "fixed32":
		if len(data) < 4 {
			return nil, 0, io.ErrUnexpectedEOF
		}
		return uint64(binary.LittleEndian.Uint32(data)), 4, nil
	case "sfixed32":
		if len(data) < 4 {
			return nil, 0, io.ErrUnexpectedEOF
		}
		return int32(binary.LittleEndian.Uint32(data)), 4, nil
	}
	v, used, err := readVarint(data)
	if err != nil {
		return nil, 0, err
	}
	switch f.Type {
	case "int32":
		return int32(v), used, nil
	case "int64":
		return int64(v), used, nil
	case "uint32":
		return uint32(v), used, nil
	case "uint64":
		return v, used, nil
	case "sint32":
		return zigzag32Decode(uint32(v)), used, nil
	case "sint64":
		return zigzagDecode(v), used, nil
	case "bool":
		return v != 0, used, nil
	case "enum":
		if f.Enum != nil {
			if name, ok := f.Enum.Values[int32(v)]; ok {
				return name, used, nil
			}
		}
		return int32(v), used, nil
	default:
		return nil, 0, fmt.Errorf("unsupported scalar type %q", f.Type)
	}
}

func decodeMapEntry(f *Field, data []byte, depth int) (string, any, error) {
	var keyVal any = ""
	var valVal any
	var valSet bool
	pos := 0
	for pos < len(data) {
		tag, n, err := readVarint(data[pos:])
		if err != nil {
			return "", nil, err
		}
		pos += n
		num := int32(tag >> 3)
		wire := int(tag & 7)
		switch num {
		case 1:
			kf := &Field{Type: f.MapKey}
			if !scalarTypes[f.MapKey] {
				kf.Type = "string"
			}
			v, used, err := decodeScalar(kf, wire, data[pos:], depth)
			if err != nil {
				return "", nil, err
			}
			pos += used
			keyVal = v
		case 2:
			valField := &Field{Type: f.MapValue, Message: f.Message, Enum: f.Enum}
			if f.MapValue == "message" {
				// resolved via f.Message in parser; MapValue holds named type only.
				valField.Type = "message"
			} else if !scalarTypes[f.MapValue] {
				if f.Enum != nil {
					valField.Type = "enum"
				} else {
					valField.Type = "message"
				}
			}
			v, used, err := decodeField(valField, wire, data[pos:], depth)
			if err != nil {
				return "", nil, err
			}
			pos += used
			valVal = v
			valSet = true
		default:
			skip, err := skipWireValue(data[pos:], wire)
			if err != nil {
				return "", nil, err
			}
			pos += skip
		}
	}
	if !valSet {
		valVal = mapValueDefault(f)
	}
	return mapKeyString(keyVal), valVal, nil
}

func mapValueDefault(f *Field) any {
	switch f.MapValue {
	case "string":
		return ""
	case "bool":
		return false
	case "bytes":
		return ""
	case "double", "float":
		return float64(0)
	case "message":
		return map[string]any{}
	case "enum":
		if f.Enum != nil {
			if name, ok := f.Enum.Values[0]; ok {
				return name
			}
		}
		return int32(0)
	default:
		return int64(0)
	}
}

func mapKeyString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case bool:
		return strconv.FormatBool(x)
	case int32:
		return strconv.FormatInt(int64(x), 10)
	case int64:
		return strconv.FormatInt(x, 10)
	case uint32:
		return strconv.FormatUint(uint64(x), 10)
	case uint64:
		return strconv.FormatUint(x, 10)
	default:
		return fmt.Sprint(x)
	}
}

// ---------------- encoding ----------------

// EncodeMessage encodes a JSON-compatible map into protobuf wire bytes.
func EncodeMessage(msg *Message, values map[string]any) ([]byte, error) {
	if msg == nil {
		return nil, errors.New("nil message descriptor")
	}
	var out []byte
	for _, f := range msg.Fields {
		v, ok := lookupFieldValue(values, f)
		if !ok || v == nil {
			continue
		}
		if f.Map {
			m, ok := asStringMap(v)
			if !ok {
				return nil, fmt.Errorf("field %s: expected map, got %T", f.Name, v)
			}
			keys := make([]string, 0, len(m))
			for k := range m {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				entry, err := encodeMapEntry(f, k, m[k])
				if err != nil {
					return nil, fmt.Errorf("field %s[%s]: %w", f.Name, k, err)
				}
				out = appendBytesField(out, f.Number, entry)
			}
			continue
		}
		if f.Repeated {
			arr, ok := asSlice(v)
			if !ok {
				return nil, fmt.Errorf("field %s: expected repeated array, got %T", f.Name, v)
			}
			for _, item := range arr {
				enc, err := encodeSingleField(f, item)
				if err != nil {
					return nil, fmt.Errorf("field %s: %w", f.Name, err)
				}
				out = append(out, enc...)
			}
			continue
		}
		enc, err := encodeSingleField(f, v)
		if err != nil {
			return nil, fmt.Errorf("field %s: %w", f.Name, err)
		}
		out = append(out, enc...)
	}
	return out, nil
}

func lookupFieldValue(values map[string]any, f *Field) (any, bool) {
	if values == nil {
		return nil, false
	}
	if v, ok := values[f.Name]; ok {
		return v, true
	}
	if f.JSONName != "" {
		if v, ok := values[f.JSONName]; ok {
			return v, true
		}
	}
	for k, v := range values {
		if strings.EqualFold(k, f.Name) || (f.JSONName != "" && strings.EqualFold(k, f.JSONName)) {
			return v, true
		}
	}
	return nil, false
}

func asStringMap(v any) (map[string]any, bool) {
	switch m := v.(type) {
	case map[string]any:
		return m, true
	case map[string]string:
		out := map[string]any{}
		for k, vv := range m {
			out[k] = vv
		}
		return out, true
	default:
		return nil, false
	}
}

func asSlice(v any) ([]any, bool) {
	switch a := v.(type) {
	case []any:
		return a, true
	case []string:
		out := make([]any, len(a))
		for i, s := range a {
			out[i] = s
		}
		return out, true
	default:
		return nil, false
	}
}

func encodeSingleField(f *Field, v any) ([]byte, error) {
	if f.Type == "message" {
		if f.Message == nil {
			return nil, errors.New("unresolved message type")
		}
		m, ok := asStringMap(v)
		if !ok {
			return nil, fmt.Errorf("expected object, got %T", v)
		}
		payload, err := EncodeMessage(f.Message, m)
		if err != nil {
			return nil, err
		}
		return appendBytesField(nil, f.Number, payload), nil
	}
	wire := wireTypeFor(f)
	var payload []byte
	switch f.Type {
	case "string":
		s, ok := v.(string)
		if !ok {
			s = fmt.Sprint(v)
		}
		payload = []byte(s)
	case "bytes":
		switch x := v.(type) {
		case string:
			b, err := base64.StdEncoding.DecodeString(x)
			if err != nil {
				// Allow raw text bytes when the value is not valid base64.
				b = []byte(x)
			}
			payload = b
		case []byte:
			payload = x
		default:
			return nil, fmt.Errorf("bytes expects base64 string, got %T", v)
		}
	case "enum":
		if s, ok := v.(string); ok {
			if f.Enum != nil {
				if num, exists := f.Enum.ByName[s]; exists {
					payload = appendVarint(nil, uint64(num))
					break
				}
			}
			if n, err := strconv.ParseInt(s, 10, 32); err == nil {
				payload = appendVarint(nil, uint64(int32(n)))
				break
			}
			return nil, fmt.Errorf("unknown enum value %q", s)
		}
		n, err := toInt64(v)
		if err != nil {
			return nil, err
		}
		payload = appendVarint(nil, uint64(n))
	case "bool":
		b, ok := v.(bool)
		if !ok {
			return nil, fmt.Errorf("bool expects bool, got %T", v)
		}
		if b {
			payload = []byte{1}
		} else {
			payload = []byte{0}
		}
	case "double":
		fv, err := toFloat64(v)
		if err != nil {
			return nil, err
		}
		payload = make([]byte, 8)
		binary.LittleEndian.PutUint64(payload, math.Float64bits(fv))
	case "float":
		fv, err := toFloat64(v)
		if err != nil {
			return nil, err
		}
		payload = make([]byte, 4)
		binary.LittleEndian.PutUint32(payload, math.Float32bits(float32(fv)))
	case "fixed64":
		u, err := toUint64(v)
		if err != nil {
			return nil, err
		}
		payload = make([]byte, 8)
		binary.LittleEndian.PutUint64(payload, u)
	case "sfixed64":
		n, err := toInt64(v)
		if err != nil {
			return nil, err
		}
		payload = make([]byte, 8)
		binary.LittleEndian.PutUint64(payload, uint64(n))
	case "fixed32":
		u, err := toUint64(v)
		if err != nil {
			return nil, err
		}
		payload = make([]byte, 4)
		binary.LittleEndian.PutUint32(payload, uint32(u))
	case "sfixed32":
		n, err := toInt64(v)
		if err != nil {
			return nil, err
		}
		payload = make([]byte, 4)
		binary.LittleEndian.PutUint32(payload, uint32(int32(n)))
	case "sint32":
		n, err := toInt64(v)
		if err != nil {
			return nil, err
		}
		payload = appendVarint(nil, uint64(zigzag32Encode(int32(n))))
	case "sint64":
		n, err := toInt64(v)
		if err != nil {
			return nil, err
		}
		payload = appendVarint(nil, zigzagEncode(n))
	default:
		u, err := toUint64(v)
		if err != nil {
			return nil, err
		}
		payload = appendVarint(nil, u)
	}
	if wire == 2 {
		return appendBytesField(nil, f.Number, payload), nil
	}
	out := appendTag(nil, f.Number, wire)
	return append(out, payload...), nil
}

func encodeMapEntry(f *Field, key string, val any) ([]byte, error) {
	var out []byte
	keyField := &Field{Number: 1, Name: "key", Type: f.MapKey}
	if !scalarTypes[f.MapKey] {
		keyField.Type = "string"
	}
	var kv any = key
	switch f.MapKey {
	case "bool":
		b, _ := strconv.ParseBool(key)
		kv = b
	case "int32", "sint32", "sfixed32":
		n, _ := strconv.ParseInt(key, 10, 32)
		kv = int32(n)
	case "int64", "sint64", "sfixed64":
		n, _ := strconv.ParseInt(key, 10, 64)
		kv = n
	case "uint32", "fixed32":
		n, _ := strconv.ParseUint(key, 10, 32)
		kv = uint32(n)
	case "uint64", "fixed64":
		n, _ := strconv.ParseUint(key, 10, 64)
		kv = n
	}
	enc, err := encodeSingleField(keyField, kv)
	if err != nil {
		return nil, err
	}
	out = append(out, enc...)
	valField := &Field{Number: 2, Name: "value", Type: f.MapValue, Message: f.Message, Enum: f.Enum}
	if f.MapValue == "message" {
		valField.Type = "message"
	} else if !scalarTypes[f.MapValue] {
		if f.Enum != nil {
			valField.Type = "enum"
		} else {
			valField.Type = "message"
		}
	}
	if val != nil {
		enc, err := encodeSingleField(valField, val)
		if err != nil {
			return nil, err
		}
		out = append(out, enc...)
	}
	return out, nil
}

func toInt64(v any) (int64, error) {
	switch x := v.(type) {
	case int:
		return int64(x), nil
	case int32:
		return int64(x), nil
	case int64:
		return x, nil
	case uint32:
		return int64(x), nil
	case uint64:
		return int64(x), nil
	case float64:
		return int64(x), nil
	case json.Number:
		if n, err := x.Int64(); err == nil {
			return n, nil
		}
		f, err := x.Float64()
		return int64(f), err
	case string:
		return strconv.ParseInt(x, 10, 64)
	default:
		return 0, fmt.Errorf("expected integer, got %T", v)
	}
}

func toUint64(v any) (uint64, error) {
	switch x := v.(type) {
	case int:
		if x < 0 {
			return uint64(x), nil
		}
		return uint64(x), nil
	case int32:
		return uint64(uint32(x)), nil
	case int64:
		return uint64(x), nil
	case uint32:
		return uint64(x), nil
	case uint64:
		return x, nil
	case float64:
		return uint64(x), nil
	case json.Number:
		if n, err := x.Int64(); err == nil {
			return uint64(n), nil
		}
		u, err := strconv.ParseUint(x.String(), 10, 64)
		return u, err
	case string:
		return strconv.ParseUint(x, 10, 64)
	default:
		return 0, fmt.Errorf("expected unsigned integer, got %T", v)
	}
}

func toFloat64(v any) (float64, error) {
	switch x := v.(type) {
	case float64:
		return x, nil
	case float32:
		return float64(x), nil
	case int:
		return float64(x), nil
	case int32:
		return float64(x), nil
	case int64:
		return float64(x), nil
	case uint64:
		return float64(x), nil
	case json.Number:
		return x.Float64()
	case string:
		return strconv.ParseFloat(x, 64)
	default:
		return 0, fmt.Errorf("expected number, got %T", v)
	}
}

// ---------------- gRPC framing ----------------

type Frame struct {
	Index      int
	Compressed bool
	Trailer    bool
	Trailers   map[string]string
	Length     int
	Payload    []byte
	Raw        []byte
}

func SplitFrames(body []byte) ([]Frame, error) {
	frames, err := splitBinaryFrames(body)
	if err != nil && len(frames) == 0 && looksLikeBase64GRPCWeb(body) {
		if decoded, berr := DecodeGRPCWebText(body); berr == nil && len(decoded) > 0 {
			if wf, werr := splitBinaryFrames(decoded); werr == nil && len(wf) > 0 {
				return wf, nil
			}
		}
	}
	return frames, err
}

// SplitFramesWithContentType decodes gRPC, gRPC-Web binary, or gRPC-Web-text frames.
func SplitFramesWithContentType(body []byte, contentType string) ([]Frame, error) {
	if IsGRPCWebText(contentType) {
		decoded, err := DecodeGRPCWebText(body)
		if err != nil {
			return nil, err
		}
		return splitBinaryFrames(decoded)
	}
	return SplitFrames(body)
}

func splitBinaryFrames(body []byte) ([]Frame, error) {
	var out []Frame
	pos := 0
	for pos < len(body) {
		if len(body)-pos < 5 {
			return out, fmt.Errorf("truncated gRPC frame header (%d trailing bytes)", len(body)-pos)
		}
		flag := body[pos]
		length := int(binary.BigEndian.Uint32(body[pos+1 : pos+5]))
		if length < 0 || length > 256<<20 {
			return out, fmt.Errorf("invalid gRPC frame length %d", length)
		}
		if len(body)-pos-5 < length {
			return out, fmt.Errorf("truncated gRPC frame: need %d bytes, have %d", length, len(body)-pos-5)
		}
		raw := append([]byte(nil), body[pos:pos+5+length]...)
		payload := append([]byte(nil), body[pos+5:pos+5+length]...)
		isTrailer := flag&0x80 != 0
		compressed := flag&0x01 != 0
		if compressed {
			dec, err := gunzip(payload)
			if err != nil {
				return out, fmt.Errorf("gRPC compressed frame #%d: %w", len(out), err)
			}
			payload = dec
		}
		fr := Frame{Index: len(out), Compressed: compressed, Trailer: isTrailer, Length: length, Payload: payload, Raw: raw}
		if isTrailer {
			fr.Trailers = parseGRPCWebTrailers(payload)
		}
		out = append(out, fr)
		pos += 5 + length
	}
	return out, nil
}

func gunzip(b []byte) ([]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	return io.ReadAll(io.LimitReader(zr, 256<<20))
}

func JoinFrames(payloads [][]byte) []byte {
	var out []byte
	for _, p := range payloads {
		hdr := make([]byte, 5)
		hdr[0] = 0
		binary.BigEndian.PutUint32(hdr[1:], uint32(len(p)))
		out = append(out, hdr...)
		out = append(out, p...)
	}
	return out
}

// DecodedFrame is the JSON-facing representation of a gRPC / gRPC-Web frame.
type DecodedFrame struct {
	Index      int               `json:"index"`
	Direction  string            `json:"direction,omitempty"`
	Compressed bool              `json:"compressed"`
	Trailer    bool              `json:"trailer,omitempty"`
	Trailers   map[string]string `json:"trailers,omitempty"`
	Length     int               `json:"length"`
	Message    any               `json:"message,omitempty"`
	Error      string            `json:"error,omitempty"`
}

// DecodeBody decodes all gRPC frames in a request or response body using the schema method.
func DecodeBody(schema *Schema, methodPath, direction string, body []byte) (any, []DecodedFrame, error) {
	if schema == nil {
		return nil, nil, errors.New("no protobuf schema loaded")
	}
	m := schema.MethodForPath(methodPath)
	if m == nil {
		return nil, nil, fmt.Errorf("no gRPC method matches %q", methodPath)
	}
	msg := m.Output
	if strings.EqualFold(direction, "request") || strings.EqualFold(direction, "c2s") {
		msg = m.Input
	}
	if msg == nil {
		return nil, nil, fmt.Errorf("method %s has no message descriptor", m.FullName)
	}
	frames, err := SplitFrames(body)
	if err != nil && len(frames) == 0 {
		return nil, nil, err
	}
	out := make([]DecodedFrame, 0, len(frames))
	var messages []any
	for _, f := range frames {
		df := DecodedFrame{Index: f.Index, Direction: direction, Compressed: f.Compressed, Trailer: f.Trailer, Trailers: f.Trailers, Length: f.Length}
		if f.Trailer {
			out = append(out, df)
			continue
		}
		decoded, derr := DecodeMessage(msg, f.Payload)
		if derr != nil {
			df.Error = derr.Error()
		} else {
			df.Message = decoded
			messages = append(messages, decoded)
		}
		out = append(out, df)
	}
	if err != nil {
		return messages, out, err
	}
	switch len(messages) {
	case 0:
		return nil, out, nil
	case 1:
		return messages[0], out, nil
	default:
		return messages, out, nil
	}
}

// DecodeBodyToJSON converts a gRPC body into canonical JSON bytes for semantic diff/noise analysis.
func DecodeBodyToJSON(schema *Schema, methodPath string, body []byte) ([]byte, any, []DecodedFrame, error) {
	return DecodeBodyToJSONDirection(schema, methodPath, "response", body)
}

// DecodeBodyToJSONDirection converts a request or response gRPC body into canonical JSON bytes.
func DecodeBodyToJSONDirection(schema *Schema, methodPath, direction string, body []byte) ([]byte, any, []DecodedFrame, error) {
	val, frames, err := DecodeBody(schema, methodPath, direction, body)
	if err != nil && len(frames) == 0 {
		return nil, nil, frames, err
	}
	if val == nil {
		return nil, nil, frames, err
	}
	b, merr := json.Marshal(val)
	if merr != nil {
		return nil, val, frames, merr
	}
	return b, val, frames, err
}

// EncodeBody encodes JSON messages into a gRPC length-prefixed body.
func EncodeBody(schema *Schema, methodPath, direction string, value any) ([]byte, error) {
	if schema == nil {
		return nil, errors.New("no protobuf schema loaded")
	}
	m := schema.MethodForPath(methodPath)
	if m == nil {
		return nil, fmt.Errorf("no gRPC method matches %q", methodPath)
	}
	msg := m.Output
	if strings.EqualFold(direction, "request") || strings.EqualFold(direction, "c2s") {
		msg = m.Input
	}
	var msgs []map[string]any
	switch x := value.(type) {
	case map[string]any:
		msgs = append(msgs, x)
	case []any:
		for _, item := range x {
			m2, ok := asStringMap(item)
			if !ok {
				return nil, fmt.Errorf("expected object in message array, got %T", item)
			}
			msgs = append(msgs, m2)
		}
	default:
		return nil, fmt.Errorf("expected object or array, got %T", value)
	}
	var payloads [][]byte
	for _, m2 := range msgs {
		b, err := EncodeMessage(msg, m2)
		if err != nil {
			return nil, err
		}
		payloads = append(payloads, b)
	}
	return JoinFrames(payloads), nil
}

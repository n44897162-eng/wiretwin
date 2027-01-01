package proxy

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

const MaxWSFramePayload = 64 * 1024 * 1024

var ErrWSFrameTooLarge = errors.New("websocket frame exceeds safety limit")

type WSFrame struct {
	Fin      bool
	RSV1     bool
	RSV2     bool
	RSV3     bool
	Opcode   byte
	Masked   bool
	MaskKey  [4]byte
	Payload  []byte
	Raw      []byte
}

func WSFrameKind(opcode byte) string {
	switch opcode {
	case 0:
		return model.FrameContinuation
	case 1:
		return model.FrameText
	case 2:
		return model.FrameBinary
	case 8:
		return model.FrameClose
	case 9:
		return model.FramePing
	case 10:
		return model.FramePong
	}
	return fmt.Sprintf("opcode_%d", opcode)
}

func WSCloseCode(payload []byte) int {
	if len(payload) >= 2 {
		return int(binary.BigEndian.Uint16(payload[:2]))
	}
	return 1005
}

func ReadWSFrame(r *bufio.Reader, maxPayload int) (*WSFrame, error) {
	if maxPayload <= 0 {
		maxPayload = MaxWSFramePayload
	}
	var hdr [2]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return nil, err
	}
	f := &WSFrame{
		Fin:    hdr[0]&0x80 != 0,
		RSV1:   hdr[0]&0x40 != 0,
		RSV2:   hdr[0]&0x20 != 0,
		RSV3:   hdr[0]&0x10 != 0,
		Opcode: hdr[0] & 0x0F,
		Masked: hdr[1]&0x80 != 0,
	}
	raw := make([]byte, 0, 64)
	raw = append(raw, hdr[:]...)
	length := uint64(hdr[1] & 0x7F)
	switch length {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return nil, err
		}
		raw = append(raw, ext[:]...)
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return nil, err
		}
		raw = append(raw, ext[:]...)
		length = binary.BigEndian.Uint64(ext[:])
		if length&(1<<63) != 0 {
			return nil, errors.New("invalid websocket length high bit")
		}
	}
	if f.Opcode >= 8 && length > 125 {
		return nil, errors.New("invalid websocket control frame length")
	}
	if length > uint64(maxPayload) {
		return nil, ErrWSFrameTooLarge
	}
	if f.Masked {
		if _, err := io.ReadFull(r, f.MaskKey[:]); err != nil {
			return nil, err
		}
		raw = append(raw, f.MaskKey[:]...)
	}
	payloadStart := len(raw)
	raw = append(raw, make([]byte, int(length))...)
	if _, err := io.ReadFull(r, raw[payloadStart:]); err != nil {
		return nil, err
	}
	f.Raw = raw
	f.Payload = make([]byte, int(length))
	copy(f.Payload, raw[payloadStart:])
	if f.Masked {
		for i := range f.Payload {
			f.Payload[i] ^= f.MaskKey[i%4]
		}
	}
	return f, nil
}

func BuildWSFrame(opcode byte, payload []byte, fin, masked bool) []byte {
	var b []byte
	first := opcode & 0x0F
	if fin {
		first |= 0x80
	}
	b = append(b, first)
	maskBit := byte(0)
	if masked {
		maskBit = 0x80
	}
	n := len(payload)
	switch {
	case n <= 125:
		b = append(b, maskBit|byte(n))
	case n <= 65535:
		b = append(b, maskBit|126, byte(n>>8), byte(n))
	default:
		b = append(b, maskBit|127)
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], uint64(n))
		b = append(b, ext[:]...)
	}
	if masked {
		key := [4]byte{0x12, 0x34, 0x56, 0x78}
		b = append(b, key[:]...)
		for i, c := range payload {
			b = append(b, c^key[i%4])
		}
	} else {
		b = append(b, payload...)
	}
	return b
}

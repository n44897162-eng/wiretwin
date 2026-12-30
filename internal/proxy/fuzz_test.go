package proxy

import (
	"bufio"
	"bytes"
	"testing"
)

func FuzzParseSSE(f *testing.F) {
	seeds := [][]byte{
		[]byte("data: hello\n\n"),
		[]byte("event: token\nid: 42\ndata: {\"x\":1}\n\n"),
		[]byte("\xef\xbb\xbfdata: bom\r\n\r\n"),
		[]byte("data: line1\ndata: line2\n\n:comment\n\ndata: [DONE]\n\n"),
		[]byte("data: \xe4\xbd\xa0\xe5\xa5\xbd\n\n"),
		[]byte("retry: 3000\nevent: ping\n\n"),
		[]byte("data: unterminated"),
		[]byte(""),
		[]byte("\n\n\n"),
		[]byte("data:\xff\xfe\x00bad\n\n"),
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 64*1024 {
			data = data[:64*1024]
		}
		evs := ParseSSE(data)
		_ = RecombineSSE(data)
		for _, ev := range evs {
			if ev.Index < 0 {
				t.Fatalf("negative event index: %+v", ev)
			}
		}
		p := NewSSEParser()
		if len(data) > 2 {
			a := len(data) / 3
			b := 2 * len(data) / 3
			_ = p.Feed(data[:a], 100)
			_ = p.Feed(data[a:b], 200)
			_ = p.Feed(data[b:], 300)
		} else {
			_ = p.Feed(data, 100)
		}
		_ = p.Finish(400)
	})
}

func FuzzReadWSFrame(f *testing.F) {
	frames := [][]byte{
		BuildWSFrame(1, []byte("hello"), true, false),
		BuildWSFrame(2, []byte{1, 2, 3, 4}, true, true),
		BuildWSFrame(8, []byte{0x03, 0xe8}, true, false),
		BuildWSFrame(9, []byte("ping"), true, false),
		BuildWSFrame(1, bytes.Repeat([]byte("a"), 200), true, true),
		{0x82, 0x7e, 0x00, 0x03, 1, 2, 3},
		{0x81, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
		{0x82, 0x7f, 0x80, 0, 0, 0, 0, 0, 0, 0},
		{},
	}
	for _, s := range frames {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 64*1024 {
			data = data[:64*1024]
		}
		r := bufio.NewReader(bytes.NewReader(data))
		for i := 0; i < 4; i++ {
			fr, err := ReadWSFrame(r, 64*1024)
			if err != nil {
				break
			}
			if fr == nil {
				break
			}
			if len(fr.Payload) > 64*1024 {
				t.Fatalf("payload exceeds limit: %d", len(fr.Payload))
			}
			if fr.Masked {
				for j, c := range fr.Payload {
					if c^fr.MaskKey[j%4] != fr.Raw[len(fr.Raw)-len(fr.Payload)+j] {
						t.Fatalf("masked payload mismatch")
					}
				}
			}
		}
		_, _ = ReadWSFrame(bufio.NewReader(bytes.NewReader(data)), 16)
		_, _ = ReadWSFrame(bufio.NewReader(bytes.NewReader(data)), 0)
	})
}

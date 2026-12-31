package proxy

import (
	"bytes"
	"strings"
)

type SSEEvent struct {
	Index    int
	Raw      []byte
	Event    string
	Data     string
	ID       string
	Retry    string
	OffsetUs int64
	StartUs  int64
	EndUs    int64
	Comment  bool
}

type SSEParser struct {
	rawBuf    []byte
	lineBuf   []byte
	dataLines []string
	event     string
	id        string
	retry     string
	hasField  bool
	hasData   bool
	startUs   int64
	index     int
	atStart   bool
	pendingCR bool
}

func NewSSEParser() *SSEParser {
	return &SSEParser{atStart: true}
}

func (p *SSEParser) Feed(chunk []byte, nowUs int64) []SSEEvent {
	var out []SSEEvent
	for _, b := range chunk {
		if p.pendingCR {
			p.pendingCR = false
			if b == '\n' {
				p.rawBuf = append(p.rawBuf, b)
				p.endLine(nowUs, &out)
				continue
			}
			p.endLine(nowUs, &out)
		}
		if len(p.rawBuf) == 0 && len(p.lineBuf) == 0 {
			p.startUs = nowUs
		}
		p.rawBuf = append(p.rawBuf, b)
		switch b {
		case '\n':
			p.endLine(nowUs, &out)
		case '\r':
			p.pendingCR = true
		default:
			p.lineBuf = append(p.lineBuf, b)
		}
	}
	return out
}

func (p *SSEParser) endLine(nowUs int64, out *[]SSEEvent) {
	line := p.lineBuf
	p.lineBuf = p.lineBuf[:0]
	if p.atStart {
		line = bytes.TrimPrefix(line, []byte{0xEF, 0xBB, 0xBF})
		p.atStart = false
	}
	if len(line) == 0 {
		if ev, ok := p.finish(nowUs); ok {
			*out = append(*out, ev)
		}
		return
	}
	p.processLine(string(line))
}

func (p *SSEParser) Finish(nowUs int64) []SSEEvent {
	var out []SSEEvent
	if p.pendingCR {
		p.pendingCR = false
		p.endLine(nowUs, &out)
	}
	if len(p.lineBuf) > 0 {
		line := p.lineBuf
		p.lineBuf = nil
		if p.atStart {
			line = bytes.TrimPrefix(line, []byte{0xEF, 0xBB, 0xBF})
			p.atStart = false
		}
		if len(line) > 0 {
			p.processLine(string(line))
		}
	}
	if ev, ok := p.finish(nowUs); ok {
		out = append(out, ev)
	}
	return out
}

func (p *SSEParser) processLine(line string) {
	if strings.HasPrefix(line, ":") {
		return
	}
	field, value, found := strings.Cut(line, ":")
	if !found {
		field, value = line, ""
	} else if strings.HasPrefix(value, " ") {
		value = value[1:]
	}
	switch field {
	case "event":
		p.event = value
		p.hasField = true
	case "data":
		p.dataLines = append(p.dataLines, value)
		p.hasData = true
		p.hasField = true
	case "id":
		if !strings.ContainsRune(value, 0) {
			p.id = value
		}
		p.hasField = true
	case "retry":
		p.retry = value
		p.hasField = true
	}
}

func (p *SSEParser) finish(nowUs int64) (SSEEvent, bool) {
	raw := append([]byte(nil), p.rawBuf...)
	has := p.hasField || p.hasData
	ev := SSEEvent{
		Index:    p.index,
		Raw:      raw,
		Event:    p.event,
		Data:     strings.Join(p.dataLines, "\n"),
		ID:       p.id,
		Retry:    p.retry,
		OffsetUs: nowUs,
		StartUs:  p.startUs,
		EndUs:    nowUs,
		Comment:  !p.hasData && !p.hasField,
	}
	p.rawBuf = p.rawBuf[:0]
	p.lineBuf = p.lineBuf[:0]
	p.dataLines = p.dataLines[:0]
	p.event, p.id, p.retry = "", "", ""
	p.hasField, p.hasData = false, false
	if !has {
		return ev, false
	}
	p.index++
	return ev, true
}

func ParseSSE(data []byte) []SSEEvent {
	p := NewSSEParser()
	evs := p.Feed(data, 0)
	evs = append(evs, p.Finish(0)...)
	return evs
}

func RecombineSSE(data []byte) string {
	var b strings.Builder
	for _, ev := range ParseSSE(data) {
		if ev.Data != "" {
			b.WriteString(ev.Data)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

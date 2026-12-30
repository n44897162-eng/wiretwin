package chaos

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func aggressiveConfig(seed int64) Config {
	return Config{
		Enabled: true, Seed: seed, StatusRate: 0.35, StatusCodes: []int{429, 502, 503, 504},
		UTF8SplitRate: 0.8, JitterMs: 25, LongTailRate: 0.3, LongTailMs: 180,
		TCPCutRate: 0.25, BandwidthKbps: 64, ClockSkewMs: 1500,
	}
}

func TestDeterministicPlanFiveRuns(t *testing.T) {
	cfg := aggressiveConfig(424242)
	frames := [][]byte{
		[]byte("data: {\"choices\":[{\"delta\":{\"content\":\"你好，世界！\"}}]}\n\n"),
		[]byte("data: {\"choices\":[{\"delta\":{\"content\":\"中文多字节边界测试成功。\"}}]}\n\n"),
		[]byte("data: [DONE]\n\n"),
	}
	body := bytes.Join(frames, nil)
	baseline := make([]string, 0, 40)
	for i := uint64(0); i < 40; i++ {
		p := BuildStreamPlan(cfg, i, true, frames, body)
		b, _ := json.Marshal(p)
		baseline = append(baseline, string(b))
	}
	for run := 1; run <= 5; run++ {
		for i := uint64(0); i < 40; i++ {
			p := BuildStreamPlan(cfg, i, true, frames, body)
			b, _ := json.Marshal(p)
			if string(b) != baseline[i] {
				t.Fatalf("run %d request %d plan differs from baseline:\n%s\nvs\n%s", run, i, b, baseline[i])
			}
		}
	}
	// Verify meaningful chaos was actually planned.
	var sawStatus, sawCut, sawMulti, sawLongTail, sawSplit bool
	statuses := map[int]bool{}
	for i := uint64(0); i < 40; i++ {
		p := BuildStreamPlan(cfg, i, true, frames, body)
		if p.StatusCode != 0 {
			sawStatus = true
			statuses[p.StatusCode] = true
		}
		if p.TCPCut {
			sawCut = true
			if p.TCPCutAfterFrames < 1 || p.TCPCutAfterFrames >= len(frames) {
				t.Fatalf("invalid cut frame: %+v", p)
			}
		}
		for _, fp := range p.Frames {
			if fp.LongTail {
				sawLongTail = true
				if fp.DelayMs < cfg.LongTailMs {
					t.Fatalf("long-tail delay too small: %+v", fp)
				}
			}
			if fp.MultiByte {
				sawMulti = true
			}
			if fp.Split {
				sawSplit = true
			}
			// Chunks must be contiguous and reconstruct the frame byte-for-byte.
			var rebuilt []byte
			expectStart := 0
			for ci, ch := range fp.Chunks {
				if ch.Start != expectStart || ch.End <= ch.Start || ch.End > len(frames[fp.Index]) {
					t.Fatalf("non-contiguous chunks: %+v frame len %d", fp.Chunks, len(frames[fp.Index]))
				}
				if ch.UTF8Boundary && ci == len(fp.Chunks)-1 {
					t.Fatalf("last chunk should not be flagged as boundary: %+v", fp.Chunks)
				}
				if fp.Split && ch.UTF8Boundary {
					if !isInsideMultibyte(frames[fp.Index], ch.End) {
						t.Fatalf("UTF8Boundary at %d is not inside a multibyte rune: %q", ch.End, frames[fp.Index])
					}
				}
				rebuilt = append(rebuilt, frames[fp.Index][ch.Start:ch.End]...)
				expectStart = ch.End
			}
			if expectStart != len(frames[fp.Index]) || !bytes.Equal(rebuilt, frames[fp.Index]) {
				t.Fatalf("chunks do not reconstruct frame %d", fp.Index)
			}
		}
	}
	for code := range statuses {
		if !containsInt(cfg.StatusCodes, code) {
			t.Fatalf("unexpected injected status %d", code)
		}
	}
	if !sawStatus || !sawCut || !sawMulti || !sawLongTail || !sawSplit {
		t.Fatalf("expected all chaos modes: status=%v cut=%v multi=%v longtail=%v split=%v", sawStatus, sawCut, sawMulti, sawLongTail, sawSplit)
	}
	// Different seed should change decisions.
	other := BuildStreamPlan(aggressiveConfig(424243), 7, true, frames, body)
	orig := BuildStreamPlan(cfg, 7, true, frames, body)
	if reflect.DeepEqual(other, orig) {
		t.Fatal("different seeds produced identical plans")
	}
}

func isInsideMultibyte(b []byte, idx int) bool {
	if idx <= 0 || idx >= len(b) {
		return false
	}
	// idx is a boundary between bytes; it is inside a rune when the byte at idx is a continuation byte.
	return b[idx]&0xC0 == 0x80
}

func containsInt(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func TestStatusCodesAndFaultSequenceDeterministic(t *testing.T) {
	cfg := aggressiveConfig(99)
	run := func() ([]int, []bool) {
		var codes []int
		var cuts []bool
		for i := uint64(0); i < 200; i++ {
			codes = append(codes, StatusCodeFor(cfg, i))
			p := BuildStreamPlan(cfg, i, false, nil, []byte(strings.Repeat("x", 4096)))
			cuts = append(cuts, p.TCPCut)
		}
		return codes, cuts
	}
	baseCodes, baseCuts := run()
	for r := 0; r < 5; r++ {
		c, cut := run()
		if !reflect.DeepEqual(c, baseCodes) || !reflect.DeepEqual(cut, baseCuts) {
			t.Fatalf("run %d fault sequence not deterministic", r)
		}
	}
	// Disabled chaos should never inject faults.
	disabled := aggressiveConfig(99)
	disabled.Enabled = false
	for i := uint64(0); i < 30; i++ {
		if code := StatusCodeFor(disabled, i); code != 0 {
			t.Fatalf("disabled chaos injected status %d", code)
		}
		p := BuildStreamPlan(disabled, i, true, [][]byte{[]byte("data: x\n\n")}, []byte("data: x\n\n"))
		if p.StatusCode != 0 || p.TCPCut || p.ClockSkewMs != 0 || p.BandwidthKbps != 0 {
			t.Fatalf("disabled chaos plan has faults: %+v", p)
		}
		for _, fp := range p.Frames {
			if fp.Split || fp.LongTail || len(fp.Chunks) != 1 {
				t.Fatalf("disabled chaos split frame: %+v", fp)
			}
		}
	}
	// Zero rates -> zero faults even when enabled.
	zero := DefaultConfig(7)
	for i := uint64(0); i < 20; i++ {
		if code := StatusCodeFor(zero, i); code != 0 {
			t.Fatalf("zero rate injected %d", code)
		}
	}
}

func TestUTF8BoundariesAndBandwidthChunks(t *testing.T) {
	b := []byte("你好，世界！")
	bounds := UTF8InternalBoundaries(b)
	want := []int{1, 2, 4, 5, 7, 8, 10, 11, 13, 14, 16, 17}
	if !reflect.DeepEqual(bounds, want) {
		t.Fatalf("UTF8InternalBoundaries = %v, want %v", bounds, want)
	}
	if got := UTF8InternalBoundaries([]byte("abc")); len(got) != 0 {
		t.Fatalf("ASCII should have no internal boundaries: %v", got)
	}
	if got := UTF8InternalBoundaries([]byte{0xff, 0xfe, 0x80}); len(got) != 0 {
		t.Fatalf("invalid bytes should be skipped: %v", got)
	}
	// Large frame with bandwidth limit is split into <=1024-byte chunks covering the whole frame.
	cfg := aggressiveConfig(5)
	cfg.UTF8SplitRate = 0
	cfg.BandwidthKbps = 128
	big := bytes.Repeat([]byte("a"), 5000)
	plan := BuildStreamPlan(cfg, 1, false, nil, big)
	if len(plan.BodyChunks) < 5 {
		t.Fatalf("expected bandwidth chunking, got %d chunks", len(plan.BodyChunks))
	}
	pos := 0
	for _, ch := range plan.BodyChunks {
		if ch.Start != pos || ch.End-ch.Start > 1024 {
			t.Fatalf("bad bandwidth chunk: %+v (pos=%d)", ch, pos)
		}
		pos = ch.End
	}
	if pos != len(big) {
		t.Fatalf("body chunks cover %d of %d bytes", pos, len(big))
	}
}

func TestRNGDeterministicAndNormalization(t *testing.T) {
	a := NewRNG(12345)
	b := NewRNG(12345)
	for i := 0; i < 100; i++ {
		if a.Uint64() != b.Uint64() {
			t.Fatalf("RNG diverged at %d", i)
		}
	}
	r := NewRNG(1)
	for i := 0; i < 50; i++ {
		f := r.Float64()
		if f < 0 || f >= 1 {
			t.Fatalf("Float64 out of range: %v", f)
		}
		n := r.Intn(7)
		if n < 0 || n >= 7 {
			t.Fatalf("Intn out of range: %v", n)
		}
	}
	if r.Intn(1) != 0 || r.Intn(0) != 0 {
		t.Fatal("Intn for n<=1 must be 0")
	}
	cfg := Config{Seed: 1, StatusRate: 2, UTF8SplitRate: -1, JitterMs: -5, BandwidthKbps: -1, LongTailRate: 1.5, TCPCutRate: -0.2, LongTailMs: -9}
	cfg.Normalize()
	if cfg.StatusRate != 1 || cfg.UTF8SplitRate != 0 || cfg.JitterMs != 0 || cfg.BandwidthKbps != 0 || cfg.LongTailRate != 1 || cfg.TCPCutRate != 0 || cfg.LongTailMs != 0 || len(cfg.StatusCodes) != 4 {
		t.Fatalf("normalize mismatch: %+v", cfg)
	}
}

func TestConfigParseValidateRoundTrip(t *testing.T) {
	yamlText := "enabled: true\nseed: 77\nstatus_rate: 0.25\nstatus_codes:\n  - 429\n  - 503\nutf8_split_rate: 0.5\njitter_ms: 12.5\nlong_tail_rate: 0.1\nlong_tail_ms: 90\ntcp_cut_rate: 0.05\nbandwidth_kbps: 256\nclock_skew_ms: -300\n"
	cfg, err := ParseConfig([]byte(yamlText))
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	if cfg.Seed != 77 || cfg.StatusRate != 0.25 || len(cfg.StatusCodes) != 2 || cfg.UTF8SplitRate != 0.5 || cfg.ClockSkewMs != -300 || cfg.BandwidthKbps != 256 {
		t.Fatalf("parsed config mismatch: %+v", cfg)
	}
	out, err := cfg.YAML()
	if err != nil {
		t.Fatalf("YAML: %v", err)
	}
	cfg2, err := ParseConfig([]byte(out))
	if err != nil {
		t.Fatalf("reparse YAML: %v\n%s", err, out)
	}
	if !reflect.DeepEqual(cfg, cfg2) {
		t.Fatalf("YAML roundtrip mismatch:\n%+v\n%+v", cfg, cfg2)
	}
	var jm map[string]any
	if err := json.Unmarshal([]byte(cfg.JSON()), &jm); err != nil || jm["seed"].(float64) != 77 {
		t.Fatalf("JSON() invalid: %v %s", err, cfg.JSON())
	}
	if def, err := ParseConfig(nil); err != nil || def.Seed != 42 || len(def.StatusCodes) != 4 {
		t.Fatalf("default config mismatch: %+v err=%v", def, err)
	}
	bad := []string{
		"status_rate: 1.5\n",
		"utf8_split_rate: -0.1\n",
		"tcp_cut_rate: 2\n",
		"jitter_ms: -1\n",
		"bandwidth_kbps: -5\n",
		"clock_skew_ms: 999999999\n",
		"status_codes: []\n",
		"status_codes:\n  - 700\n",
		"enabled: [broken\n",
	}
	for _, b := range bad {
		if _, err := ParseConfig([]byte(b)); err == nil {
			t.Errorf("expected validation error for %q", b)
		}
	}
}

func TestConcurrentPlanGenerationRaceFree(t *testing.T) {
	cfg := aggressiveConfig(2026)
	frames := [][]byte{[]byte("data: {\"content\":\"并发混沌\"}\n\n"), []byte("data: [DONE]\n\n")}
	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				p := BuildStreamPlan(cfg, uint64(id*100+i), true, frames, nil)
				if p.Seed != cfg.Seed || len(p.Frames) != len(frames) {
					t.Errorf("unexpected plan: %+v", p)
					return
				}
				_ = StatusCodeFor(cfg, uint64(i))
			}
		}(g)
	}
	wg.Wait()
}

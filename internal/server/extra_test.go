package server

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/model"
)

func TestFrameDetailTruncatesHexOnly(t *testing.T) {
	f := newStudioFixture(t, "Frame Truncate")
	payload := strings.Repeat("0123456789abcdef", 5000)
	frames := []model.Frame{{
		Direction: model.DirS2C, Kind: model.FrameText, OffsetUs: 100,
		DataHash: f.blob(t, []byte(payload)), DataSize: len(payload), Text: payload,
	}}
	ex := f.add(t, http.MethodGet, "/ws/big", 101, "", "", nil, "", model.ProtoWS, frames)
	studio, err := New(f.store, Options{SessionID: f.session.ID, NoReplay: true})
	if err != nil {
		t.Fatalf("New studio: %v", err)
	}
	hs := startStudio(t, studio)
	client := &http.Client{Timeout: 5 * time.Second}
	status, m, _ := doJSONRequest(t, client, "GET", hs.URL+"/api/exchanges/"+strconv.FormatInt(ex.ID, 10), nil)
	if status != http.StatusOK {
		t.Fatalf("exchange detail status=%d", status)
	}
	framesOut, ok := m["frames"].([]any)
	if !ok || len(framesOut) != 1 {
		t.Fatalf("frames payload: %v", m["frames"])
	}
	fr := framesOut[0].(map[string]any)
	if fr["truncated"] != true {
		t.Fatalf("truncated flag missing: %v", fr)
	}
	if got := len(fr["hex"].(string)); got != 64*1024*2 {
		t.Fatalf("hex length=%d want %d", got, 64*1024*2)
	}
	if fr["text"].(string) != payload {
		t.Fatalf("frame text should stay complete (len=%d want %d)", len(fr["text"].(string)), len(payload))
	}
}

func TestCloneDiffResultDeepCopy(t *testing.T) {
	if cloneDiffResult(nil) != nil {
		t.Fatal("cloneDiffResult(nil) should be nil")
	}
	orig := &diff.Result{
		Comparisons: []diff.Comparison{{
			ExchangeID: 1, SamplesDurationA: []float64{1}, SamplesDurationB: []float64{2},
			SamplesTTFTA: []float64{3}, SamplesTTFTB: []float64{4}, NoisePaths: []string{"$.x"},
			Findings: []diff.Finding{{ID: "f1"}},
		}},
		AllFindings:  []diff.Finding{{ID: "a"}},
		Findings:     []diff.Finding{{ID: "b"}},
		Masked:       []diff.Finding{{ID: "c"}},
		Latency:      []diff.LatencyStat{{ID: "l"}},
		NoiseFields:  []model.NoiseField{{Path: "$.x"}},
		NoiseHeaders: []string{"x-request-id"},
		Rules:        []model.NoiseRule{{Path: "$.x"}},
		Notes:        []string{"n"},
	}
	cp := cloneDiffResult(orig)
	if cp == orig {
		t.Fatal("clone should return a new result")
	}
	cp.Comparisons[0].SamplesDurationA[0] = 99
	cp.Comparisons[0].SamplesDurationB[0] = 99
	cp.Comparisons[0].SamplesTTFTA[0] = 99
	cp.Comparisons[0].SamplesTTFTB[0] = 99
	cp.Comparisons[0].NoisePaths[0] = "changed"
	cp.Comparisons[0].Findings[0].ID = "changed"
	cp.AllFindings[0].ID = "changed"
	cp.Findings[0].ID = "changed"
	cp.Masked[0].ID = "changed"
	cp.Latency[0].ID = "changed"
	cp.NoiseFields[0].Path = "changed"
	cp.NoiseHeaders[0] = "changed"
	cp.Rules[0].Path = "changed"
	cp.Notes[0] = "changed"
	if orig.Comparisons[0].SamplesDurationA[0] != 1 || orig.Comparisons[0].SamplesDurationB[0] != 2 ||
		orig.Comparisons[0].SamplesTTFTA[0] != 3 || orig.Comparisons[0].SamplesTTFTB[0] != 4 ||
		orig.Comparisons[0].NoisePaths[0] != "$.x" || orig.Comparisons[0].Findings[0].ID != "f1" ||
		orig.AllFindings[0].ID != "a" || orig.Findings[0].ID != "b" || orig.Masked[0].ID != "c" ||
		orig.Latency[0].ID != "l" || orig.NoiseFields[0].Path != "$.x" || orig.NoiseHeaders[0] != "x-request-id" ||
		orig.Rules[0].Path != "$.x" || orig.Notes[0] != "n" {
		t.Fatalf("original result was mutated through clone: %+v", orig)
	}
}

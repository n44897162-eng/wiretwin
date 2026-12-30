package diff

import "testing"

func FuzzCompareJSONValues(f *testing.F) {
	seeds := [][2]string{
		{`{"id":"a","price":12.5}`, `{"id":"a","price":"12.5"}`},
		{`{"id":"a","shipping":{"zip":"10001"}}`, `{"id":"a","shipping":{}}`},
		{`{"items":[{"id":"a","v":1},{"id":"b","v":2}]}`, `{"items":[{"id":"b","v":2},{"id":"a","v":1}]}`},
		{`[1,2,3]`, `[3,2,1]`},
		{`{"nested":{"a":[1,{"b":true}]}}`, `{"nested":{"a":[1,{"b":false}]}}`},
		{`{"a":null}`, `{"a":0}`},
		{`{"a":1e10}`, `{"a":10000000000}`},
		{`{"a":1.0000000001}`, `{"a":1.0}`},
		{`not json`, `{"a":1}`},
		{`{"a":1}`, `not json`},
		{`{}`, `{}`},
		{`[]`, `[]`},
		{`{"x":"你好，世界"}`, `{"x":"你好世界"}`},
	}
	for _, s := range seeds {
		f.Add([]byte(s[0]), []byte(s[1]))
	}
	f.Fuzz(func(t *testing.T, a, b []byte) {
		if len(a) > 16*1024 {
			a = a[:16*1024]
		}
		if len(b) > 16*1024 {
			b = b[:16*1024]
		}
		va, okA := DecodeJSONUseNumber(a)
		vb, okB := DecodeJSONUseNumber(b)
		if okA && okB {
			fs := CompareJSONValues(va, vb, "$", nil, 1e-9, findingContext{})
			if len(fs) > 260 {
				t.Fatalf("unbounded findings: %d", len(fs))
			}
			same := CompareJSONValues(va, va, "$", nil, 1e-9, findingContext{})
			if len(same) != 0 {
				t.Fatalf("self comparison produced %d findings: %+v", len(same), same)
			}
			rev := CompareJSONValues(vb, va, "$", nil, 1e-9, findingContext{})
			_ = rev
		}
		if okA {
			_ = CompareJSONValues(va, nil, "$", nil, 1e-9, findingContext{})
		}
		if okB {
			_ = CompareJSONValues(nil, vb, "$", nil, 1e-9, findingContext{})
		}
	})
}

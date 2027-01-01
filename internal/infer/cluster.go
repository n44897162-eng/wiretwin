package infer

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

type URLSample struct {
	Method      string
	Path        string
	Protocol    string
	GraphQLOp   string
	GraphQLHash string
}

type ClusterResult struct {
	Key         string
	Method      string
	Template    string
	Protocol    string
	GraphQLOp   string
	GraphQLHash string
}

type trieNode struct {
	children map[string]*trieNode
	count    int
	total    int
}

func newTrieNode() *trieNode { return &trieNode{children: map[string]*trieNode{}} }

var (
	reVersionSeg = regexp.MustCompile(`^[vV]\d+(?:\.\d+)?$`)
	reUUID       = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	reULID       = regexp.MustCompile(`^[0-9A-HJKMNP-TV-Z]{26}$`)
	reDateSeg    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}(?:T.*)?$`)
	reHexHash    = regexp.MustCompile(`(?i)^[0-9a-f]{8,64}$`)
	rePrefixedID = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]{1,11}[_-](?:[0-9a-fA-F]{4,}|\d+)$`)
	reBase64ish  = regexp.MustCompile(`^[A-Za-z0-9_\-=]{16,}$`)
)

func IsVersionSegment(seg string) bool { return reVersionSeg.MatchString(seg) }

func SegmentKind(seg string) string {
	if seg == "" {
		return "empty"
	}
	if IsVersionSegment(seg) {
		return "version"
	}
	if isAllDigits(seg) {
		return "integer"
	}
	if reUUID.MatchString(seg) {
		return "uuid"
	}
	if reULID.MatchString(seg) {
		return "ulid"
	}
	if reDateSeg.MatchString(seg) {
		return "date"
	}
	if reHexHash.MatchString(seg) {
		return "hex"
	}
	if rePrefixedID.MatchString(seg) {
		return "prefixed_id"
	}
	if len(seg) >= 16 && reBase64ish.MatchString(seg) && hasLetter(seg) && hasDigit(seg) {
		return "base64"
	}
	return "literal"
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func hasLetter(s string) bool {
	for i := 0; i < len(s); i++ {
		if (s[i] >= 'a' && s[i] <= 'z') || (s[i] >= 'A' && s[i] <= 'Z') {
			return true
		}
	}
	return false
}

func hasDigit(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			return true
		}
	}
	return false
}

func SegmentIsDynamic(seg string) bool {
	k := SegmentKind(seg)
	switch k {
	case "integer", "uuid", "ulid", "date", "hex", "prefixed_id", "base64":
		return true
	}
	return false
}

func splitPath(p string) []string {
	p = strings.TrimSpace(p)
	if p == "" {
		return nil
	}
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i]
	}
	parts := strings.Split(p, "/")
	out := make([]string, 0, len(parts))
	for _, s := range parts {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func ClusterSamples(samples []URLSample) []ClusterResult {
	root := newTrieNode()
	paths := make([][]string, len(samples))
	for i, s := range samples {
		if s.GraphQLHash != "" {
			continue
		}
		segs := splitPath(s.Path)
		paths[i] = segs
		n := root
		n.total++
		for _, seg := range segs {
			child := n.children[seg]
			if child == nil {
				child = newTrieNode()
				n.children[seg] = child
			}
			child.count++
			child.total++
			n = child
		}
	}
	out := make([]ClusterResult, len(samples))
	for i, s := range samples {
		method := strings.ToUpper(strings.TrimSpace(s.Method))
		if method == "" {
			method = "GET"
		}
		if s.GraphQLHash != "" {
			label := GraphQLLabel(GraphQLInfo{OperationName: s.GraphQLOp, Hash: s.GraphQLHash})
			proto := s.Protocol
			if proto == "" || proto == model.ProtoHTTP {
				proto = model.ProtoGraphQL
			}
			out[i] = ClusterResult{
				Key: method + " " + label, Method: method, Template: label, Protocol: proto,
				GraphQLOp: s.GraphQLOp, GraphQLHash: s.GraphQLHash,
			}
			continue
		}
		segs := paths[i]
		var b strings.Builder
		if len(segs) == 0 {
			b.WriteString("/")
		}
		n := root
		paramIdx := 0
		for _, seg := range segs {
			child := n.children[seg]
			dynamic := false
			if child != nil {
				if IsVersionSegment(seg) {
					dynamic = false
				} else if SegmentIsDynamic(seg) {
					dynamic = true
				} else if len(n.children) > 6 && (child.count == 1 || float64(child.count)/float64(maxInt(n.total, 1)) < 0.15) {
					dynamic = true
				}
			}
			b.WriteByte('/')
			if dynamic {
				paramIdx++
				b.WriteString(fmt.Sprintf("{id_%d}", paramIdx))
			} else {
				b.WriteString(seg)
			}
			n = child
		}
		tmpl := b.String()
		proto := s.Protocol
		if proto == "" {
			proto = model.ProtoHTTP
		}
		out[i] = ClusterResult{Key: method + " " + tmpl, Method: method, Template: tmpl, Protocol: proto}
	}
	return out
}

func ClusterPaths(paths []string) []string {
	samples := make([]URLSample, len(paths))
	for i, p := range paths {
		samples[i] = URLSample{Method: "GET", Path: p}
	}
	res := ClusterSamples(samples)
	out := make([]string, len(paths))
	for i := range res {
		out[i] = res[i].Template
	}
	return out
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

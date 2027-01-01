package replay

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

type mockFile struct {
	Mocks []model.MockRule `yaml:"mocks"`
}

type mockYAML struct {
	ID         string            `yaml:"id,omitempty"`
	SessionID  string            `yaml:"session_id,omitempty"`
	Method     string            `yaml:"method"`
	Path       string            `yaml:"path"`
	Status     int               `yaml:"status,omitempty"`
	Headers    map[string]string `yaml:"headers,omitempty"`
	Body       string            `yaml:"body,omitempty"`
	BodyBase64 string            `yaml:"body_base64,omitempty"`
	DelayMs    int               `yaml:"delay_ms,omitempty"`
	Enabled    *bool             `yaml:"enabled,omitempty"`
	UpdatedAt  int64             `yaml:"updated_at,omitempty"`
}

func (m *mockFile) UnmarshalYAML(value *yaml.Node) error {
	var raw []mockYAML
	if value.Kind == yaml.SequenceNode {
		if err := value.Decode(&raw); err != nil {
			return err
		}
	} else {
		var wrapper struct {
			Mocks []mockYAML `yaml:"mocks"`
		}
		if err := value.Decode(&wrapper); err != nil {
			return err
		}
		raw = wrapper.Mocks
	}
	for _, r := range raw {
		enabled := true
		if r.Enabled != nil {
			enabled = *r.Enabled
		}
		m.Mocks = append(m.Mocks, model.MockRule{
			ID: r.ID, SessionID: r.SessionID, Method: r.Method, Path: r.Path, Status: r.Status,
			Headers: r.Headers, Body: r.Body, BodyBase64: r.BodyBase64, DelayMs: r.DelayMs,
			Enabled: enabled, UpdatedAt: r.UpdatedAt,
		})
	}
	return nil
}

func NormalizeMocks(mocks []model.MockRule) ([]model.MockRule, error) {
	out := make([]model.MockRule, 0, len(mocks))
	seen := map[string]bool{}
	for i, r := range mocks {
		r.ID = strings.TrimSpace(r.ID)
		r.Method = strings.ToUpper(strings.TrimSpace(r.Method))
		r.Path = strings.TrimSpace(r.Path)
		if r.Method == "" {
			r.Method = "*"
		}
		if r.Path == "" {
			return nil, fmt.Errorf("mock #%d: path is required", i+1)
		}
		if r.Status == 0 {
			r.Status = 200
		}
		if r.Status < 100 || r.Status > 599 {
			return nil, fmt.Errorf("mock #%d (%s %s): status %d out of range", i+1, r.Method, r.Path, r.Status)
		}
		if r.DelayMs < 0 || r.DelayMs > 60000 {
			return nil, fmt.Errorf("mock #%d (%s %s): delay_ms out of range", i+1, r.Method, r.Path)
		}
		if r.BodyBase64 != "" {
			if _, err := base64.StdEncoding.DecodeString(r.BodyBase64); err != nil {
				return nil, fmt.Errorf("mock #%d (%s %s): invalid body_base64: %v", i+1, r.Method, r.Path, err)
			}
		}
		for k, v := range r.Headers {
			if !validMockHeaderName(k) {
				return nil, fmt.Errorf("mock #%d (%s %s): invalid header name %q", i+1, r.Method, r.Path, k)
			}
			if !validMockHeaderValue(v) {
				return nil, fmt.Errorf("mock #%d (%s %s): invalid value for header %q", i+1, r.Method, r.Path, k)
			}
		}
		if r.ID == "" {
			r.ID = fmt.Sprintf("mock-%d", i+1)
		}
		base := r.ID
		for n := 2; seen[r.ID]; n++ {
			r.ID = fmt.Sprintf("%s-%d", base, n)
		}
		seen[r.ID] = true
		if r.Headers == nil {
			r.Headers = map[string]string{}
		}
		if r.UpdatedAt == 0 {
			r.UpdatedAt = time.Now().UnixMilli()
		}
		out = append(out, r)
	}
	return out, nil
}

func validMockHeaderName(name string) bool {
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			continue
		}
		switch c {
		case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
			continue
		}
		return false
	}
	return true
}

func validMockHeaderValue(value string) bool {
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c == 0x7f || (c < 0x20 && c != '\t') {
			return false
		}
	}
	return true
}

func ParseMocks(data []byte) ([]model.MockRule, error) {
	if len(strings.TrimSpace(string(data))) == 0 {
		return []model.MockRule{}, nil
	}
	var mf mockFile
	if err := yaml.Unmarshal(data, &mf); err != nil {
		return nil, fmt.Errorf("parse mocks yaml: %w", err)
	}
	return NormalizeMocks(mf.Mocks)
}

func LoadMocks(path string) ([]model.MockRule, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseMocks(b)
}

func MocksYAML(mocks []model.MockRule) ([]byte, error) {
	normalized, err := NormalizeMocks(mocks)
	if err != nil {
		return nil, err
	}
	return yaml.Marshal(mockFile{Mocks: normalized})
}

func SaveMocks(path string, mocks []model.MockRule) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("mock file path is empty")
	}
	normalized, err := NormalizeMocks(mocks)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := yaml.Marshal(mockFile{Mocks: normalized})
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// MockPath resolves the explicit mock file or the session sidecar path.
func MockPath(explicit, sessionPath string) string {
	if strings.TrimSpace(explicit) != "" {
		return explicit
	}
	if strings.TrimSpace(sessionPath) == "" {
		return ""
	}
	dir := filepath.Dir(sessionPath)
	return filepath.Join(dir, ".wiretwin-mocks.yaml")
}

// DiscoverMocks loads mocks from an explicit file, session sidecar, or cwd sidecar.
func DiscoverMocks(explicit, sessionPath string) ([]model.MockRule, string, error) {
	candidates := []string{}
	if strings.TrimSpace(explicit) != "" {
		candidates = append(candidates, explicit)
	} else {
		if p := MockPath("", sessionPath); p != "" {
			candidates = append(candidates, p)
		}
		candidates = append(candidates, ".wiretwin-mocks.yaml", ".wiretwin-mocks.yml")
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		st, err := os.Stat(c)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, c, err
		}
		if st.IsDir() {
			continue
		}
		mocks, err := LoadMocks(c)
		if err != nil {
			return nil, c, err
		}
		return mocks, c, nil
	}
	return []model.MockRule{}, MockPath(explicit, sessionPath), nil
}

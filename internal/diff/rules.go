package diff

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

type RulesFile struct {
	Rules []model.NoiseRule `yaml:"rules"`
}

func (r *RulesFile) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.SequenceNode {
		return value.Decode(&r.Rules)
	}
	type plain RulesFile
	var p plain
	if err := value.Decode(&p); err != nil {
		return err
	}
	r.Rules = p.Rules
	return nil
}

func ParseRules(data []byte) ([]model.NoiseRule, error) {
	if len(strings.TrimSpace(string(data))) == 0 {
		return nil, nil
	}
	var rf RulesFile
	if err := yaml.Unmarshal(data, &rf); err != nil {
		return nil, fmt.Errorf("parse rules yaml: %w", err)
	}
	for i := range rf.Rules {
		rf.Rules[i].Path = strings.TrimSpace(rf.Rules[i].Path)
		rf.Rules[i].Action = strings.ToLower(strings.TrimSpace(rf.Rules[i].Action))
		if rf.Rules[i].Action == "volatile" || rf.Rules[i].Action == "mask" {
			rf.Rules[i].Action = model.RuleIgnore
		}
		if rf.Rules[i].Path == "" {
			return nil, fmt.Errorf("rule #%d: path is required", i+1)
		}
		if rf.Rules[i].Action != model.RuleIgnore && rf.Rules[i].Action != model.RuleStrong {
			return nil, fmt.Errorf("rule #%d (%s): action must be ignore or strong, got %q", i+1, rf.Rules[i].Path, rf.Rules[i].Action)
		}
		if rf.Rules[i].Source == "" {
			rf.Rules[i].Source = "rules-file"
		}
	}
	return rf.Rules, nil
}

func LoadRules(path string) ([]model.NoiseRule, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseRules(b)
}

// DiscoverRules loads explicit rules if provided; otherwise it looks for .wiretwin-rules.yaml
// in the current directory and next to the session file.
func DiscoverRules(explicit, sessionPath string) ([]model.NoiseRule, error) {
	if explicit != "" {
		return LoadRules(explicit)
	}
	candidates := []string{".wiretwin-rules.yaml", ".wiretwin-rules.yml"}
	if sessionPath != "" {
		dir := filepath.Dir(sessionPath)
		candidates = append(candidates, filepath.Join(dir, ".wiretwin-rules.yaml"), filepath.Join(dir, ".wiretwin-rules.yml"))
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return LoadRules(c)
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	return nil, nil
}

func RulesToYAML(rules []model.NoiseRule) (string, error) {
	rf := RulesFile{Rules: rules}
	if rf.Rules == nil {
		rf.Rules = []model.NoiseRule{}
	}
	b, err := yaml.Marshal(rf)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

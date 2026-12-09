package config

import (
	"reflect"
	"testing"

	"github.com/loeffel-io/ls-lint/v2/internal/rule"
)

func TestGetIndexKeepsConfiguredRuleNames(t *testing.T) {
	config := NewConfig(Ls{
		".js": "kebab-case | snake_case | camelCase | exists:1",
	}, nil)

	index, err := config.GetIndex(config.GetLs())
	if err != nil {
		t.Fatalf("GetIndex failed: %s", err)
	}

	rules := index[""][".js"]
	if len(rules) != 4 {
		t.Fatalf("expected 4 rules, got %d", len(rules))
	}

	expected := []struct {
		name    string
		message string
	}{
		{"kebabcase", "kebab-case"},
		{"snakecase", "snake_case"},
		{"camelcase", "camelCase"},
		{"exists", "exists:1 (found 0)"},
	}
	for i, want := range expected {
		if name := rules[i].GetName(); name != want.name {
			t.Errorf("rule %d: expected name %q, got %q", i, want.name, name)
		}
		if message := rules[i].GetErrorMessage(); message != want.message {
			t.Errorf("rule %d: expected message %q, got %q", i, want.message, message)
		}
	}
}

func TestGetConfig(t *testing.T) {
	config := new(Config)
	indexMock := map[string]map[string][]rule.Rule{
		".": {
			".dir": []rule.Rule{rule.RulesIndex["lowercase"]},
		},
		"./src": {
			".dir": []rule.Rule{rule.RulesIndex["camelcase"]},
		},
	}
	indexMockEmpty := make(RuleIndex)

	tests := []*struct {
		config   *Config
		index    RuleIndex
		path     string
		expected map[string][]rule.Rule
	}{
		{
			config: config,
			index:  indexMock,
			path:   "./src/test/Test.js",
			expected: map[string][]rule.Rule{
				".dir": {rule.RulesIndex["camelcase"]},
			},
		},
		{
			config: config,
			index:  indexMock,
			path:   "./images/path.png",
			expected: map[string][]rule.Rule{
				".dir": {rule.RulesIndex["lowercase"]},
			},
		},
		{
			config:   config,
			index:    indexMockEmpty,
			path:     "./images/path.png",
			expected: nil,
		},
	}

	i := 0
	for _, test := range tests {
		_, res := test.config.GetConfig(test.index, test.path)

		if !reflect.DeepEqual(res, test.expected) {
			t.Errorf("Test %d failed with unmatched return value - %+v", i, res)
			return
		}

		i++
	}
}

func TestShouldIgnore(t *testing.T) {
	tests := []struct {
		lslintConfig *Config
		ignoreIndex  map[string]bool
		path         string
		expected     bool
	}{
		{
			lslintConfig: NewConfig(nil, nil),
			ignoreIndex: map[string]bool{
				".git": true,
			},
			path:     ".git",
			expected: true,
		},
		{
			lslintConfig: NewConfig(nil, nil),
			ignoreIndex: map[string]bool{
				"src": true,
			},
			path:     "src/test/test.js",
			expected: true,
		},
	}

	i := 0
	for _, test := range tests {
		res := test.lslintConfig.ShouldIgnore(test.ignoreIndex, test.path)

		if res != test.expected {
			t.Errorf("Test %d failed with unmatched return value - %+v", i, res)
			return
		}

		i++
	}
}

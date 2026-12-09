package glob

import (
	"testing"
	"testing/fstest"

	"github.com/loeffel-io/ls-lint/v2/internal/config"
	"github.com/loeffel-io/ls-lint/v2/internal/rule"
)

func TestIndexKeepsConfiguredRuleNames(t *testing.T) {
	filesystem := fstest.MapFS{
		"apps/web/MooCow.js":      {},
		"packages/api/moo_cow.js": {},
	}
	index := config.RuleIndex{
		"{apps,packages}/*": {".*": []rule.Rule{named("kebabcase", "kebab-case")}},
	}

	if err := Index(filesystem, index, false); err != nil {
		t.Fatalf("Index failed: %s", err)
	}

	for _, dir := range []string{"apps/web", "packages/api"} {
		if _, exists := index[dir]; !exists {
			t.Fatalf("expected rules for %s", dir)
		}

		message := index[dir][".*"][0].GetErrorMessage()
		if message != "kebab-case" {
			t.Errorf("%s: expected message %q, got %q", dir, "kebab-case", message)
		}
	}
}

func named(name, message string) rule.Rule {
	config := config.NewConfig(config.Ls{".*": message}, nil)
	index, err := config.GetIndex(config.GetLs())
	if err != nil {
		panic(err)
	}

	return index[""][".*"][0]
}

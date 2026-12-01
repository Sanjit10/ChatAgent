package server_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

const modulePrefix = "github.com/Sanjit10/ChatAgent/server/"

type boundaryRule struct {
	pkgPrefix string
	exactOnly bool
	forbidden []string
}

func TestServiceArchitecturalBoundaries(t *testing.T) {
	rules := []boundaryRule{
		{
			pkgPrefix: "internal/services/chatapi",
			forbidden: []string{
				modulePrefix + "internal/services/gateway",
				modulePrefix + "internal/services/delivery",
			},
		},
		{
			pkgPrefix: "internal/services/gateway",
			forbidden: []string{
				modulePrefix + "internal/services/chatapi",
				modulePrefix + "internal/services/delivery",
				"database/sql",
				"github.com/lib/pq",
				modulePrefix + "internal/shared/store",
			},
		},
		{
			pkgPrefix: "internal/services/gateway",
			exactOnly: true,
			forbidden: []string{
				"net/http",
				"github.com/rabbitmq/amqp091-go",
			},
		},
		{
			pkgPrefix: "internal/services/delivery",
			forbidden: []string{
				modulePrefix + "internal/services/chatapi",
				modulePrefix + "internal/services/gateway",
				"net/http",
				"github.com/gorilla/websocket",
			},
		},
		{
			pkgPrefix: "internal/services/delivery",
			exactOnly: true,
			forbidden: []string{
				"github.com/rabbitmq/amqp091-go",
			},
		},
		{
			pkgPrefix: "internal/services/delivery/broker",
			forbidden: []string{
				"database/sql",
				"github.com/lib/pq",
			},
		},
		{
			pkgPrefix: "internal/shared",
			forbidden: []string{
				modulePrefix + "internal/services/",
			},
		},
	}

	fset := token.NewFileSet()
	err := filepath.WalkDir("internal", func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		pkgDir := filepath.ToSlash(filepath.Dir(path))
		parsed, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}

		for _, rule := range rules {
			if rule.exactOnly {
				if pkgDir != rule.pkgPrefix {
					continue
				}
			} else if pkgDir != rule.pkgPrefix && !strings.HasPrefix(pkgDir, rule.pkgPrefix+"/") {
				continue
			}

			for _, spec := range parsed.Imports {
				imp := strings.Trim(spec.Path.Value, `"`)
				for _, banned := range rule.forbidden {
					if imp == banned || strings.HasPrefix(imp, banned+"/") || (strings.HasSuffix(banned, "/") && strings.HasPrefix(imp, banned)) {
						t.Errorf("%s imports forbidden package %q (rule: %s)", filepath.ToSlash(path), imp, rule.pkgPrefix)
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

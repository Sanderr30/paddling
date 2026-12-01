package app_test

import (
	"os/exec"
	"strings"
	"testing"
)

// Inspect production dependencies, including those introduced through helpers.
// Controller and use-case tests remain free to build their own fixtures.
func TestLayerDependencies(t *testing.T) {
	command := exec.CommandContext(t.Context(), "go", "list", "-f",
		"{{.Module.Path}} {{.ImportPath}} {{join .Deps \" \"}}",
		"../controller/...", "../usecase/...", "../entity", "../validation")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("list package dependencies: %v\n%s", err, output)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			t.Fatalf("unexpected go list output: %q", line)
		}
		internal := fields[0] + "/internal/"
		pkg := strings.TrimPrefix(fields[1], internal)
		forbidden := []string{
			internal + "app", internal + "config", internal + "repository", internal + "adapter",
			"github.com/jackc/pgx", "github.com/golang-jwt/jwt", "golang.org/x/crypto/bcrypt",
		}
		if !strings.HasPrefix(pkg, "controller/") {
			forbidden = append(forbidden, "net/http", internal+"httpapi", internal+"controller")
		}
		if pkg == "entity" || pkg == "validation" {
			forbidden = append(forbidden, internal+"usecase")
		}
		for _, dep := range fields[2:] {
			// Value types such as UUID implement database/sql/driver interfaces.
			if dep == "database/sql" {
				t.Errorf("%s depends on %s", pkg, dep)
			}
			for _, boundary := range forbidden {
				if dep == boundary || strings.HasPrefix(dep, boundary+"/") {
					t.Errorf("%s depends on %s", pkg, dep)
					break
				}
			}
		}
	}
}

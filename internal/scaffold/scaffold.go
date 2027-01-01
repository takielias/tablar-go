// Package scaffold writes the sign-in handlers of an app.
package scaffold

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/console"
)

// Each stub is a file of the app, for an app whose module is named "app".
//
//go:embed stubs
var stubs embed.FS

const (
	handlers = "handlers/signin"
	routes   = "routes"
)

// files holds the stub of each file, by its place in the app.
var files = map[string]string{
	handlers + "/login.go": "login.go.stub",
	routes + "/auth.go":    "routes.go.stub",
}

// Auth is the command tablar:auth.
type Auth struct{}

func (*Auth) Name() string        { return "tablar:auth" }
func (*Auth) Description() string { return "Add the handlers and routes of the sign-in pages" }

// Run writes all of the files or, when something is in the way, none.
func (*Auth) Run(ctx context.Context, c *console.Console) error {
	app, err := read(config.From(ctx).App.BasePath)
	if err != nil {
		return err
	}
	if len(app.inTheWay) > 0 && len(app.missing) > 0 {
		return fmt.Errorf("nothing was written, because these are in the way:\n\n  %s\n\n"+
			"Move them to another place and run the command again. It would write:\n\n  %s",
			strings.Join(app.inTheWay, "\n  "), strings.Join(app.missing, "\n  "))
	}
	for _, name := range app.missing {
		if err := app.write(name); err != nil {
			return err
		}
		c.Success("Created " + name)
	}
	for _, name := range app.inTheWay {
		c.Info("Kept your " + name)
	}
	if len(app.missing) == 0 {
		c.Info("The sign-in pages are already there. Nothing was written.")
	}
	if !app.callsAuth {
		c.Note("Add this line to the function Web in routes/web.go, above route.Fallback:", "\n\tAuth(route)\n")
	}

	return nil
}

// app is what the command has to know about the app.
type app struct {
	root, module string

	// missing are the files to write. inTheWay are those with another content, and
	// what would clash with the files.
	missing, inTheWay []string

	// callsAuth tells whether the app uses the routes.
	callsAuth bool
}

func read(root string) (*app, error) {
	a := &app{root: root}
	mod, err := os.ReadFile(a.path("go.mod"))
	if err != nil {
		return nil, fmt.Errorf("run this in the folder of the app: %w", err)
	}
	module := regexp.MustCompile(`(?m)^module\s+"?([^\s"]+)`).FindSubmatch(mod)
	if module == nil {
		return nil, errors.New("go.mod has no module line")
	}
	a.module = string(module[1])

	models, err := a.parse("models")
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(models, func(file goFile) bool { return file.declares("User") }) {
		return nil, errors.New("the sign-in pages need the type User in the folder models, as in a new Laravel app")
	}
	for name := range files {
		if err := a.check(name); err != nil {
			return nil, err
		}
	}

	others, err := a.parse(handlers)
	if err != nil {
		return nil, err
	}
	for _, other := range others {
		if files[other.name] == "" {
			a.inTheWay = append(a.inTheWay, other.name)
		}
	}
	routeFiles, err := a.parse(routes)
	if err != nil {
		return nil, err
	}
	for _, file := range routeFiles {
		if files[file.name] == "" && file.declares("Auth") {
			a.inTheWay = append(a.inTheWay, file.name+", which has an Auth of its own")
		}
		a.callsAuth = a.callsAuth || callsAuth(file)
	}
	slices.Sort(a.missing)
	slices.Sort(a.inTheWay)

	return a, nil
}

// check compares a file of the app with the stub.
func (a *app) check(name string) error {
	want, err := a.content(name)
	if err != nil {
		return err
	}
	switch got, err := os.ReadFile(a.path(name)); {
	case errors.Is(err, fs.ErrNotExist):
		a.missing = append(a.missing, name)
	case err != nil:
		return err
	case !bytes.Equal(bytes.ReplaceAll(got, []byte("\r\n"), []byte("\n")), want):
		a.inTheWay = append(a.inTheWay, name)
	}

	return nil
}

func (a *app) content(name string) ([]byte, error) {
	stub, err := stubs.ReadFile("stubs/" + files[name])

	return bytes.ReplaceAll(stub, []byte(`"app/`), []byte(`"`+a.module+`/`)), err
}

// write creates a file, and fails when there is one.
func (a *app) write(name string) error {
	content, err := a.content(name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(a.path(name)), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(a.path(name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	if err = errors.Join(err, file.Close()); err != nil {
		// Only this run can have made the file. Without this, the next run would take
		// the half of it for a file of the app.
		err = errors.Join(err, os.Remove(file.Name()))
	}

	return err
}

func (a *app) path(name string) string {
	return filepath.Join(a.root, filepath.FromSlash(name))
}

type goFile struct {
	name   string
	syntax *ast.File
}

// parse reads the Go files in a folder of the app, except the tests. There may
// be no such folder.
func (a *app) parse(folder string) ([]goFile, error) {
	paths, err := filepath.Glob(a.path(folder + "/*.go"))
	if err != nil {
		return nil, err
	}
	var parsed []goFile
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		syntax, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return nil, err
		}
		parsed = append(parsed, goFile{folder + "/" + filepath.Base(path), syntax})
	}

	return parsed, nil
}

// declares reports whether the file has a function or type with that name.
func (f goFile) declares(name string) bool {
	return slices.ContainsFunc(f.syntax.Decls, func(declaration ast.Decl) bool {
		switch declaration := declaration.(type) {
		case *ast.FuncDecl:
			return declaration.Recv == nil && declaration.Name.Name == name
		case *ast.GenDecl:
			return slices.ContainsFunc(declaration.Specs, func(spec ast.Spec) bool {
				declared, ok := spec.(*ast.TypeSpec)

				return ok && declared.Name.Name == name
			})
		}

		return false
	})
}

func callsAuth(file goFile) bool {
	found := false
	ast.Inspect(file.syntax, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			name, ok := call.Fun.(*ast.Ident)
			found = found || ok && name.Name == "Auth"
		}

		return !found
	})

	return found
}

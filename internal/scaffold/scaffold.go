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
	models   = "models"
)

// files holds the stub of each file, by its place in the app.
var files = map[string]string{
	handlers + "/login.go":    "login.go.stub",
	handlers + "/register.go": "register.go.stub",
	handlers + "/password.go": "password.go.stub",
	handlers + "/verify.go":   "verify.go.stub",
	routes + "/auth.go":       "routes.go.stub",
}

// userFile holds the methods that the type User of the app doesn't have yet.
const userFile = models + "/user_mail.go"

var userMethods = []struct{ name, code string }{
	{"MailAddress", `// MailAddress is where the user gets email.
func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}
`},
	{"HasVerifiedEmail", `// HasVerifiedEmail reports whether the user opened the link in our email.
func (u User) HasVerifiedEmail() bool {
	return u.EmailVerifiedAt != nil
}
`},
	{"EmailForVerification", `// EmailForVerification is the address that a link verifies.
func (u User) EmailForVerification() string {
	return u.Email
}
`},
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

	// files holds the content of each file.
	files map[string][]byte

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

	if err := a.prepare(); err != nil {
		return nil, err
	}
	for name, content := range a.files {
		if err := a.check(name, content); err != nil {
			return nil, err
		}
	}

	others, err := a.parse(handlers)
	if err != nil {
		return nil, err
	}
	for _, other := range others {
		if a.files[other.name] == nil {
			a.inTheWay = append(a.inTheWay, other.name)
		}
	}
	routeFiles, err := a.parse(routes)
	if err != nil {
		return nil, err
	}
	for _, file := range routeFiles {
		if a.files[file.name] == nil && file.declares("Auth") {
			a.inTheWay = append(a.inTheWay, file.name+", which has an Auth of its own")
		}
		a.callsAuth = a.callsAuth || callsAuth(file)
	}
	slices.Sort(a.missing)
	slices.Sort(a.inTheWay)

	return a, nil
}

// prepare fills the files.
func (a *app) prepare() error {
	a.files = map[string][]byte{}
	for name, stub := range files {
		content, err := stubs.ReadFile("stubs/" + stub)
		if err != nil {
			return err
		}
		a.files[name] = bytes.ReplaceAll(content, []byte(`"app/`), []byte(`"`+a.module+`/`))
	}

	parsed, err := a.parse(models)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(parsed, func(file goFile) bool { return file.declares("User") }) {
		return errors.New("the sign-in pages need the type User in the folder models, as in a new Laravel app")
	}
	for _, field := range []string{"Name", "Email", "EmailVerifiedAt", "Password"} {
		if !slices.ContainsFunc(parsed, func(file goFile) bool { return file.userHolds(field) }) {
			return fmt.Errorf("the sign-in pages need the field %s in the type User, as in a new Laravel app", field)
		}
	}
	var missing []string
	for _, method := range userMethods {
		if !slices.ContainsFunc(parsed, func(file goFile) bool { return file.userHas(method.name) }) {
			missing = append(missing, method.code)
		}
	}
	if missing == nil {
		return nil
	}
	imports := ""
	if strings.Contains(missing[0], "mail.") {
		imports = "import \"go.laravel.com/mail\"\n\n"
	}
	a.files[userFile] = []byte("package models\n\n" + imports + strings.Join(missing, "\n"))

	return nil
}

// check compares a file of the app with what it should be.
func (a *app) check(name string, want []byte) error {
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

// write creates a file, and fails when there is one.
func (a *app) write(name string) error {
	if err := os.MkdirAll(filepath.Dir(a.path(name)), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(a.path(name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = file.Write(a.files[name])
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

// userHolds reports whether the file has the type User with the field.
func (f goFile) userHolds(field string) bool {
	found := false
	ast.Inspect(f.syntax, func(node ast.Node) bool {
		declared, ok := node.(*ast.TypeSpec)
		if !ok || declared.Name.Name != "User" {
			return true
		}
		if fields, ok := declared.Type.(*ast.StructType); ok {
			found = slices.ContainsFunc(fields.Fields.List, func(list *ast.Field) bool {
				return slices.ContainsFunc(list.Names, func(name *ast.Ident) bool { return name.Name == field })
			})
		}

		return false
	})

	return found
}

// userHas reports whether the file has the method for the type User.
func (f goFile) userHas(method string) bool {
	return slices.ContainsFunc(f.syntax.Decls, func(declaration ast.Decl) bool {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Recv == nil || function.Name.Name != method {
			return false
		}
		receiver := function.Recv.List[0].Type
		if pointer, ok := receiver.(*ast.StarExpr); ok {
			receiver = pointer.X
		}
		name, ok := receiver.(*ast.Ident)

		return ok && name.Name == "User"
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

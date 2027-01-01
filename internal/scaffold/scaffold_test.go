package scaffold

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
)

const (
	user = "package models\n\ntype User struct {\n\tName, Email, Password string\n\tEmailVerifiedAt *time.Time\n}\n"
	web  = "package routes\n\nfunc Web(route *routing.Router) {\n\troute.Get(\"/\", welcome.Show)\n}\n"
)

// newApp makes the files that the command reads, and returns their folder.
func newApp(t *testing.T, more map[string]string) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{"go.mod": "module example.com/shop\n\ngo 1.27\n", "models/user.go": user, "routes/web.go": web}
	maps.Copy(files, more)
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return root
}

func run(t *testing.T, root string) *laraveltest.CommandResult {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Commands: []laravel.Command{&Auth{}}}, laraveltest.Env(map[string]string{"APP_BASE_PATH": root}))

	return client.Command("tablar:auth")
}

// contents returns every file of the app.
func contents(t *testing.T, root string) map[string]string {
	t.Helper()
	found := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		name, _ := filepath.Rel(root, path)
		found[filepath.ToSlash(name)] = string(content)

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	return found
}

func TestWritesTheFiles(t *testing.T) {
	root := newApp(t, nil)
	before := contents(t, root)

	result := run(t, root).AssertSuccessful().AssertErrorOutputContains("\tAuth(route)")
	after := contents(t, root)
	for _, name := range append(slices.Collect(maps.Keys(files)), userFile) {
		result.AssertErrorOutputContains("Created " + name)
		if after[name] == "" {
			t.Errorf("there is no %s", name)
		}
		delete(after, name)
	}
	if !maps.Equal(before, after) {
		t.Errorf("the command changed other files: %v", after)
	}
}

func TestUsesTheModuleOfTheApp(t *testing.T) {
	root := newApp(t, nil)
	run(t, root).AssertSuccessful()

	a, err := read(root)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := a.parse(routes)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range parsed {
		if file.name != routes+"/auth.go" {
			continue
		}
		for _, imported := range file.syntax.Imports {
			if imported.Path.Value == `"example.com/shop/handlers/signin"` {
				return
			}
		}
	}
	t.Error("routes/auth.go does not import the handlers of the app")
}

func TestASecondRunChangesNothing(t *testing.T) {
	root := newApp(t, nil)
	run(t, root).AssertSuccessful()
	edited := "package signin\n\n// Mine.\n"
	if err := os.WriteFile(filepath.Join(root, "handlers/signin/login.go"), []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	before := contents(t, root)

	run(t, root).AssertSuccessful().
		AssertErrorOutputContains("Nothing was written").
		AssertErrorOutputContains("Kept your handlers/signin/login.go").
		AssertErrorOutputContains("\tAuth(route)")
	if !maps.Equal(before, contents(t, root)) {
		t.Error("the second run changed a file")
	}
}

func TestFinishesWhatAnEarlierRunBegan(t *testing.T) {
	root := newApp(t, nil)
	run(t, root).AssertSuccessful()
	all := contents(t, root)
	if err := os.Remove(filepath.Join(root, "routes/auth.go")); err != nil {
		t.Fatal(err)
	}

	run(t, root).AssertSuccessful().AssertErrorOutputContains("Created routes/auth.go")
	if !maps.Equal(all, contents(t, root)) {
		t.Error("the files are not those of a whole run")
	}
}

func TestWritesOnlyTheMethodsThatUserNeeds(t *testing.T) {
	const method = "\nfunc (u *User) MailAddress() mail.Address { return mail.Address{} }\n"
	root := newApp(t, map[string]string{"models/user.go": user + method})
	run(t, root).AssertSuccessful()
	if content := contents(t, root)[userFile]; strings.Contains(content, "MailAddress") {
		t.Errorf("User has two methods MailAddress:\n%s", content)
	}

	// A method of another type is not that of User.
	root = newApp(t, map[string]string{"models/team.go": "package models\n\ntype Team struct{}\n" + strings.ReplaceAll(method, "User", "Team")})
	run(t, root).AssertSuccessful()
	if content := contents(t, root)[userFile]; !strings.Contains(content, "func (u User) MailAddress()") {
		t.Errorf("User has no MailAddress:\n%s", content)
	}
}

func TestSaysNothingAboutALineThatIsThere(t *testing.T) {
	root := newApp(t, map[string]string{"routes/web.go": "package routes\n\nfunc Web(route *routing.Router) {\n\tAuth(route)\n}\n"})
	result := run(t, root).AssertSuccessful()
	result.AssertErrorOutputMissing("Auth(route)")
}

func TestWritesNothingWhenSomethingIsInTheWay(t *testing.T) {
	for name, test := range map[string]struct{ file, content, says string }{
		"a handler":        {"handlers/signin/login.go", "package signin\n", "handlers/signin/login.go"},
		"the routes":       {"routes/auth.go", "package routes\n", "routes/auth.go"},
		"a strange file":   {"handlers/signin/mine.go", "package signin\n", "handlers/signin/mine.go"},
		"a function Auth":  {"routes/more.go", "package routes\n\nfunc Auth() {}\n", "routes/more.go, which has an Auth of its own"},
		"the user's mail":  {"models/user_mail.go", "package models\n", "models/user_mail.go"},
		"no User":          {"models/user.go", "package models\n", "need the type User"},
		"a smaller User":   {"models/user.go", "package models\n\ntype User struct{ Name, Email, Password string }\n", "need the field EmailVerifiedAt"},
		"a broken Go file": {"routes/more.go", "package", "routes"},
		"no go.mod module": {"go.mod", "go 1.27\n", "no module line"},
	} {
		t.Run(name, func(t *testing.T) {
			root := newApp(t, map[string]string{test.file: test.content})
			before := contents(t, root)

			run(t, root).AssertFailed().AssertErrorOutputContains(test.says)
			if !maps.Equal(before, contents(t, root)) {
				t.Error("the command changed a file")
			}
		})
	}
}

func TestNeedsAnApp(t *testing.T) {
	run(t, t.TempDir()).AssertFailed().AssertErrorOutputContains("run this in the folder of the app")
}

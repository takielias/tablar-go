// Follows the guides in docs/ in the app in the current folder, with the code
// word for word. scripts/check-docs.sh runs it.
//
// Every block of code must be used here, or be named in shown() with a reason.
import { execFileSync } from 'node:child_process'
import { cpSync, existsSync, mkdirSync, readFileSync, readdirSync, renameSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'

const [docs, version] = process.argv.slice(2)
const module = 'github.com/takielias/tablar-go'
const fixtures = join(import.meta.dirname, 'app')

const fail = (text) => {
    console.error(text)
    process.exit(1)
}

const blocks = []
for (const page of readdirSync(docs).filter((name) => name.endsWith('.md'))) {
    const text = readFileSync(join(docs, page), 'utf8')
    for (const [, before, code] of text.matchAll(/([^\n]*)\n+```\w+\n(.*?)^```/gms)) {
        blocks.push({ page, before, code, used: false })
    }
}

// block returns the code of the only block of a page that has the text, in its code
// or in the line before it.
function block(page, has) {
    const found = blocks.filter((b) => b.page === page && (b.code.includes(has) || b.before.includes(has)))
    if (found.length !== 1) {
        fail(`${found.length} blocks of docs/${page} have ${JSON.stringify(has)}, want 1`)
    }
    found[0].used = true

    return found[0].code
}

const shown = (page, has, reason) => reason && block(page, has)

function write(path, text) {
    mkdirSync(dirname(path), { recursive: true })
    writeFileSync(path, text)
}

// file writes the block that comes after the name of its file.
const file = (page, path) => write(path, block(page, '`' + path + '`'))

function replace(path, old, text) {
    const before = readFileSync(path, 'utf8')
    if (before.split(old).length !== 2) {
        fail(`${path} doesn't have this once: ${old}`)
    }
    writeFileSync(path, before.replace(old, () => text))
}

const addImport = (path, line) => replace(path, 'import (\n', `import (\n\t${line.trim()}\n`)

function run(code, options = {}) {
    console.log('$ ' + code.trim().replaceAll('\n', '\n$ '))
    const out = execFileSync('bash', ['-euo', 'pipefail', '-c', code], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'], ...options })
    console.log(out)

    return out
}

const app = 'bootstrap/app.go'
const routes = 'routes/web.go'

// index.md
shown('index.md', 'scripts/demo.sh', 'it starts the example app, which scripts/check-browser.sh tests')

// installation.md
run(block('installation.md', 'laravel new'))
process.chdir('shop')
// SQLite, as Laravel's installation guide says.
run(`sed -i 's/postgres\\.Driver/sqlite.Driver/; s#db/postgres#db/sqlite#' bootstrap/app.go
sed -i 's#^DATABASE_URL=.*#DATABASE_URL=sqlite:storage/database.sqlite#' .env
go mod tidy`)
run(block('installation.md', 'laravel migrate'))
run(version === '.' ? `go mod edit -replace ${module}=${dirname(docs)}` : 'true')
run(block('installation.md', 'go get'))
if (version !== '.') {
    run(`go get ${module}@${version}
[[ $(go list -m ${module}) == '${module} ${version}' ]]`)
}
addImport(app, block('installation.md', 'by the name `tablar`'))
const packages = block('installation.md', 'Packages:').match(/\t\tPackages:.*?\n\t\t\},\n/s)[0]
replace(app, 'return laravel.Options{\n', 'return laravel.Options{\n' + packages)
if (!run(block('installation.md', 'laravel list')).includes('tablar:auth')) {
    fail('laravel list has no tablar:auth')
}

// quick-start.md
replace(app, '\t\t\ttablar.New(),\n', block('quick-start.md', 'c.Menu'))
file('quick-start.md', 'resources/views/contact.html')
file('quick-start.md', 'handlers/contact/contact.go')
addImport(routes, '"app/handlers/contact"')
const fallback = /\troute\.Fallback\(.*?\n\t\}\)\n/s.exec(readFileSync(routes, 'utf8'))[0]
replace(routes, fallback, block('quick-start.md', 'contact.Show).') + '\n' + block('messages.md', 'route.Fallback('))
replace(routes, '\t"net/http"\n\n', '')
run('go build ./...')
shown('quick-start.md', 'laravel dev', 'the browser tests start the app')

// messages.md: its error pages
file('messages.md', 'resources/views/errors/4xx.html')
file('messages.md', 'resources/views/errors/5xx.html')
replace(app, 'ErrorPage: "Error",\n', '')

// login.md and permission.md
run(block('login.md', 'laravel tablar:auth\n'))
replace(routes, 'route.Fallback(', block('login.md', 'Auth(route)\n') + block('login.md', 'auth.Authenticate{}') + 'route.Fallback(')
addImport(routes, '"go.laravel.com/auth"')
file('login.md', 'resources/views/dashboard.html')
write('policies/policies.go', block('permission.md', 'package policies'))
run('go vet ./...')
const quickMenu = readFileSync(app, 'utf8').match(/tablar\.New\(.*?\n\}\),\n/s)[0]
replace(app, quickMenu, block('login.md', 'c.User = '))
addImport(app, '"context"')
addImport(app, '"app/policies"')
run('go vet ./...')
file('login.md', 'resources/views/login.html')
replace('handlers/signin/login.go', 'web.View("tablar::auth.login"', 'web.View("login"')
run(block('login.md', 'vendor:publish'))

// permission.md: a role
write('policies/policies.go', readFileSync('policies/policies.go', 'utf8') + '\n' + block('permission.md', 'var ManageUsers'))
replace('models/user.go', 'Password        string     `json:"-"`\n', 'Password        string     `json:"-"`\n\tAdmin           bool\n')
replace('database/migrations/0001_01_01_000000_create_users_table.go', 'table.String("password")\n', 'table.String("password")\n\t\ttable.Boolean("admin").Default(false)\n')
replace('database/seeders/seeders.go', '// _, err := factories.User.CreateMany(ctx, 10)\n', 'factories.User.CreateMany(ctx, 24)\n')
replace('database/seeders/seeders.go', 'user.Name = "Test User"\n', 'user.Name, user.Admin = "Test User", true\n')

// customization.md
file('customization.md', 'appearance/appearance.go')
addImport(app, '"app/appearance"')
replace(app, 'm.Web.Append(auth.Session[models.User]{})\n', block('customization.md', 'appearance.Apply') + '\t\t\tm.Web.Append(web.MiddlewareFunc(strictCSP))\n')
replace(routes, 'route.Fallback(', block('customization.md', 'appearance.Save).') + 'pages(route)\n\troute.Fallback(')
addImport(routes, '"app/appearance"')

// The other pages, options and tests. A line "//docs:page|text|end" becomes the
// block of the page that has the text, with the end behind it.
for (const name of readdirSync(fixtures, { recursive: true }).filter((name) => name.endsWith('.tmpl'))) {
    const text = readFileSync(join(fixtures, name), 'utf8')
    write(name.slice(0, -5), text.replace(/^[ \t]*\/\/docs:([\w-]+\.md)\|(.*?)(?:\|(.*))?\n/gm, (_, page, has, end = '') => block(page, has).trimEnd() + end + '\n'))
}
// The same policy as for the sign-in pages, which also allows the styles of a page.
cpSync(join(fixtures, '../../signin/bootstrap/csp.go'), 'bootstrap/csp.go')
replace('bootstrap/csp.go', "style-src 'self'; script-src 'nonce-%s'", "style-src 'self' 'nonce-%[1]s'; script-src 'nonce-%[1]s'")
replace('resources/views/alerts.html', '\t…\n', '<h1>Alerts</h1>\n')
replace('resources/views/assets.html', '>…<', ">document.querySelector('#nonce').textContent = 'The script ran.'<")
write('layout.env', block('layouts.md', 'TABLAR_LAYOUT'))
if (block('permission.md', 'route.Fallback(') !== block('messages.md', 'route.Fallback(')) {
    fail('The fallback routes of permission.md and messages.md differ')
}

// The names in the tables must be in the package.
const text = (page) => readFileSync(join(docs, page), 'utf8')
const rows = (page, header) => text(page).split(/\n\n/).filter((t) => t.startsWith('| ' + header + ' |')).flatMap((t) => t.split('\n').slice(2))
const names = (row, column) => [...row.split(' | ')[column].matchAll(/`([^`]+)`/g)].map((m) => m[1])
const configFields = [
    ...rows('customization.md', 'Field').flatMap((row) => names(row, 0)),
    ...rows('from-php.md', '`config/tablar.php`').flatMap((row) => names(row, 1)).filter((name) => /^[A-Z][a-z]+([A-Z][a-z]+)*(\.[A-Z]\w+)?$/.test(name) && !['Can', 'Active'].includes(name)),
]
const itemFields = rows('menu.md', 'Field').flatMap((row) => names(row, 0))
const methods = rows('menu.md', 'Method').flatMap((row) => names(row, 0)).map((name) => name.replace(/\(.*/, ''))
const constants = rows('layouts.md', 'Layout').flatMap((row) => names(row, 1))
if (configFields.length < 30 || itemFields.length < 15 || methods.length !== 7 || constants.length !== 11) {
    fail(`The tables are not read as before: ${[configFields.length, itemFields.length, methods.length, constants.length]}`)
}
write('tests/feature/names_test.go', `package feature_test

import tablar "github.com/takielias/tablar-go"

var layoutConstants = []tablar.Layout{${constants.map((name) => 'tablar.' + name)}}

var _ = func(c tablar.Config, item tablar.Item, menu *tablar.Menu) []any {
	return []any{
		${[...configFields.map((name) => 'c.' + name), ...itemFields.map((name) => 'item.' + name), ...methods.map((name) => 'menu.' + name)].join(',\n\t\t')},
	}
}
`)
const views = join(run(`go list -m -f '{{.Dir}}' ${module}`).trim(), 'views')
for (const name of rows('customization.md', 'File').flatMap((row) => names(row, 0)).filter((name) => !name.includes('*'))) {
    existsSync(join(views, name)) || fail(`There is no view ${name}`)
}

for (const name of rows('login.md', 'File').flatMap((row) => names(row, 0))) {
    existsSync(name) || fail(`tablar:auth doesn't write ${name}`)
}

// upgrading.md, at the end, because it may change the version
run('go mod tidy && go vet ./...')
run(block('customization.md', 'lang:publish'))
addImport(app, '"app/lang"')
replace(app, 'return laravel.Options{\n', 'return laravel.Options{\n' + block('customization.md', 'lang.Files'))
write('lang/bn.json', JSON.stringify({ ...JSON.parse(readFileSync('lang/bn.json', 'utf8')), ...JSON.parse(block('customization.md', 'Your file wins')) }))
run(block('customization.md', 'vendor:publish'))
write('resources/views/vendor/tablar/partials/logo.html', readFileSync('resources/views/vendor/tablar/partials/logo.html', 'utf8') + '<!-- changed -->\n')
if (!run('set +o pipefail\n' + block('upgrading.md', 'diff -r')).includes('> <!-- changed -->')) {
    fail('The command in upgrading.md does not show a changed view')
}
if (version === '.') {
    shown('upgrading.md', '@latest', 'this is not a published version')
} else {
    run('cp go.mod go.sum ..')
    run(block('upgrading.md', '@latest'))
    run('go build ./... && mv ../go.mod ../go.sum .')
}
block('installation.md', 'go mod tidy')
renameSync('resources/views/vendor/tablar/partials/logo.html', '../logo.html')
run(block('login.md', 'laravel db:seed').replace('laravel dev\n', '').replace(/^/, 'laravel migrate:fresh\n'))

const unused = blocks.filter((b) => !b.used)
if (unused.length) {
    fail(`These blocks are not tested:\n${unused.map((b) => `docs/${b.page}:\n${b.code}`).join('\n')}`)
}
console.log(`Used ${blocks.length} blocks of code.`)

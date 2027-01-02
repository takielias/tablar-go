// Checks that every link between the guides leads to a file and a heading.
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { join, resolve } from 'node:path'

const docs = process.argv[2]
const problems = []
const withoutCode = (text) => text.replace(/^```.*?^```/gms, '')

// anchors makes the addresses of the headings as GitHub does.
const anchors = (file) => [...withoutCode(readFileSync(file, 'utf8')).matchAll(/^#+ (.*)/gm)].map(([, title]) =>
    title.toLowerCase().replace(/[^\p{L}\p{N}\s_-]/gu, '').replaceAll(' ', '-'))

const files = [...readdirSync(docs).map((name) => join(docs, name)), join(docs, '../README.md'), join(docs, '../RELEASING.md')]
for (const file of files) {
    for (const [, link] of withoutCode(readFileSync(file, 'utf8')).matchAll(/\]\(([^)\s]+)\)/g)) {
        if (/^https?:/.test(link)) {
            continue
        }
        const [path, anchor] = link.split('#')
        const target = path ? resolve(file, '..', path) : file
        if (!existsSync(target) || (anchor && !anchors(target).includes(anchor))) {
            problems.push(`${file}: ${link}`)
        }
    }
}
if (problems.length) {
    console.error('These links are dead:\n' + problems.join('\n'))
    process.exit(1)
}

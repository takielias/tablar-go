import { existsSync, readFileSync, readdirSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';

const root = import.meta.dirname;

// Libraries that are already packed inside another library's files, where the
// build can't see them. When a version here changes, look at what it contains.
const packedInside = {
    '@tabler/core@1.4.0': ['bootstrap', '@popperjs/core'],
};

function library(name) {
    const folder = join(root, 'node_modules', name);
    const { version } = JSON.parse(readFileSync(join(folder, 'package.json'), 'utf8'));

    // Some packages don't ship their licence. Its text is then in licenses/.
    const own = join(root, 'licenses', `${name.replace('/', '-')}.txt`);
    const shipped = readdirSync(folder).find((file) => /^licen[cs]e(\.\w+)?$/i.test(file));
    if (!shipped && !existsSync(own)) {
        throw new Error(`${name} has no licence file. Add its text as ${own}.`);
    }

    const text = readFileSync(shipped ? join(folder, shipped) : own, 'utf8').trim();

    // Only MIT has been checked so far. It asks that its text stays with every copy.
    if (!text.includes('Permission is hereby granted, free of charge, to any person obtaining a copy')) {
        throw new Error(`${name} doesn't have the MIT licence. Check whether tablar-go may contain it.`);
    }

    return { name, version, text };
}

/** Writes the licences of everything in the bundle, and names it in each file. */
export function notices({ file }) {
    let libraries;

    return {
        name: 'notices',
        generateBundle: {
            order: 'post',
            handler(options, bundle) {
                const names = new Set();
                for (const id of this.getModuleIds()) {
                    const name = id.match(/.*\/node_modules\/((?:@[^/]+\/)?[^/]+)/)?.[1];
                    if (name) names.add(name);
                }
                for (const name of [...names]) {
                    const { version } = library(name);
                    const known = packedInside[`${name}@${version}`];
                    if (!known && Object.keys(packedInside).some((key) => key.startsWith(`${name}@`))) {
                        throw new Error(`Check which libraries ${name} ${version} contains, then update notices.js.`);
                    }
                    known?.forEach((inner) => names.add(inner));
                }
                libraries = [...names].sort().map(library);

                const banner = `/*! tablar-go contains ${libraries.map((l) => `${l.name} ${l.version}`).join(', ')}. Licences: https://github.com/takielias/tablar-go/blob/main/THIRD_PARTY_NOTICES.md */\n`;
                for (const output of Object.values(bundle)) {
                    if (output.type === 'chunk') output.code = banner + output.code;
                    else if (output.fileName.endsWith('.css')) output.source = banner + output.source;
                }
            },
        },
        writeBundle() {
            const list = libraries.map((l) => `| ${l.name} | ${l.version} | MIT |`).join('\n');
            const texts = libraries.map((l) => `## ${l.name}\n\n\`\`\`text\n${l.text}\n\`\`\``).join('\n\n');
            writeFileSync(
                resolve(root, file),
                `# Third-party notices\n\nThe files in \`dist/\` contain these libraries. \`npm run build\` in \`assets/\` writes this file, so don't edit it.\n\n| Library | Version | Licence |\n| --- | --- | --- |\n${list}\n\n${texts}\n`,
            );
        },
    };
}

import { defineConfig } from 'vite';
import { notices } from './notices.js';

export default defineConfig({
    base: '/vendor/tablar/',
    publicDir: false,
    plugins: [notices({ file: '../THIRD_PARTY_NOTICES.md' })],
    build: {
        outDir: '../dist',
        emptyOutDir: true,
        cssCodeSplit: false,
        assetsInlineLimit: 0,
        rolldownOptions: {
            input: 'src/tablar.js',
            output: {
                entryFileNames: 'tablar.js',
                assetFileNames: ({ names }) => (names[0]?.endsWith('.css') ? 'tablar.css' : '[name][extname]'),
                codeSplitting: false,
            },
        },
    },
});

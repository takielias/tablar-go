import { defineConfig, devices } from '@playwright/test'

// Tests the app that scripts/check-docs.sh makes from the guides. Each browser has
// a server of its own, because the tests change users.
const desktop = { viewport: { width: 1280, height: 800 } }
const browsers = {
    chromium: { ...devices['Desktop Chrome'], ...desktop },
    firefox: { ...devices['Desktop Firefox'], ...desktop },
    webkit: { ...devices['Desktop Safari'], ...desktop },
    'chromium phone': devices['Pixel 7'],
    'webkit phone': devices['iPhone 15'],
}
const address = (index) => `http://localhost:${4821 + index}`

export default defineConfig({
    testDir: 'docs',
    outputDir: `${process.env.DOCS_APP}/test-results`,
    forbidOnly: Boolean(process.env.CI),
    workers: process.env.CI ? 2 : 5,
    webServer: Object.keys(browsers).map((_, index) => ({
        command: `./server migrate:fresh --seed && ./server serve --port=${4821 + index} > storage/logs/docs-${index}.log 2>&1`,
        cwd: process.env.DOCS_APP,
        env: {
            APP_DEBUG: 'false',
            APP_URL: address(index),
            DATABASE_URL: `sqlite:storage/docs-${index}.sqlite`,
            QUEUE_CONNECTION: 'sync',
            MAIL_MAILER: 'log',
        },
        url: address(index) + '/contact',
    })),
    projects: Object.entries(browsers).map(([name, use], index) => ({ name, use: { ...use, baseURL: address(index) } })),
})

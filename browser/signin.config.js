import { defineConfig, devices } from '@playwright/test'

// Tests the sign-in pages in the app that scripts/check-signin.sh makes. Each
// browser has a server of its own, because the pages count attempts.
const ports = { chromium: 4811, firefox: 4812, webkit: 4813 }
const address = (browser) => `http://localhost:${ports[browser]}`

const server = (browser) => ({
    command: `./server migrate:fresh --seed && LOG_LEVEL=debug ./server serve --port=${ports[browser]} > storage/logs/${browser}.log 2>&1`,
    cwd: process.env.SIGNIN_APP,
    env: {
        APP_DEBUG: 'false',
        APP_URL: address(browser),
        DATABASE_URL: `sqlite:storage/${browser}.sqlite`,
        QUEUE_CONNECTION: 'sync',
        MAIL_MAILER: 'log',
    },
    url: address(browser) + '/login',
})

const desktop = { width: 1280, height: 800 }

export default defineConfig({
    testDir: 'signin',
    outputDir: `${process.env.SIGNIN_APP}/test-results`,
    forbidOnly: Boolean(process.env.CI),
    workers: 3,
    webServer: Object.keys(ports).map(server),
    projects: [
        { name: 'chromium', use: { ...devices['Desktop Chrome'], viewport: desktop, baseURL: address('chromium') } },
        { name: 'firefox', use: { ...devices['Desktop Firefox'], viewport: desktop, baseURL: address('firefox') } },
        { name: 'webkit', use: { ...devices['iPhone 15'], baseURL: address('webkit') } },
    ],
})

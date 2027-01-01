import { defineConfig, devices } from '@playwright/test'

const example = (port, path = '', env = {}) => ({
    command: `go run . migrate:fresh --seed && go run . serve --port=${port}`,
    cwd: '../example',
    env: { GOWORK: 'off', APP_ENV: 'testing', DATABASE_URL: `sqlite:browser-${port}.sqlite`, EXAMPLE_PATH: path, ...env },
    url: `http://localhost:${port}${path}/login`,
    timeout: 180_000,
})

const desktop = { viewport: { width: 1280, height: 800 } }

export default defineConfig({
    testDir: 'tests',
    fullyParallel: true,
    forbidOnly: Boolean(process.env.CI),
    workers: process.env.CI ? 2 : 4,
    use: { baseURL: 'http://localhost:4801', trace: process.env.CI ? 'off' : 'retain-on-failure' },
    webServer: [
        example(4801),
        example(4802, '/shop'),
        example(4804, '', { EXAMPLE_TOPBAR: 'dark', EXAMPLE_STICKY: '1' }),
        { command: 'node proxy.js 4803 4802', url: 'http://localhost:4803' },
    ],

    // WebKit is the engine of Safari, but this is not Safari itself: it runs on
    // Linux, without the parts that Apple adds.
    projects: [
        { name: 'sign in', testMatch: 'signin.setup.js' },
        ...Object.entries({
            chromium: { ...devices['Desktop Chrome'], ...desktop },
            firefox: { ...devices['Desktop Firefox'], ...desktop },
            webkit: { ...devices['Desktop Safari'], ...desktop },
            'chromium phone': devices['Pixel 7'],
            'webkit phone': devices['iPhone 15'],
        }).map(([name, use]) => ({ name, use, dependencies: ['sign in'] })),
    ],
})

import { test as base, expect } from '@playwright/test'

export { expect }

// Every test fails when a script of the page does.
export const test = base.extend({
    problems: [async ({ page }, use) => {
        const problems = []
        page.on('pageerror', (error) => problems.push(error.message))
        page.on('console', (message) => {
            // Browsers also report each error page that a test opens.
            if (message.type() === 'error' && !/status of (403|404|500)/.test(message.text())) {
                problems.push(message.text())
            }
        })
        await use(problems)
        expect(problems).toEqual([])
    }, { auto: true }],
})

export const topLayouts = ['horizontal', 'boxed', 'fluid', 'navbar-sticky', 'condensed', 'navbar-overlap']
export const sideLayouts = ['vertical', 'fluid-vertical', 'vertical-right', 'vertical-transparent', 'combo']
export const layouts = [...topLayouts, ...sideLayouts]

// onlyMain skips the other layouts, except in Chromium. They share their menu
// with these two, so one browser is enough for the longer tests.
export function onlyMain(layout, browserName) {
    test.skip(browserName !== 'chromium' && !['horizontal', 'vertical'].includes(layout), 'tested in Chromium')
}

export const state = (who) => `.auth/${who}.json`

export async function signIn(page, who, address = '/login') {
    await page.goto(address)
    await page.getByLabel('Email address').fill({ admin: 'grace', member: 'ada' }[who] + '@example.com')
    await page.getByLabel('Password', { exact: true }).fill('password')
    await page.getByRole('button', { name: 'Sign in' }).click()
}

export const menu = (page) => page.getByRole('navigation', { name: 'Main menu' })

// openMenu shows the menu on a screen that is too small for it.
export async function openMenu(page) {
    await page.waitForLoadState()
    const button = page.getByRole('button', { name: 'Toggle navigation' })
    if (await button.isVisible()) {
        await button.click()
        await expect(menu(page)).toHaveClass(/(^| )collapse .*show/)
    }
}

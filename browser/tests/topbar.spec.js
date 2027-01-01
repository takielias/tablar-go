import { AxeBuilder } from '@axe-core/playwright'
import { expect, layouts, menu, openMenu, signIn, state, test } from './helpers.js'

test.skip(({ browserName }) => browserName !== 'chromium', 'the colors are the same in every browser')

test.use({ contextOptions: { reducedMotion: 'reduce' }, colorScheme: 'light' })

async function check(page) {
    const { violations } = await new AxeBuilder({ page }).analyze()
    expect.soft(violations.flatMap(({ id, nodes }) => nodes.map(({ html, any }) => `${id}: ${html} ${any[0]?.message ?? ''}`)), page.url()).toEqual([])
}

test.describe('a dark top bar', () => {
    test.use({ baseURL: 'http://localhost:4804' })

    test('can be read on a light page in every layout', async ({ page, isMobile }) => {
        test.slow()
        await signIn(page, 'admin')
        for (const layout of layouts) {
            await page.goto(`/parts?layout=${layout}`)
            if (isMobile && await page.locator('aside').count()) {
                continue // a phone shows the bar of the sidebar instead
            }
            const bar = page.getByRole('banner')
            await expect(bar).toHaveAttribute('data-bs-theme', 'dark')
            await expect(bar).toHaveCSS('background-color', 'rgb(31, 41, 55)')
            await expect(bar.getByRole('img', { name: 'Tablar example' }).or(page.locator('aside'))).toBeVisible()
            await openMenu(page)
            await menu(page).getByRole('button', { name: 'Admin' }).click()
            await check(page)
            await bar.getByRole('button', { name: 'Open user menu' }).click()
            await check(page)
        }
    })

    test('has a switch for the rest of the page', async ({ page }) => {
        await signIn(page, 'admin')
        await page.getByRole('button', { name: 'Enable dark mode' }).click()
        await expect(page.locator('html')).toHaveAttribute('data-bs-theme', 'dark')
        await page.getByRole('button', { name: 'Enable light mode' }).click()
        await expect(page.locator('html')).toHaveAttribute('data-bs-theme', 'light')
    })
})

test.describe('one bar', () => {
    test.use({ storageState: state('admin') })

    test('a full page header can be read on the bar behind it', async ({ page }) => {
        await page.goto('/users?layout=navbar-overlap')
        for (const title of ['Users', 'A long title. '.repeat(40)]) {
            await page.locator('.page-header .container-xl').evaluate((header, title) => {
                header.innerHTML = `<ol class="breadcrumb"><li class="breadcrumb-item"><a href="#">Home</a></li><li class="breadcrumb-item active">Users</li></ol>
                    <div class="page-pretitle">Overview</div><h1 class="page-title">${title}</h1><div class="page-subtitle">All of them</div>
                    <p class="text-secondary">Quiet text</p><p><a href="#">A link</a></p>
                    <a class="btn" href="#">Button</a> <a class="btn btn-primary" href="#">New user</a>
                    <div class="dropdown-menu show position-static"><a class="dropdown-item" href="#">Item</a></div>`
            }, title)
            await check(page)
        }
    })

    test('seven menu items fit, and more go to the next line', async ({ page, isMobile }) => {
        test.skip(isMobile, 'the menu is behind a button')
        const items = menu(page).locator('.navbar-nav > li')
        const lines = () => items.evaluateAll((items) => new Set(items.map((item) => item.offsetTop)).size)
        for (const width of [1200, 1399, 1400, 1920]) {
            await page.setViewportSize({ width, height: 800 })
            await page.goto('/users?layout=condensed')
            await expect(items).toHaveCount(7)
            expect(await lines(), `at ${width}`).toBe(1)
        }
        await items.first().evaluate((item) => {
            for (let i = 0; i < 4; i++) {
                item.after(item.cloneNode(true))
            }
        })
        expect(await lines()).toBe(2)
        expect(new Set(await items.evaluateAll((items) => items.map((item) => item.offsetHeight))).size).toBe(1)
        expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(0)
    })
})

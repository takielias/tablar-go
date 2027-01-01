import { expect, layouts, menu, onlyMain, openMenu, state, test, topLayouts } from './helpers.js'

test.use({ storageState: state('admin') })

for (const layout of layouts) {
    test(`every page fits the screen, ${layout}`, async ({ page, browserName }) => {
        onlyMain(layout, browserName)
        await page.goto(`/parts?layout=${layout}`)
        for (const path of ['/parts', '/', '/users?page=3', '/users/1/edit', '/reports/month', '/nothing/here', '/error/500']) {
            await page.goto(path)
            await expect(page.locator('.page')).toBeVisible()
            const [content, screen] = await page.evaluate(() => [document.documentElement.scrollWidth, window.innerWidth])
            expect(content, `width of ${path}`).toBeLessThanOrEqual(screen)
        }
    })

    test(`the menu leads to a page, ${layout}`, async ({ page }) => {
        await page.goto(`/parts?layout=${layout}`)
        await openMenu(page)
        await menu(page).getByRole('button', { name: 'Reports' }).click()
        await menu(page).getByRole('button', { name: 'Sales' }).click()
        await menu(page).getByRole('link', { name: 'By country' }).click()
        await page.waitForURL('/reports/country')
        await openMenu(page)
        if (topLayouts.includes(layout)) {
            await menu(page).getByRole('button', { name: 'Reports' }).click()
            await menu(page).getByRole('button', { name: 'Sales' }).click()
        }
        const link = menu(page).getByRole('link', { name: 'By country' })
        await expect(link).toHaveAttribute('aria-current', 'page')
        await expect(link).toBeInViewport({ ratio: 1 })
    })
}

test('each layout has its own shape', async ({ page, isMobile }) => {
    test.skip(isMobile, 'on a phone they are nearly the same')
    await page.setViewportSize({ width: 1600, height: 800 })
    const box = async (layout, element) => {
        await page.goto(`/parts?layout=${layout}`)

        return page.locator(element).first().boundingBox()
    }
    const content = '#page-content .page-body > .container-xl'
    expect((await box('horizontal', content)).width).toBe(1320)
    expect((await box('fluid', content)).width).toBeGreaterThan(1550)
    expect((await box('vertical', content)).width).toBe(1320)
    expect((await box('fluid-vertical', content)).width).toBeGreaterThan(1320)
    expect((await box('boxed', '.page')).width).toBe(1320)
    expect((await box('vertical', 'aside')).x).toBe(0)
    expect((await box('vertical-right', 'aside')).x).toBeGreaterThan(1300)
    await expect(page.getByRole('banner')).toBeVisible()
})

test('the sticky navigation stays in view, and a long menu scrolls', async ({ page, isMobile }) => {
    await page.goto('/users?layout=navbar-sticky')
    await page.setViewportSize({ width: page.viewportSize().width, height: isMobile ? 400 : 520 })
    await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight))
    await openMenu(page)
    const errors = menu(page).getByRole('button', { name: 'Error pages' })
    await menu(page).getByRole('button', { name: 'Reports' }).click()
    await errors.scrollIntoViewIfNeeded()
    await expect(errors).toBeInViewport({ ratio: 1 })
    expect(await page.evaluate(() => window.scrollY)).toBeGreaterThan(0)
    await errors.click()
    await menu(page).getByRole('link', { name: '404: with a route' }).click()
    await page.waitForURL('/error/404')
})

for (const layout of topLayouts) {
    test(`a long menu with three levels stays on the screen, ${layout}`, async ({ page, browserName }) => {
        onlyMain(layout, browserName)
        await page.goto(`/users?layout=${layout}`)
        await openMenu(page)
        await menu(page).getByRole('button', { name: 'Reports' }).evaluate((button) => {
            for (let i = 0; i < 7; i++) {
                button.parentElement.parentElement.append(button.parentElement.cloneNode(true))
            }
        })
        for (let i = 0; i < 8; i++) {
            await menu(page).getByRole('button', { name: 'Reports' }).nth(i).click()
            await menu(page).getByRole('button', { name: 'Sales' }).filter({ visible: true }).click()
            const link = menu(page).getByRole('link', { name: 'By country' }).filter({ visible: true })
            await link.scrollIntoViewIfNeeded()
            await expect(link).toBeInViewport({ ratio: 1 })
            expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(0)
            await menu(page).getByRole('button', { name: 'Reports' }).nth(i).click()
        }
    })
}

test('the theme stays after a reload', async ({ page }) => {
    await page.emulateMedia({ colorScheme: 'light' })
    await page.goto('/parts')
    const html = page.locator('html')
    await expect(html).toHaveAttribute('data-bs-theme', 'light')
    await page.getByRole('button', { name: 'Dark', exact: true }).click()
    await expect(html).toHaveAttribute('data-bs-theme', 'dark')
    await page.reload()
    await expect(html).toHaveAttribute('data-bs-theme', 'dark')
    await page.getByRole('button', { name: 'Like the system' }).click()
    await expect(html).toHaveAttribute('data-bs-theme', 'light')
    await page.emulateMedia({ colorScheme: 'dark' })
    await expect(html).toHaveAttribute('data-bs-theme', 'dark')
})

test('alerts can be closed', async ({ page }) => {
    await page.goto('/parts')
    await page.getByRole('button', { name: 'success' }).click()
    await expect(page.getByRole('alert')).toHaveText('The user is saved.')
    await page.waitForLoadState()
    await page.getByRole('button', { name: 'Close' }).click()
    await expect(page.getByRole('alert')).toHaveCount(0)
})

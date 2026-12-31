import { expect, menu, openMenu, state, test } from './helpers.js'

test.use({ storageState: state('admin') })

for (const layout of ['horizontal', 'vertical']) {
    test(`every page fits the screen, ${layout}`, async ({ page }) => {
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
        if (layout === 'horizontal') {
            await menu(page).getByRole('button', { name: 'Reports' }).click()
            await menu(page).getByRole('button', { name: 'Sales' }).click()
        }
        const link = menu(page).getByRole('link', { name: 'By country' })
        await expect(link).toHaveAttribute('aria-current', 'page')
        await expect(link).toBeInViewport({ ratio: 1 })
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

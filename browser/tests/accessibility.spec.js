import { AxeBuilder } from '@axe-core/playwright'
import { expect, layouts, openMenu, state, test, topLayouts } from './helpers.js'

// axe finds missing names and roles, and text with too little contrast. It can't
// tell whether a page makes sense to somebody who listens to it.
test.skip(({ browserName }) => browserName !== 'chromium', 'axe gives the same answer in every browser')

test.use({ contextOptions: { reducedMotion: 'reduce' } })

async function check(page) {
    const { violations } = await new AxeBuilder({ page }).analyze()
    const found = violations.flatMap(({ id, nodes }) => nodes.map(({ html, any }) => `${id}: ${html} ${any[0]?.message ?? ''}`))
    expect.soft(found, page.url()).toEqual([])
}

for (const colorScheme of ['light', 'dark']) {
    test.describe(colorScheme, () => {
        test.use({ colorScheme })

        test('the sign-in page is accessible', async ({ page }) => {
            await page.goto('/login')
            await page.getByRole('button', { name: 'Sign in' }).click()
            await expect(page.getByText('The email field is required.')).toBeVisible()
            await check(page)
        })

        for (const layout of layouts) {
            // The pages are the same in every layout, so three show all of them. The last
            // has the start of each page on a dark bar.
            const main = ['horizontal', 'vertical', 'navbar-overlap'].includes(layout)

            test.describe(layout, () => {
                test.use({ storageState: state('admin') })

                test('the pages are accessible', async ({ page }) => {
                    await page.goto(`/parts?layout=${layout}`)
                    await page.getByRole('button', { name: 'all' }).click()
                    await expect(page.getByRole('alert')).toHaveCount(4)
                    await check(page)
                    for (const path of main ? ['/', '/users?page=3', '/users/3/edit', '/nothing/here', '/error/500'] : ['/users?page=3', '/nothing/here']) {
                        await page.goto(path)
                        await check(page)
                    }
                })

                test('what opens is accessible', async ({ page }) => {
                    await page.goto(`/reports/month?layout=${layout}`)
                    await openMenu(page)
                    if (topLayouts.includes(layout)) {
                        await page.getByRole('button', { name: 'Reports' }).click()
                        await page.getByRole('button', { name: 'Sales' }).click()
                    }
                    await page.getByRole('link', { name: 'Visitors' }).hover()
                    await check(page)

                    await page.goto('/')
                    await page.getByRole('button', { name: 'Open user menu' }).filter({ visible: true }).click()
                    await expect(page.getByRole('button', { name: 'Log Out' }).filter({ visible: true })).toBeVisible()
                    await check(page)

                    if (!main) {
                        return
                    }
                    await page.goto('/users/3/edit')
                    for (const button of [page.getByRole('link', { name: 'Cancel' }), page.getByRole('button', { name: 'Save' }), page.getByRole('button', { name: 'Delete…' })]) {
                        await button.hover()
                        await check(page)
                    }
                    await page.getByRole('button', { name: 'Delete…' }).click()
                    await expect(page.getByRole('dialog')).toBeFocused()
                    await check(page)
                })
            })
        }
    })
}

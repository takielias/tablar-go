import { expect, menu, openMenu, signIn, test, topLayouts } from './helpers.js'

// This example has StickyTop on.
test.use({ baseURL: 'http://localhost:4804', contextOptions: { reducedMotion: 'reduce' } })

const screens = {
    'a phone': { width: 390, height: 664 },
    'a phone on its side': { width: 740, height: 340 },
    'a wide phone on its side': { width: 932, height: 360 },
}

const scrollTo = (page, top) => page.evaluate((top) => window.scrollTo({ top, behavior: 'instant' }), top)
const scrolled = (page) => page.evaluate(() => window.scrollY)

for (const layout of topLayouts) {
    test(`the menu opens in view on a page that is scrolled, ${layout}`, async ({ page, isMobile }) => {
        test.skip(isMobile && layout !== 'horizontal', 'the screens below are small too')
        test.slow()
        await signIn(page, 'admin')
        await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible()
        for (const [screen, size] of Object.entries(screens)) {
            await test.step(screen, async () => {
                await page.setViewportSize(size)
                await page.goto(`/users?layout=${layout}`)
                await page.waitForLoadState()
                await scrollTo(page, 10_000)
                expect(await scrolled(page)).toBeGreaterThan(200)

                const button = page.getByRole('button', { name: 'Toggle navigation' })
                const wide = size.width >= 768
                const sticky = layout !== 'navbar-overlap' && !(wide && layout === 'navbar-sticky')
                await (sticky ? expect(page.getByRole('banner')) : expect(page.getByRole('banner')).not).toBeInViewport()
                if (!sticky || !await button.isVisible()) {
                    await scrollTo(page, 0)
                }
                const before = await scrolled(page)
                await openMenu(page)
                const first = menu(page).getByRole('link', { name: 'Dashboard' })
                await expect(first).toBeInViewport({ ratio: 1 })

                // Seven more menus with three levels, and a long list in the last one.
                const reports = menu(page).getByRole('button', { name: 'Reports' })
                await reports.evaluate((button) => {
                    const item = button.parentElement
                    for (let i = 0; i < 7; i++) {
                        item.after(item.cloneNode(true))
                    }
                    const links = item.parentElement.querySelectorAll(':scope > li')
                    const last = [...links].findLast((li) => li.textContent.includes('By country'))
                    const visitors = [...last.querySelectorAll('a')].find((a) => a.textContent.includes('Visitors'))
                    for (let i = 0; i < 12; i++) {
                        visitors.before(visitors.cloneNode(true))
                    }
                })
                await reports.last().click()
                await menu(page).getByRole('button', { name: 'Sales' }).filter({ visible: true }).click()
                for (const link of [
                    menu(page).getByRole('link', { name: 'By country' }).filter({ visible: true }),
                    menu(page).getByRole('link', { name: 'Visitors' }).filter({ visible: true }).last(),
                ]) {
                    await link.scrollIntoViewIfNeeded()
                    await expect(link).toBeInViewport({ ratio: 1 })
                    await link.click({ trial: true }) // fails when something covers it, such as the bar
                }
                expect(await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)).toBeLessThanOrEqual(0)

                if (sticky && await button.isVisible()) {
                    expect(await scrolled(page)).toBeGreaterThanOrEqual(before)
                    await button.click()
                    await expect(first).toBeHidden()
                    await expect(button).toBeInViewport({ ratio: 1 })
                }
            })
        }
    })
}

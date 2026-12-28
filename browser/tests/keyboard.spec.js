import { expect, menu, openMenu, state, test } from './helpers.js'

test.use({ storageState: state('admin') })

for (const layout of ['horizontal', 'vertical']) {
    test(`the menu works with the keyboard, ${layout}`, async ({ page }) => {
        await page.goto(`/parts?layout=${layout}`)
        await openMenu(page)
        const reports = menu(page).getByRole('button', { name: 'Reports' })
        const sales = menu(page).getByRole('button', { name: 'Sales' })
        const month = menu(page).getByRole('link', { name: 'This month' })

        await reports.focus()
        await page.keyboard.press('Space')
        await expect(reports).toHaveAttribute('aria-expanded', 'true')
        await page.keyboard.press('Tab')
        await expect(sales).toBeFocused()
        await page.keyboard.press('Enter')
        await expect(month).toBeVisible()
        await page.keyboard.press('ArrowDown')
        await expect(month).toBeFocused()
        await page.keyboard.press('Escape')
        await expect(month).toBeHidden()
        await expect(sales).toBeFocused()
        await page.keyboard.press('Escape')
        await expect(sales).toBeHidden()
        await expect(reports).toBeFocused()
    })
}

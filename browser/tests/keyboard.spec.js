import { expect, layouts, menu, onlyMain, openMenu, state, test } from './helpers.js'

test.use({ storageState: state('admin') })

test('the first Tab offers to skip the menu', async ({ page }) => {
    await page.goto('/parts')
    const link = page.getByRole('link', { name: 'Skip to content' })
    await page.keyboard.press('Tab')
    await expect(link).toBeFocused()
    await expect(link).toBeInViewport({ ratio: 1 })
    await page.keyboard.press('Enter')
    await page.keyboard.press('Tab')
    await expect(page.getByRole('main').locator(':focus')).toBeVisible()
})

test('the theme switch keeps the focus', async ({ page }) => {
    await page.emulateMedia({ colorScheme: 'light' })
    await page.goto('/parts')
    const visible = (name) => page.getByRole('button', { name }).filter({ visible: true })
    await visible('Enable dark mode').focus()
    await page.keyboard.press('Space')
    await expect(page.locator('html')).toHaveAttribute('data-bs-theme', 'dark')
    await expect(visible('Enable light mode')).toBeFocused()
})

test('a dialog keeps the focus and gives it back', async ({ page }) => {
    await page.goto('/users/3/edit')
    const open = page.getByRole('button', { name: 'Delete…' })
    const dialog = page.getByRole('dialog', { name: /^Delete / })
    await open.focus()
    await page.keyboard.press('Enter')
    await expect(dialog).toBeFocused()
    await expect(dialog).toHaveAccessibleDescription("You can't undo this.")
    for (const name of ['Cancel', 'Delete', 'Cancel']) {
        await page.keyboard.press('Tab')
        await expect(dialog.getByRole('button', { name })).toBeFocused()
    }
    await page.keyboard.press('Escape')
    await expect(dialog).toBeHidden()
    await expect(open).toBeFocused()
})

for (const layout of layouts) {
    test(`the menu works with the keyboard, ${layout}`, async ({ page, browserName }) => {
        onlyMain(layout, browserName)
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

import { expect, menu, openMenu, signIn, test } from './helpers.js'

// The app is one part of a website, below /shop. See proxy.js.
test.use({ baseURL: 'http://localhost:4803' })

test('the app works below a path', async ({ page }) => {
    await signIn(page, 'admin', '/shop/users?page=2')
    await expect(page).toHaveURL('/shop/users?page=2')
    await expect(page.locator('.page')).toHaveCSS('display', 'flex') // the CSS is there
    await page.getByRole('link', { name: 'Next' }).click()
    await expect(page).toHaveURL('/shop/users?page=3')

    await openMenu(page)
    await expect(menu(page).getByRole('link', { name: 'Users' })).toHaveAttribute('aria-current', 'page')
    await menu(page).getByRole('link', { name: 'Parts' }).click()
    await expect(page).toHaveURL('/shop/parts')
    await page.getByRole('button', { name: 'success' }).click()
    await expect(page).toHaveURL('/shop/parts')
    await expect(page.getByRole('alert')).toHaveText('The user is saved.')

    const logo = page.getByRole('link', { name: 'Tablar example' })
    await expect(logo.locator('img').first()).toHaveJSProperty('naturalHeight', 32)
    await logo.click()
    await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible()
    await page.goto('/shop/nothing/here')
    await page.getByRole('link', { name: 'Take me home' }).click()
    await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible()
})

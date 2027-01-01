import { expect, signIn, test } from './helpers.js'

test('a guest signs in and out', async ({ page }) => {
    await page.goto('/users')
    await expect(page).toHaveURL('/login')

    await page.getByLabel('Email address').fill('ada@example.com')
    await page.getByLabel('Password', { exact: true }).fill('wrong')
    await page.getByLabel('Password', { exact: true }).press('Enter')
    await expect(page.getByText('These credentials do not match our records.')).toBeVisible()
    await expect(page.getByLabel('Email address')).toHaveValue('ada@example.com')

    await page.getByLabel('Password', { exact: true }).fill('password')
    await page.getByLabel('Password', { exact: true }).press('Enter')
    await page.waitForURL('/users')

    await page.getByRole('button', { name: 'Open user menu' }).filter({ visible: true }).click()
    await page.getByRole('button', { name: 'Log Out' }).filter({ visible: true }).click()
    await expect(page).toHaveURL('/login')
    await page.goto('/users')
    await expect(page).toHaveURL('/login')
})

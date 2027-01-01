import { AxeBuilder } from '@axe-core/playwright'
import { expect, test } from '../tests/helpers.js'

const password = 'password'

const passwordField = (page, name = 'Password') => page.getByRole('textbox', { name, exact: true })

// check looks at the page in both themes: for axe, and for something that is wider
// than the screen.
async function check(page, browserName) {
    expect(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)).toBeLessThanOrEqual(0)
    if (browserName !== 'chromium') {
        return
    }
    for (const colorScheme of ['light', 'dark']) {
        await page.emulateMedia({ colorScheme, reducedMotion: 'reduce' })
        await expect(page.locator('html')).toHaveAttribute('data-bs-theme', colorScheme)
        const { violations } = await new AxeBuilder({ page }).analyze()
        expect.soft(violations.flatMap(({ id, nodes }) => nodes.map(({ html }) => `${id}: ${html}`)), page.url()).toEqual([])
    }
}

test('sign in, with the keyboard, and sign out', async ({ page, browserName }) => {
    await page.goto('/dashboard')
    await expect(page).toHaveURL('/login')
    const response = await page.reload()
    expect(response.headers()['content-security-policy']).toContain("style-src 'self'; script-src 'nonce-")
    await check(page, browserName)

    const email = page.getByLabel('Email address')
    await expect(email).toBeFocused()
    await page.getByRole('button', { name: 'Sign in' }).click()
    await expect(email).toBeFocused()
    await expect(email).toHaveAccessibleDescription('The email field is required.')
    await expect(passwordField(page)).toHaveAccessibleDescription('The password field is required.')
    await check(page, browserName)

    await email.fill('test@example.com')
    await passwordField(page).fill('typed-by-mistake')
    await passwordField(page).press('Enter')
    await expect(email).toHaveAccessibleDescription('These credentials do not match our records.')
    await expect(email).toHaveValue('test@example.com')
    await expect(passwordField(page)).toHaveValue('')

    await passwordField(page).fill(password)
    const show = page.getByRole('button', { name: 'Show password' })
    await expect(show).toHaveAttribute('aria-pressed', 'false')
    await show.focus()
    await page.keyboard.press('Space')
    await expect(show).toHaveAttribute('aria-pressed', 'true')
    await expect(passwordField(page)).toHaveAttribute('type', 'text')
    await check(page, browserName)
    await page.getByLabel('Remember me on this device').check()
    await passwordField(page).press('Enter')
    await page.waitForURL('/dashboard')

    await page.context().clearCookies({ name: 'laravel_session' })
    await page.reload()
    await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible()

    await page.getByRole('button', { name: 'Open user menu' }).filter({ visible: true }).click()
    await page.getByRole('button', { name: 'Log Out' }).filter({ visible: true }).click()
    await expect(page).toHaveURL('/login')
    await page.goto('/dashboard')
    await expect(page).toHaveURL('/login')
})

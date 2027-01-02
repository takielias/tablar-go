import { readFileSync } from 'node:fs'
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
    const response = await page.goto('/dashboard')
    await expect(page).toHaveURL('/login')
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

// lastLink returns the newest link in the emails that the app wrote to its log.
function lastLink(browserName, path) {
    const log = readFileSync(`${process.env.SIGNIN_APP}/storage/logs/${browserName}.log`, 'utf8')
    return log.match(new RegExp(`http://localhost:\\d+/${path}/[\\w/-]+\\?[\\w%&=.;-]+`, 'g')).at(-1).replaceAll('&amp;', '&')
}

test('register, verify the address, and reset a forgotten password', async ({ page, browserName }) => {
    await page.goto('/login')
    await page.getByRole('link', { name: 'Sign up' }).click()
    await check(page, browserName)
    await page.getByLabel('Email address').fill('test@example.com')
    await passwordField(page).fill('typed-by-mistake')
    await page.getByRole('button', { name: 'Create new account' }).click()
    const name = page.getByLabel('Name', { exact: true })
    await expect(name).toBeFocused()
    await expect(name).toHaveAccessibleDescription('The name field is required.')
    await expect(page.getByLabel('Email address')).toHaveAccessibleDescription('The email has already been taken.')
    await expect(passwordField(page)).toHaveValue('')
    await check(page, browserName)

    await name.fill('Grace Hopper')
    await page.getByLabel('Email address').fill('Grace@Example.com')
    await passwordField(page).fill('typed-by-mistake')
    await passwordField(page, 'Confirm password').fill('typed-by-mistake')
    await passwordField(page, 'Confirm password').press('Enter')
    await page.waitForURL('/dashboard')

    await page.goto('/verified')
    await expect(page).toHaveURL('/email/verify')
    await expect(page.getByText('our email to grace@example.com.')).toBeVisible()
    await check(page, browserName)
    await page.getByRole('button', { name: 'Send again' }).click()
    await expect(page.getByRole('status')).toContainText('We sent a new link to your email address.')
    await check(page, browserName)
    await page.goto(lastLink(browserName, 'email/verify').replace('signature=', 'signature=x'))
    await expect(page.getByRole('alert')).toContainText('This link has expired or belongs to another account.')
    await check(page, browserName)
    await page.goto(lastLink(browserName, 'email/verify'))
    await expect(page).toHaveURL('/verified')
    await expect(page.getByRole('alert')).toContainText('Your email address is verified.')

    await page.context().clearCookies()
    await page.goto('/login')
    await page.getByRole('link', { name: 'Forgot password?' }).click()
    await check(page, browserName)
    await page.getByLabel('Email address').fill('grace@example.com')
    await page.getByRole('button', { name: 'Send reset link' }).click()
    await expect(page.getByRole('status')).toContainText('we sent it a reset link')
    await check(page, browserName)

    const link = lastLink(browserName, 'reset-password')
    await page.goto(link)
    await expect(page.getByLabel('Email address')).toHaveValue('grace@example.com')
    await expect(passwordField(page, 'New password')).toBeFocused()
    await check(page, browserName)
    await passwordField(page, 'New password').fill('typed-by-mistake-2')
    await page.getByRole('button', { name: 'Reset password' }).click()
    await expect(passwordField(page, 'New password')).toHaveAccessibleDescription('The password field confirmation does not match.')
    await check(page, browserName)
    await expect(passwordField(page, 'New password')).toBeFocused()
    await passwordField(page, 'New password').fill('typed-by-mistake-2')
    await passwordField(page, 'Confirm password').fill('typed-by-mistake-2')
    await page.getByRole('button', { name: 'Reset password' }).click()
    await expect(page.getByRole('status')).toContainText('Your password has been reset.')
    await check(page, browserName)

    await page.goto(link)
    await expect(page).toHaveURL('/forgot-password')
    await expect(page.getByRole('alert')).toContainText('This reset link has expired or was already used.')
    await check(page, browserName)
})

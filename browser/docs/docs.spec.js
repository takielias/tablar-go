import { AxeBuilder } from '@axe-core/playwright'
import { expect, layouts, menu, openMenu, test } from '../tests/helpers.js'

// fits looks for something that is wider than the screen, and for mistakes that axe
// finds.
async function fits(page, browserName) {
    expect(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)).toBeLessThanOrEqual(0)
    if (browserName === 'chromium') {
        await page.emulateMedia({ reducedMotion: 'reduce' })
        const { violations } = await new AxeBuilder({ page }).analyze()
        expect.soft(violations.flatMap(({ id, nodes }) => nodes.map(({ html }) => `${id}: ${html}`)), page.url()).toEqual([])
    }
}

// signIn opens a page that needs a user, and signs in on the way.
async function signIn(page, address) {
    await page.goto(address)
    await expect(page).toHaveURL('/login')
    await expect(page.locator('#email')).toBeFocused()
    await page.locator('#email').fill('test@example.com')
    await page.locator('#password').fill('password')
    await page.locator('#password').press('Enter')
    await page.waitForURL(address)
}

const userMenu = (page) => page.getByRole('button', { name: 'Open user menu' }).filter({ visible: true })

test('the form of the quick start', async ({ page, browserName }) => {
    await page.goto('/contact')
    await expect(page).toHaveTitle(/^Contact/)
    await page.getByLabel('Message').fill('Hello')
    await page.getByRole('button', { name: 'Send' }).click()
    await expect(page.getByRole('alert')).toContainText('The email field is required.')
    await expect(page.getByLabel('Message')).toHaveValue('Hello')
    await fits(page, browserName)
    await page.getByLabel('Email address').fill('ada@example.com')
    await page.getByRole('button', { name: 'Send' }).click()
    await expect(page.getByRole('alert')).toContainText('Thank you, we will write to ada@example.com.')
    await openMenu(page)
    await expect(menu(page).getByRole('link', { name: 'Contact' })).toHaveAttribute('aria-current', 'page')
})

test('a guest signs in and out, and the menu follows', async ({ page, browserName }) => {
    await page.goto('/contact')
    await openMenu(page)
    await expect(menu(page).getByRole('link', { name: 'Dashboard' })).toHaveCount(0)
    await menu(page).getByRole('link', { name: 'Sign in' }).click()
    await expect(page.getByText('Ask Ada for an account.')).toBeVisible()
    await fits(page, browserName)

    await signIn(page, '/dashboard')
    await fits(page, browserName)

    await page.goto('/no-such-page')
    await openMenu(page)
    await expect(menu(page).getByRole('link', { name: 'Dashboard' })).toBeVisible()
    await expect(menu(page).getByRole('link', { name: 'Sign in' })).toHaveCount(0)
    await page.goto('/dashboard')
    await userMenu(page).click()
    await page.getByRole('button', { name: 'Log Out' }).filter({ visible: true }).click()
    await expect(page).toHaveURL('/login')
})

test('the blocks of a page', async ({ page, browserName }) => {
    await page.goto('/empty')
    await expect(page.getByRole('heading', { name: 'Empty page' })).toBeVisible()
    await fits(page, browserName)
    await page.goto('/assets')
    await expect(page.locator('.btn-test')).not.toHaveCSS('letter-spacing', 'normal')
    await page.getByRole('button', { name: 'Press me' }).click()
    await expect(page.getByRole('button', { name: 'The button was clicked' })).toBeVisible()
    await expect(page.locator('#nonce')).toHaveText('The script ran.')
    await page.goto('/bare')
    await expect(page.getByText('No navigation')).toBeVisible()
    await expect(page.getByRole('navigation')).toHaveCount(0)
})

test('icons', async ({ page }) => {
    await page.goto('/icons')
    await expect(page.getByRole('button', { name: 'Edit' })).toBeVisible()
    expect(await page.evaluate(async () => {
        await document.fonts.ready
        return [...document.querySelectorAll('main .ti')].map((icon) => getComputedStyle(icon, '::before').content.length > 2 && getComputedStyle(icon).fontFamily.includes('tabler-icons'))
    })).toEqual([true, true])
})

test('alerts', async ({ page, browserName }) => {
    await page.goto('/alerts')
    await page.getByRole('button', { name: 'Show all' }).click()
    for (const [key, color] of Object.entries({ message: 'info', success: 'success', warning: 'warning', error: 'danger' })) {
        const alert = page.locator(`.alert-${color}`)
        await expect(alert).toContainText(`This is the ${key}.`)
        await expect(alert.getByRole('button')).toHaveCount(key === 'message' ? 0 : 1)
    }
    await fits(page, browserName)
})

test('a visitor chooses the layout, the language and the theme', async ({ page }) => {
    await page.goto('/choices')
    await page.emulateMedia({ colorScheme: 'dark' })
    await page.getByRole('button', { name: 'Follow my system' }).click()
    await expect(page.locator('html')).toHaveAttribute('data-bs-theme', 'dark')
    await page.emulateMedia({ colorScheme: 'light' })
    await expect(page.locator('html')).toHaveAttribute('data-bs-theme', 'light')

    await expect(page.locator('.navbar-vertical')).toHaveCount(0)
    await page.getByRole('button', { name: 'Menu at the side' }).click()
    await expect(page).toHaveURL('/choices')
    await expect(page.locator('.navbar-vertical')).toHaveCount(1)
    await page.getByRole('button', { name: 'বাংলা' }).click()
    await expect(page.locator('html')).toHaveAttribute('lang', 'bn')
    await page.goto('/no-such-page')
    await expect(page.locator('html')).toHaveAttribute('lang', 'bn')
    await expect(page.locator('.navbar-vertical')).toHaveCount(1)

    await signIn(page, '/dashboard')
    await page.locator('[data-bs-toggle="dropdown"]').filter({ visible: true }).last().click()
    await expect(page.getByRole('button', { name: 'বিদায়' }).filter({ visible: true })).toBeVisible()
})

test('edit and delete a user', async ({ page, browserName }) => {
    await signIn(page, '/users')
    await expect(page.getByText(/Showing 1 to 10 of \d+ entries/)).toBeVisible()
    await page.locator('.pagination a[rel="next"]').click()
    await expect(page).toHaveURL('/users?page=2')
    await page.locator('main .card > a').last().click()
    const name = page.getByLabel('Name')
    const old = await name.inputValue()
    await fits(page, browserName)

    await name.fill('')
    await page.getByLabel('Admin').check()
    await page.getByRole('button', { name: 'Save' }).click()
    await expect(name).toHaveAccessibleDescription('The name field is required.')
    await expect(name).toHaveAttribute('aria-invalid', 'true')
    await expect(page.getByLabel('Admin')).toBeChecked()
    await name.fill(old)
    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page.getByRole('alert')).toContainText('The user is saved.')

    await page.goBack()
    await page.reload()
    await expect(page.getByLabel('Admin')).toBeChecked()
    await page.getByLabel('Admin').uncheck()
    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page.getByRole('alert')).toContainText('The user is saved.')
    await page.goBack()
    await page.reload()
    await expect(page.getByLabel('Admin')).not.toBeChecked()

    const open = page.getByRole('button', { name: 'Delete…' })
    await open.click()
    const dialog = page.getByRole('dialog', { name: `Delete ${old}?` })
    await expect(dialog).toHaveAccessibleDescription("You can't undo this.")
    await expect(dialog).toBeFocused()
    await fits(page, browserName)
    await page.keyboard.press('Escape')
    await expect(dialog).toBeHidden()
    await expect(open).toBeFocused()
    const address = page.url()
    await open.click()
    await dialog.getByRole('button', { name: 'Delete' }).click()
    await expect(page.getByRole('alert')).toContainText('The user is deleted.')
    await page.goto(address)
    await expect(page.getByText('404')).toBeVisible()
})

test('every layout', async ({ page, browserName }) => {
    for (const layout of layouts) {
        await page.goto(`/layout/${layout}`)
        await openMenu(page)
        await expect(menu(page).getByRole('link', { name: 'Contact' })).toBeVisible()
        await fits(page, browserName)
    }
})

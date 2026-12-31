import { expect, state, test } from './helpers.js'

test.use({ storageState: state('admin') })

// The browsers run at the same time, so each changes users of its own.
const names = ({ project }) => {
    const first = { chromium: 'Amina', firefox: 'Ben', webkit: 'Chloe', 'chromium phone': 'Daniel', 'webkit phone': 'Elif' }[project.name]

    return { edited: `${first} Novak`, deleted: `${first} Silva` }
}

async function edit(page, name) {
    await page.goto('/users')
    const link = page.getByRole('link', { name: `Edit ${name}` })
    while (!await link.isVisible()) {
        const url = page.url()
        await page.getByRole('link', { name: 'Next' }).click()
        await expect(page).not.toHaveURL(url)
    }
    await link.click()
    await page.waitForURL('**/edit')
    await expect(page.getByRole('heading', { name: `Edit ${name}` })).toBeVisible()
}

test('an admin edits a user', async ({ page }, info) => {
    const { edited } = names(info)
    await edit(page, edited)
    await page.getByLabel('Name').fill('')
    await page.getByLabel('Email address').fill('ada@example.com')
    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page.getByLabel('Name')).toHaveAccessibleDescription('The name field is required.')
    await expect(page.getByLabel('Email address')).toHaveAccessibleDescription('The email has already been taken.')

    await page.getByLabel('Name').fill(`${edited} Junior`)
    await page.getByLabel('Email address').fill(`${edited.split(' ')[0]}.junior@example.com`)
    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page).toHaveURL('/users')
    await expect(page.getByRole('alert')).toHaveText(`${edited} Junior is saved.`)
})

test('an admin deletes a user, but only after a question', async ({ page }, info) => {
    const { deleted } = names(info)
    await edit(page, deleted)
    const button = page.getByRole('button', { name: 'Delete…' })
    const dialog = page.getByRole('dialog', { name: `Delete ${deleted}?` })

    await button.click()
    await expect(dialog).toBeVisible()
    await dialog.getByRole('button', { name: 'Cancel' }).click()
    await expect(dialog).toBeHidden()

    await button.click()
    await dialog.getByRole('button', { name: 'Delete' }).click()
    await expect(page).toHaveURL('/users')
    await expect(page.getByRole('alert')).toHaveText(`${deleted} is deleted.`)
})

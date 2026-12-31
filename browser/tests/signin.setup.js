import { test } from '@playwright/test'
import { signIn, state } from './helpers.js'

// The other tests start signed in with these saved cookies.
for (const who of ['admin', 'member']) {
    test(`sign in as the ${who}`, async ({ page }) => {
        await signIn(page, who)
        await page.waitForURL('/')
        await page.context().storageState({ path: state(who) })
    })
}

# Differences from the PHP package

The Go version aims for the same HTML as the PHP package. Each row below is a difference we chose. `differences.json` lists, under the same names, every place in the cases where the HTML differs. A `*` there stands for any number, or for any visit of the menu cases. Any other difference fails the tests.

| Name | PHP | Go | Why |
| --- | --- | --- | --- |
| `alert-close` | The cross that closes an alert is a link without an address | A button | The keyboard can't reach such a link |
| `alert-first-only` | Shows one of the messages when the session has several | Shows all of them | The user missed the others |
| `alert-space` | The icon touches the text | There is a small space | It reads better |
| `alert-text` | The warning alert shows the text of the success message, so it is empty | It shows the warning | A mistake in the PHP view |
| `auth-fields` | On the sign-in pages most labels belong to no field, `autocomplete` is off, and the email address is lost after a mistake | Each label belongs to its field, and so does the error below it. The fields have the right `autocomplete`, and the email address stays | A screen reader says what to type and what is wrong, and a password manager works |
| `auth-heading` | The title of the sign-in page is an `<h2>` | It is an `<h1>` that looks the same | Every page needs one |
| `auth-links` | The keyboard skips the links below the form, and the link for a forgotten password stands inside the label of a field | Ordinary links, underlined inside a text, and that one is below the fields | Everybody can reach them, also those who can't see the blue of a link in a text |
| `auth-password-button` | Show password is a link to `#`, drawn twice | A button that says whether it is pressed. It hides the password again when the form is sent | The space bar works. A browser may remember what is typed in an ordinary text field |
| `auth-remember` | The checkbox "Remember me" has no name, so it does nothing | It works | A mistake in the PHP view |
| `auth-reset-address` | The form for the new password is sent to the route `password.request`, which shows the page for a forgotten password | To `password.update` | A mistake in the PHP view: nobody can set a new password |
| `auth-sent` | The page for a forgotten password says nothing after the button | It says that the link was sent | The visitor presses the button again and again |
| `auth-texts` | "Login to your account", "Don't have account yet?", "Already have account?", "Send me new password", and "Forget it, send me back to the sign in screen." | "Sign in to your account", "No account yet?", "Already have an account?", "Send reset link" and "Back to sign in". The title of the window ends in the name of the app | The button sends a link and no password. Short texts are easy to translate |
| `auth-verify` | The page to verify an email address is a wide card without a logo, at the top of the window. Its button is a link in the middle of a sentence, and the page has no title and no way to sign out | It looks like the other sign-in pages, says which address it is about, and has a button to sign out | The visitor can see a typing mistake in the address, and start again |
| `bengali` | Some words stay English on a Bengali page | Every text is translated | The PHP views have fixed English texts, and its Bengali file has no "Profile" and "Settings" |
| `brand` | An `<h1>` whose link goes to `#`, and an image whose description is the URL of the title | A `<div>` whose link goes to `Brand.URL`, and an image described by the app's name. Without a logo, the name itself | A page needs its `<h1>` for its own title. Screen readers read a URL aloud letter by letter |
| `class-without-style` | The bar of the boxed layout has the class `navbar-light` | It doesn't | Tabler has no style for it any more |
| `demo-dialog` | Every page ends with a "New report" dialog from Tabler's demo | Nothing | No page uses it |
| `empty-parts` | Empty boxes for buttons, also where they are never visible | Only boxes with something in them | They do nothing |
| `error-page` | The title is that of the app, or a bare "404". The page that stands alone says "404" and "not found" for every error, shows a drawing, and is always light. In the layout, the link home goes to `./.`, which depends on the address | Both show the status and message of the error, follow the theme and link to `Brand.URL` | A broken server is not a missing page. The drawing has no clear licence |
| `footer-text` | The footer shows the Laravel version and links the app's version to a fixed website | It shows only what the app sets, and there is no footer when that is nothing | Visitors don't need the framework version, and the link belongs to someone else |
| `head-tags` | A tag for Internet Explorer's compatibility mode | Nothing | No browser reads it any more |
| `header-beside-sidebar` | The bar beside the sidebar is off by default. It has a search form that leads nowhere, and a button for a menu that isn't there | It is on by default and holds the header buttons, the theme switch and the user menu | Without the bar, the sidebar layout has no theme switch, and no way to sign out, on a large screen |
| `main-landmark` | The content of a page stands in a `<div>` | In a `<main>` | Screen readers can jump to it |
| `menu-button` | A menu item that opens others is a link without an address. Its `classes` are also on the link inside it | A `<button>`. `Class` is on the item only | The space bar opens a button, and not a link. A click on such a link can load the page again |
| `menu-current` | The active link is only marked by its color | It has `aria-current` too | Screen readers say which page is open |
| `menu-empty-parent` | An item stays when the visitor may see none of its children. It opens an empty box | It is hidden | There is nothing to open, and its name may tell something |
| `menu-label` | The text of a label has the color of the text around it | The color that Tabler has for text on that color | Dark grey on blue is hard to read |
| `menu-landmark` | The menu stands in a `<div>` | In a `<nav>` with a name | Screen readers can jump to it |
| `menu-names` | The boxes that open have no name, and the icons are read as unknown characters | Each box is a group with the name of its item. Icons are hidden from screen readers | The visitor hears where they are |
| `menu-path` | On a page of the third level, the second level is closed and not marked. `aria-expanded` is always `false` at first. In the top bar the item has the class `show` while it is closed | In the sidebar the whole way to the page is open, and in every layout it is marked. The attribute and the class tell the truth | The visitor couldn't see where they are |
| `menu-stays-open` | In the sidebar, the third level closes on a click anywhere else, while the second stays open | Both stay open | The menu jumped |
| `navigation-button` | The button that opens the menu has no name in the top layout | It has one, as in the sidebar layout | Screen readers would only say "button" |
| `one-bar-width` | The one bar of `condensed` and `navbar-overlap` shows the menu from 768 pixels | From 1200 pixels. Below that the menu is behind a button | The menu, the brand and the user don't fit, and every text broke into two lines |
| `one-header` | The menu of the top layout stands in a second `<header>` | In a `<div>` | A screen reader lists the headers of a page, and there is only one |
| `own-files` | The app builds Tabler with its own Vite setup | The package brings the built files | An app needs no Node |
| `page-count` | "Showing 1 to 10 of 95 entries", with each number in a `<span>` | The same sentence without these | Other languages need another order of words. The spans have no style |
| `page-links` | The current page, and Previous and Next where there is no such page, are links to `#`. A working Previous link is marked as disabled and skipped by the keyboard | These are plain text, marked for screen readers. The links have `rel` | A click on `#` jumps to the top of the page |
| `page-numbers` | On a phone, the numbers of the pages run off the screen, and Next with them | A phone shows only the current page between Previous and Next | Next could not be reached |
| `sign-out` | A link that submits a hidden form with inline JavaScript | A button in a form | It works without JavaScript, and under a strict Content Security Policy |
| `skip-link` | The keyboard has to go through the whole menu on every page | The first Tab shows a link that jumps to the content | A long menu takes many presses |
| `sticky-menu` | With `sticky_top_nav_bar`, a phone opens the menu at the top of the page. Somebody who scrolled down doesn't see it | The menu opens below the bar, which is in view. Both stand in one `<div>` | The button seemed to do nothing |
| `theme-button` | The theme switch is two links to `#`. The one that was used disappears, and the focus with it | Two buttons, and the focus moves to the other one | The space bar works, and Tab goes on from there |
| `theme-script` | Also writes to Tabler's own storage key, which clashed with Tabler's script | Writes only `tablar.theme`, and works when the browser blocks storage | Our build of Tabler leaves its theme script out. The choice saved by a PHP app on the same site stays valid |
| `theme-switch` | Hidden on phones, and in the sidebar at every width. It has a Bootstrap tooltip | Visible everywhere, with an ordinary title | Phones have dark mode too. The tooltip stayed on the screen after a click, because its link disappeared |
| `user-details` | Every user has the initials "SE" and is a "Software Engineer" | The initials of the user's name, and a line that the app chooses | These were demo texts |
| `user-menu-button` | The user menu opens with a link to `#`, and its label hides the name of the user from screen readers | With a button that says both | The space bar opens a button, and not a link |

## Not visible in the cases

The cases turn these on or off in PHP, so that the rest can be compared.

| PHP | Go |
| --- | --- |
| A label shows only on nested items with children. `target`, `id` and `data` have no effect below the first level | They work on every item |
| `data` values are printed as they are, so a quote in one can add HTML | Every value is escaped |
| A `javascript:` address works | The app doesn't start |
| An item with a mistake, such as no text or no address, is left out in silence | The app doesn't start, and the error names the item |
| `url` wins when an item has a `route` too | The app doesn't start |
| `'active' => true` | `Active: []string{"*"}` |
| `url` and `active` can hold a full address with wildcards, such as `https://*.example.com/*` | `URL` is matched as it is, and `Active` holds paths |
| `regex:` patterns are PCRE between delimiters | They are Go regular expressions, without delimiters and look-ahead |
| The query must be in the same order as in `url` | The order doesn't matter |
| An item with a query loses its mark when the page has more in its query, such as `page=2` | It keeps its mark. The visitor is still in the same list |
| On `/products?category=office`, an item for `/products` is marked beside the one for that category | Only the one that fits best is marked. Two current pages confuse, most of all in a screen reader |
| The page for an address without a route shows what a guest may see | It hides every item with `Can`, also one for guests, because the framework can't ask a policy there. A fallback route solves both |
| `can` takes names, and a value that is not a name shows the item to everybody | `Can` takes policies, so a mistake doesn't compile |
| Bootstrap moves the focus back to the menu when a visitor leaves it with Tab or a click | The focus stays where the visitor put it |
| The text on the active item in the sidebar is grey on grey | It has the colors of the menu at the top |
| Every header has a bell with four invented messages | No bell. Notifications come in a later version |
| "Source code" and "Sponsor" buttons in the header and the footer lead to the PHP package | There are no buttons until the app sets them |
| `classes_body` has no effect, because the layouts print a plain `<body>` | `BodyClass` works |
| `tablar::pagination` fails with a paginator that doesn't count its items | It shows Previous and Next |
| The title of an error page is a `<p>` | It is an `<h1>` that looks the same, so screen readers find it |
| A long menu at the top makes the whole page wider than the screen, and the last items open outside it | The menu goes on to the next line, and those items open to the left |
| A layout that doesn't exist gives an empty page | The app doesn't start, and the error lists the names. A view or a handler with a wrong name gives an error |
| `layout_light_sidebar` also works in `vertical-transparent`, and makes white text on a white page | The sidebar follows the page there |
| `layout_light_topbar` only works in the condensed layout | `TopbarTheme` works in every layout with a bar at the top |
| The condensed layout is light when `layout_light_topbar` is not set, also on a dark page | It follows the page |
| The condensed layout has no header buttons | It shows those that the app sets |
| In `navbar-overlap` the title of the page is dark text on the dark bar | The page header has light text there, and an error message stands on a card |

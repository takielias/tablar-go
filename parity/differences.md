# Differences from the PHP package

The Go version aims for the same HTML as the PHP package. Each row below is a difference we chose. `differences.json` lists, under the same names, every place in the cases where the HTML differs. Any other difference fails the tests.

| Name | PHP | Go | Why |
| --- | --- | --- | --- |
| `brand` | An `<h1>` whose link goes to `#`, and an image whose description is the URL of the title | A `<div>` whose link goes to `Brand.URL`, and an image described by the app's name. Without a logo, the name itself | A page needs its `<h1>` for its own title. Screen readers read a URL aloud letter by letter |
| `demo-dialog` | Every page ends with a "New report" dialog from Tabler's demo | Nothing | No page uses it |
| `empty-parts` | Empty boxes for buttons, also where they are never visible | Only boxes with something in them | They do nothing |
| `footer-text` | The footer shows the Laravel version and links the app's version to a fixed website | It shows only what the app sets, and there is no footer when that is nothing | Visitors don't need the framework version, and the link belongs to someone else |
| `head-tags` | A tag for Internet Explorer's compatibility mode | Nothing | No browser reads it any more |
| `header-beside-sidebar` | The bar beside the sidebar is off by default. It has a search form that leads nowhere, and a button for a menu that isn't there | It is on by default and holds the header buttons, the theme switch and the user menu | Without the bar, the sidebar layout has no theme switch, and no way to sign out, on a large screen |
| `navigation-button` | The button that opens the menu has no name in the top layout | It has one, as in the sidebar layout | Screen readers would only say "button" |
| `own-files` | The app builds Tabler with its own Vite setup | The package brings the built files | An app needs no Node |
| `sign-out` | A link that submits a hidden form with inline JavaScript | A button in a form | It works without JavaScript, and under a strict Content Security Policy |
| `theme-script` | Also writes to Tabler's own storage key, which clashed with Tabler's script | Writes only `tablar.theme`, and works when the browser blocks storage | Our build of Tabler leaves its theme script out. The choice saved by a PHP app on the same site stays valid |
| `theme-switch` | Hidden on phones, and in the sidebar at every width. It has a Bootstrap tooltip | Visible everywhere, with an ordinary title | Phones have dark mode too. The tooltip stayed on the screen after a click, because its link disappeared |
| `user-details` | Every user has the initials "SE" and is a "Software Engineer" | The initials of the user's name, and a line that the app chooses | These were demo texts |

## Not visible in the cases

The cases turn these on or off in PHP, so that the rest can be compared.

| PHP | Go |
| --- | --- |
| Every header has a bell with four invented messages | No bell. Notifications come in a later version |
| "Source code" and "Sponsor" buttons in the header and the footer lead to the PHP package | There are no buttons until the app sets them |
| `classes_body` has no effect, because the layouts print a plain `<body>` | `BodyClass` works |
| `layout_light_topbar` only works in the condensed layout | That layout, and this option, come in a later version |

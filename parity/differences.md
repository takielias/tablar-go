# Differences from the PHP package

The Go version aims for the same HTML as the PHP package. Each row below is a difference we chose. A case in `cases/` names the row for every difference it expects, and any other difference fails the tests.

| Name | PHP | Go | Why |
| --- | --- | --- | --- |
| `footer-text` | The footer shows the Laravel version and links the app's version to a fixed website | It shows only what the app sets | Visitors don't need the framework version, and the link belongs to someone else |

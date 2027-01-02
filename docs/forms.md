# Forms & Dialogs

> [!NOTE]
> The components of Tablar Kit, such as `<x-input>`, the form builder and the data table, are not there yet. They will come in a separate package, tablar-kit-go. The CRUD generator and the Ajax builder have no Go version.

Until then a form is plain HTML with the classes of [Tabler](https://docs.tabler.io/ui/forms/form-elements), and a dialog is a [modal of Bootstrap](https://getbootstrap.com/docs/5.3/components/modal/).

The code below is from the [example app](../example), where you can try it.

## A field with its error

```html
<label class="form-label required" for="name">Name</label>
<input class="form-control{{if error "name"}} is-invalid{{end}}" id="name" name="name" value="{{old "name" .User.Name}}" required{{if error "name"}} aria-invalid="true" aria-describedby="name-error"{{end}}>
{{with error "name"}}<div class="invalid-feedback" id="name-error">{{.}}</div>{{end}}
```

`old` keeps what the visitor typed. The `aria` attributes let a screen reader read the error with its field.

`tablar::alerts` also shows every error of a form, above the page. Use one or the other.

## A checkbox

A browser doesn't send a checkbox that is off. The hidden field before it does:

```html
<input type="hidden" name="admin" value="0">
<label class="form-check">
    <input class="form-check-input" name="admin" type="checkbox" value="1"{{if checked "admin" 1 .User.Admin}} checked{{end}}>
    <span class="form-check-label">Admin</span>
</label>
```

## Ask before deleting

![The dialog that asks before a user is deleted](https://docs.ebuz.xyz/tablar-go/dialog.png)

A button opens the dialog, and the dialog holds the form:

```html
<button type="button" class="btn btn-danger" data-bs-toggle="modal" data-bs-target="#delete">Delete…</button>

<div class="modal fade" id="delete" tabindex="-1" aria-labelledby="delete-title" aria-describedby="delete-text">
    <div class="modal-dialog modal-sm modal-dialog-centered">
        <form class="modal-content" method="POST" action="{{route "users.destroy" .User.ID}}">
            {{csrfField}}
            {{methodField "DELETE"}}
            <div class="modal-body">
                <h2 class="modal-title" id="delete-title">Delete {{.User.Name}}?</h2>
                <p class="text-secondary mb-0" id="delete-text">You can't undo this.</p>
            </div>
            <div class="modal-footer">
                <button type="button" class="btn" data-bs-dismiss="modal">Cancel</button>
                <button class="btn btn-danger">Delete</button>
            </div>
        </form>
    </div>
</div>
```

Put the dialog outside other forms, because HTML has no form in a form. The keyboard stays in the dialog, Escape closes it, and the focus then goes back to the button.

Hiding the button from some users is not enough. Check in the handler too who may delete, as [the example](../example/users.go) does.

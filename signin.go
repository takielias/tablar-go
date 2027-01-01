package tablar

// input is a field of a form, which views/partials/input.html shows.
type input struct {
	Name, Label, Type, Autocomplete string

	// First gives the field the focus, unless another one has an error.
	First bool
}

func newInput(name, label, kind, autocomplete string, first ...bool) input {
	return input{Name: name, Label: label, Type: kind, Autocomplete: autocomplete, First: len(first) > 0 && first[0]}
}

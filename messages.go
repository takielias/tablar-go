package tablar

import (
	"fmt"

	"go.laravel.com/pagination"
	"go.laravel.com/validation"
)

// alert is one message for the user. Kind is Tabler's name for its color.
type alert struct{ Kind, Text string }

// newAlerts lists the messages that views/alerts.html shows: first those that
// the previous request put in the session, then the errors of its form.
func newAlerts(message, success, warning, failure any, form validation.Errors) []alert {
	var alerts []alert
	add := func(kind string, text any) {
		if text != nil && text != "" {
			alerts = append(alerts, alert{kind, fmt.Sprint(text)})
		}
	}
	add("info", message)
	add("success", success)
	add("warning", warning)
	add("danger", failure)
	for _, messages := range form.All() {
		for _, text := range messages {
			add("danger", text)
		}
	}

	return alerts
}

// pages is what views/pagination.html shows of a paginator.
type pages struct {
	Previous, Next string

	// Only a paginator that counts its items has the rest.
	Links           []pagination.Link
	From, To, Total int
}

// newPages accepts every kind of paginator: with a total, without, and by cursor.
func newPages(paginator interface {
	PreviousPageURL() string
	NextPageURL() string
}) pages {
	result := pages{Previous: paginator.PreviousPageURL(), Next: paginator.NextPageURL()}
	counted, ok := paginator.(interface {
		CurrentPage() int
		PerPage() int
		Total() int
		Links() []pagination.Link
	})
	if !ok {
		return result
	}
	if links := counted.Links(); len(links) > 2 {
		result.Links = links[1 : len(links)-1] // without previous and next
	}
	end := counted.CurrentPage() * counted.PerPage()
	result.From = end - counted.PerPage() + 1
	result.Total = counted.Total()
	result.To = min(end, result.Total)

	return result
}

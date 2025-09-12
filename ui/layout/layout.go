package layout

import (
	"net/http"

	"github.com/a-h/templ"
)

func Handler(pageTitle string, content templ.Component) http.Handler {
	return templ.Handler(Page(pageTitle, content))
}

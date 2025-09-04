package errorpage

import (
	"html/template"
	"net/http"
)

type ErrorPageData struct {
	Error string
}

func RenderError(w http.ResponseWriter, errMsg string, code int) {
	tmpl := template.Must(template.ParseFiles("static/errors/error.html"))
	data := ErrorPageData{Error: errMsg}
	w.WriteHeader(code)
	tmpl.Execute(w, data)
}

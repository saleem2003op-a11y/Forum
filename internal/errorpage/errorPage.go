// internal/errorpage/errorPage.go
package errorpage

import (
	"html/template"
	"net/http"
)

type ErrorPageData struct {
	Error    string
	Code     int
	CodeText string

}

var errTmpl = template.Must(template.ParseFiles("static/errors/error.html"))

func RenderError(w http.ResponseWriter, errMsg string, code int) {
	w.WriteHeader(code)
	_ = errTmpl.Execute(w, ErrorPageData{
		Error:    errMsg,
		Code:     code,
		CodeText: http.StatusText(code),
	})
}

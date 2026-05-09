package http413

import (
	"net/http"
)

func ContentTooLarge(responseWriter http.ResponseWriter, request *http.Request) {
	Serve(responseWriter)
}

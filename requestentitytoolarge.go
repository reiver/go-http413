package http413

import (
	"net/http"
)

func RequestEntityTooLarge(responseWriter http.ResponseWriter, request *http.Request) {
	Serve(responseWriter)
}

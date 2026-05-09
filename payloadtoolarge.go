package http413

import (
	"net/http"
)

func PayloadTooLarge(responseWriter http.ResponseWriter, request *http.Request) {
	Serve(responseWriter)
}

package server

import (
	"encoding/json"
	"net/http"
)

// swagger:response jsonError
type JSONErrorResponse struct {
	// in: body
	// required: true
	Body JSONError
}

type JSONError struct {
	// Example: an error has occurred
	ErrorString string `json:"error"`
}

func (j JSONError) Error() string {
	return j.ErrorString
}

func WrapJSONError(err error) JSONError {
	return JSONError{
		ErrorString: err.Error(),
	}
}

func WriteJSONError(w http.ResponseWriter, err error) {
	jsonErr := WrapJSONError(err)

	if err := json.NewEncoder(w).Encode(jsonErr); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Header().Set("X-Error-Description", err.Error())
		return
	}
}

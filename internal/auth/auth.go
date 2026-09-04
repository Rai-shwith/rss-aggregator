package auth

import (
	"errors"
	"net/http"
	"strings"
)

// GetAPIKey extracts API key from
// the Headers of HTTP request
// Example:
// Authorization: APIKey {insert apikey here}
func GetAPIKey(headers http.Header) (string,error) {
	val := headers.Get("Authorization")
	if val == ""{
		return "", errors.New("no Authentication Header")
	}
	vals := strings.Split(val, " ")
	if len(vals) != 2 || vals[0] != "APIKey"{
		return "", errors.New("malformed Authentication Header")
	}

	return vals[1], nil
}
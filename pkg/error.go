package pkg

import (
	"fmt"
	"todo-api/constants"
)

func FormatError(responseStatus constants.ResponseStatus, msg ...string) error {
	var message string
	if len(msg) == 0 {
		message = responseStatus.GetResponseMessage()
	} else {
		message = msg[0]
	}

	return fmt.Errorf("%s: %s", responseStatus.GetResponseStatus(), message)
}

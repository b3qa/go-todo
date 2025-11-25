package constants

type ResponseStatus int

const (
	Success ResponseStatus = iota + 1
	DataNotFound
	InvalidRequest
	Unauthorized
	UnknownError
)

func (r ResponseStatus) GetResponseStatus() string {
	return [...]string{"SUCCESS", "DATA_NOT_FOUND", "INVALID_REQUEST", "UNAUTHORIZED", "UNKNOWN_ERROR"}[r-1]
}

func (r ResponseStatus) GetResponseMessage() string {
	return [...]string{"Success", "Data not found", "Invalid request", "Unauthorized", "Unknown error"}[r-1]
}

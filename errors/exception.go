package errors

import "encoding/json"

type Exception struct {
	status  int
	code    int
	message string
	details any
}

func (e Exception) Error() string {
	return e.message
}

func (e Exception) Status() int {
	return e.status
}

func (e Exception) MarshalJSON() ([]byte, error) {
	resultMap := map[string]any{
		"code":    e.code,
		"message": e.message,
	}
	if e.details != nil {
		resultMap["details"] = e.details
	}

	return json.Marshal(&resultMap)
}

type exceptionCode struct {
	expType  exceptionType
	expLayer exceptionLayer
	expIndex int
}

func (e exceptionCode) Code() int {
	return int(e.expType)*100000 + int(e.expLayer)*10000 + e.expIndex
}

type exceptionType int

const (
	unknownException  exceptionType = 9 // Unknown exception, fallback
	internalException exceptionType = 1 // Internal exception (database, cache, I/O, etc.)
	externalException exceptionType = 2 // External exception (third-party APIs, etc.)
	serviceException  exceptionType = 3 // Service exception (expected business errors)
	clientException   exceptionType = 4 // Client exception (caller errors)
)

type exceptionLayer int

const (
	unknownLayer    exceptionLayer = 9 // Unknown layer, fallback
	repositoryLayer exceptionLayer = 1 // Data access layer
	serviceLayer    exceptionLayer = 2 // Business aggregation layer
	apiLayer        exceptionLayer = 3 // API aggregation layer
	instanceLayer   exceptionLayer = 4 // Service instance layer
	thirdPartyLayer exceptionLayer = 5 // Third-party aggregation layer
)

type ExceptionMetadata interface {
	Type() exceptionType
	Status() int
	Message() string
	Index() int
}

type exceptionMetadata struct {
	expType exceptionType
	status  int
	message string
	index   int
}

func (e exceptionMetadata) Status() int { return e.status }

func (e exceptionMetadata) Message() string { return e.message }

func (e exceptionMetadata) Index() int { return e.index }

func (e exceptionMetadata) Type() exceptionType { return e.expType }

func newExceptionMetadata(expType exceptionType, status int, message string, index int) ExceptionMetadata {
	return exceptionMetadata{expType: expType, status: status, message: message, index: index}
}

func UnknownException(status int, message string, index int) ExceptionMetadata {
	return newExceptionMetadata(unknownException, status, message, index)
}

func InternalException(status int, message string, index int) ExceptionMetadata {
	return newExceptionMetadata(internalException, status, message, index)
}

func ExternalException(status int, message string, index int) ExceptionMetadata {
	return newExceptionMetadata(externalException, status, message, index)
}

func ServiceException(status int, message string, index int) ExceptionMetadata {
	return newExceptionMetadata(serviceException, status, message, index)
}

func ClientException(status int, message string, index int) ExceptionMetadata {
	return newExceptionMetadata(clientException, status, message, index)
}

package errors

type FaultFactory interface {
	NewException(metadata ExceptionMetadata) Exception
	NewExceptionWithDetails(metadata ExceptionMetadata, details any) Exception
}

func newException(expLayer exceptionLayer, metadata ExceptionMetadata, details any) Exception {
	ec := exceptionCode{expType: metadata.Type(), expLayer: expLayer, expIndex: metadata.Index()}

	return Exception{status: metadata.Status(), code: ec.Code(), message: metadata.Message(), details: details}
}

type defaultFaultFactory struct{}

func (defaultFaultFactory) NewException(metadata ExceptionMetadata) Exception {
	return newException(unknownLayer, metadata, nil)
}

func (defaultFaultFactory) NewExceptionWithDetails(metadata ExceptionMetadata, details any) Exception {
	return newException(unknownLayer, metadata, details)
}

type repositoryFaultFactory struct{}

func (repositoryFaultFactory) NewException(metadata ExceptionMetadata) Exception {
	return newException(repositoryLayer, metadata, nil)
}

func (repositoryFaultFactory) NewExceptionWithDetails(metadata ExceptionMetadata, details any) Exception {
	return newException(repositoryLayer, metadata, details)
}

type serviceFaultFactory struct{}

func (serviceFaultFactory) NewException(metadata ExceptionMetadata) Exception {
	return newException(serviceLayer, metadata, nil)
}

func (serviceFaultFactory) NewExceptionWithDetails(metadata ExceptionMetadata, details any) Exception {
	return newException(serviceLayer, metadata, details)
}

type apiFaultFactory struct{}

func (apiFaultFactory) NewException(metadata ExceptionMetadata) Exception {
	return newException(apiLayer, metadata, nil)
}

func (apiFaultFactory) NewExceptionWithDetails(metadata ExceptionMetadata, details any) Exception {
	return newException(apiLayer, metadata, details)
}

type instanceFaultFactory struct{}

func (instanceFaultFactory) NewException(metadata ExceptionMetadata) Exception {
	return newException(instanceLayer, metadata, nil)
}

func (instanceFaultFactory) NewExceptionWithDetails(metadata ExceptionMetadata, details any) Exception {
	return newException(instanceLayer, metadata, details)
}

type thirdPartyFaultFactory struct{}

func (thirdPartyFaultFactory) NewException(metadata ExceptionMetadata) Exception {
	return newException(thirdPartyLayer, metadata, nil)
}

func (thirdPartyFaultFactory) NewExceptionWithDetails(metadata ExceptionMetadata, details any) Exception {
	return newException(thirdPartyLayer, metadata, details)
}

var (
	DefaultFault    FaultFactory = defaultFaultFactory{}
	RepositoryFault FaultFactory = repositoryFaultFactory{}
	ServiceFault    FaultFactory = serviceFaultFactory{}
	ApiFault        FaultFactory = apiFaultFactory{}
	InstanceFault   FaultFactory = instanceFaultFactory{}
	ThirdPartyFault FaultFactory = thirdPartyFaultFactory{}
)

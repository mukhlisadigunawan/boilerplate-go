package testgetall

import (
	"boilerplate-go/domain_boilerplate/model/repository"
	"boilerplate-go/shared/gogen"
)

type Inport = gogen.Inport[InportRequest, InportResponse]

type InportRequest struct {
	repository.FindAllTestFilterRequest
}

type InportResponse struct {
	Count int64
	Items []any
}

package testupdate

import (
	"boilerplate-go/domain_boilerplate/model/entity"
	"boilerplate-go/domain_boilerplate/model/vo"
	"boilerplate-go/shared/gogen"
)

type Inport = gogen.Inport[InportRequest, InportResponse]

type InportRequest struct {
	entity.TestUpdateRequest
	TestID vo.TestID
}

type InportResponse struct {
}

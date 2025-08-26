package testdelete

import (
	"boilerplate-go/domain_boilerplate/model/vo"
	"boilerplate-go/shared/gogen"
)

type Inport = gogen.Inport[InportRequest, InportResponse]

type InportRequest struct {
	TestID vo.TestID
}

type InportResponse struct {
}

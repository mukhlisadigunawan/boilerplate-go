package testcreate

import (
	"boilerplate-go/domain_boilerplate/model/entity"
	"context"
)

//go:generate mockery --name Outport -output mocks/

type TestCreateInteractor struct {
	outport Outport
}

func NewUsecase(outputPort Outport) Inport {
	return &TestCreateInteractor{
		outport: outputPort,
	}
}

func (r *TestCreateInteractor) Execute(ctx context.Context, req InportRequest) (*InportResponse, error) {

	res := &InportResponse{}

	testObj, err := entity.NewTest(req.TestCreateRequest)
	if err != nil {
		return nil, err
	}

	err = r.outport.SaveTest(ctx, testObj)
	if err != nil {
		return nil, err
	}

	res.TestID = testObj.ID

	return res, nil
}

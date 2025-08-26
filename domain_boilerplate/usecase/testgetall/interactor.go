package testgetall

import (
	"boilerplate-go/shared/util"
	"context"
)

//go:generate mockery --name Outport -output mocks/

type TestGetAllInteractor struct {
	outport Outport
}

func NewUsecase(outputPort Outport) Inport {
	return &TestGetAllInteractor{
		outport: outputPort,
	}
}

func (r *TestGetAllInteractor) Execute(ctx context.Context, req InportRequest) (*InportResponse, error) {

	res := &InportResponse{}

	testObj, count, err := r.outport.FindAllTest(ctx, req.FindAllTestFilterRequest)
	if err != nil {
		return nil, err
	}

	res.Count = count
	res.Items = util.ToSliceAny(testObj)

	return res, nil
}

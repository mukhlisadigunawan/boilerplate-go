package testgetone

import (
	"context"
	"fmt"
)

//go:generate mockery --name Outport -output mocks/

type TestGetOneInteractor struct {
	outport Outport
}

func NewUsecase(outputPort Outport) Inport {
	return &TestGetOneInteractor{
		outport: outputPort,
	}
}

func (r *TestGetOneInteractor) Execute(ctx context.Context, req InportRequest) (*InportResponse, error) {

	res := &InportResponse{}

	testObj, err := r.outport.FindOneTestByID(ctx, req.TestID)
	if err != nil {
		return nil, err
	}

	if testObj == nil {
		return nil, fmt.Errorf("object not found")
	}

	res.Test = testObj

	return res, nil
}

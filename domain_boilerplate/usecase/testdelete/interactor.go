package testdelete

import (
	"context"
	"fmt"
)

//go:generate mockery --name Outport -output mocks/

type TestDeleteInteractor struct {
	outport Outport
}

func NewUsecase(outputPort Outport) Inport {
	return &TestDeleteInteractor{
		outport: outputPort,
	}
}

func (r *TestDeleteInteractor) Execute(ctx context.Context, req InportRequest) (*InportResponse, error) {

	res := &InportResponse{}

	testObj, err := r.outport.FindOneTestByID(ctx, req.TestID)
	if err != nil {
		return nil, err
	}
	if testObj == nil {
		return nil, fmt.Errorf("object not found")
	}

	// you may need to check the authorization part here
	// is this user allowed to perform this action ?

	err = r.outport.DeleteTest(ctx, req.TestID)
	if err != nil {
		return nil, err
	}

	return res, nil
}

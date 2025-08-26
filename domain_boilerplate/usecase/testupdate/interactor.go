package testupdate

import (
	"context"
	"fmt"
)

//go:generate mockery --name Outport -output mocks/

type TestUpdateInteractor struct {
	outport Outport
}

func NewUsecase(outputPort Outport) Inport {
	return &TestUpdateInteractor{
		outport: outputPort,
	}
}

func (r *TestUpdateInteractor) Execute(ctx context.Context, req InportRequest) (*InportResponse, error) {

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

	err = testObj.Update(req.TestUpdateRequest)
	if err != nil {
		return nil, err
	}

	err = r.outport.SaveTest(ctx, testObj)
	if err != nil {
		return nil, err
	}

	return res, nil
}

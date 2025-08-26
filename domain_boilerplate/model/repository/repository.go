package repository

import (
	"boilerplate-go/domain_boilerplate/model/entity"
	"boilerplate-go/domain_boilerplate/model/vo"
	"context"
)

type SaveTestRepo interface {
	SaveTest(ctx context.Context, obj *entity.Test) error
}

type FindAllTestFilterRequest struct {
	Page int
	Size int
	// add other field to filter here ...
}

type FindAllTestRepo interface {
	FindAllTest(ctx context.Context, req FindAllTestFilterRequest) ([]*entity.Test, int64, error)
}

type DeleteTestRepo interface {
	DeleteTest(ctx context.Context, testID vo.TestID) error
}

type FindOneTestByIDRepo interface {
	FindOneTestByID(ctx context.Context, testID vo.TestID) (*entity.Test, error)
}

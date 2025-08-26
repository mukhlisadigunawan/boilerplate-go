package withapi

import (
	"boilerplate-go/domain_boilerplate/model/entity"
	"boilerplate-go/domain_boilerplate/model/repository"
	"boilerplate-go/domain_boilerplate/model/vo"
	"boilerplate-go/shared/config"
	"boilerplate-go/shared/gogen"
	"boilerplate-go/shared/infrastructure/logger"
	"context"
)

type gateway struct {
	appData gogen.ApplicationData
	config  *config.Config
	log     logger.Logger
}

// NewGateway ...
func NewGateway(log logger.Logger, appData gogen.ApplicationData, cfg *config.Config) *gateway {

	return &gateway{
		log:     log,
		appData: appData,
		config:  cfg,
	}
}

func (r *gateway) SaveTest(ctx context.Context, obj *entity.Test) error {
	r.log.Info(ctx, "called")

	return nil
}

func (r *gateway) FindOneTestByID(ctx context.Context, testID vo.TestID) (*entity.Test, error) {
	r.log.Info(ctx, "called")

	return nil, nil
}

func (r *gateway) DeleteTest(ctx context.Context, testID vo.TestID) error {
	r.log.Info(ctx, "called")

	return nil
}

func (r *gateway) FindAllTest(ctx context.Context, req repository.FindAllTestFilterRequest) ([]*entity.Test, int64, error) {
	r.log.Info(ctx, "called")

	return nil, 0, nil
}

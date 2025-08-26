package application

import (
	"boilerplate-go/domain_boilerplate/controller/restapi"
	"boilerplate-go/domain_boilerplate/gateway/withapi"
	"boilerplate-go/domain_boilerplate/usecase/testcreate"
	"boilerplate-go/domain_boilerplate/usecase/testdelete"
	"boilerplate-go/domain_boilerplate/usecase/testgetall"
	"boilerplate-go/domain_boilerplate/usecase/testgetone"
	"boilerplate-go/domain_boilerplate/usecase/testupdate"
	"boilerplate-go/shared/config"
	"boilerplate-go/shared/gogen"
	"boilerplate-go/shared/infrastructure/logger"
	"boilerplate-go/shared/infrastructure/token"
)

type boilerplate struct{}

func NewBoilerplate() gogen.Runner {
	return &boilerplate{}
}

func (boilerplate) Run() error {

	const appName = "boilerplate"

	cfg := config.ReadConfig()

	appData := gogen.NewApplicationData(appName)

	log := logger.NewSimpleJSONLogger(appData,cfg)

	jwtToken := token.NewJWTToken(cfg.JWTSecretKey)

	datasource := withapi.NewGateway(log, appData, cfg)

	primaryDriver := restapi.NewController(appData, log, cfg, jwtToken)

	primaryDriver.AddUsecase(
		//
		testcreate.NewUsecase(datasource),
		testgetall.NewUsecase(datasource),
		testgetone.NewUsecase(datasource),
		testupdate.NewUsecase(datasource),
		testdelete.NewUsecase(datasource),
	)

	primaryDriver.RegisterRouter()

	primaryDriver.Start()

	return nil
}

package restapi

import (
	"boilerplate-go/domain_boilerplate/usecase/testgetall"
	"boilerplate-go/shared/gogen"
	"boilerplate-go/shared/infrastructure/logger"
	"boilerplate-go/shared/model/payload"
	"boilerplate-go/shared/util"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (r *controller) testGetAllHandler() gin.HandlerFunc {

	type InportRequest = testgetall.InportRequest
	type InportResponse = testgetall.InportResponse

	inport := gogen.GetInport[InportRequest, InportResponse](r.GetUsecase(InportRequest{}))

	type request struct {
	}

	type response struct {
	}

	return func(c *gin.Context) {

		traceID := util.GenerateID(16)

		ctx := logger.SetTraceID(context.Background(), traceID)

		var jsonReq request
		err := c.ShouldBindJSON(&jsonReq)
		if err != nil {
			r.log.Error(ctx, "testGetAll Binding", err)
			c.JSON(http.StatusBadRequest, payload.NewErrorResponse(err, traceID))
			return
		}

		var req InportRequest

		r.log.Info(ctx, "testGetAll Request", r.log.Any("request", req))

		res, err := inport.Execute(ctx, req)
		if err != nil {
			r.log.Error(ctx, "testGetAll Execute", err)
			c.JSON(http.StatusBadRequest, payload.NewErrorResponse(err, traceID))
			return
		}

		var jsonRes response
		_ = res

		r.log.Info(ctx, "testGetAll Response", r.log.Any("response", util.MustJSON(res)))
		c.JSON(http.StatusOK, payload.NewSuccessResponse(jsonRes, traceID))

	}
}

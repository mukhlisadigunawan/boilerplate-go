package restapi

import (
	"boilerplate-go/domain_boilerplate/usecase/testcreate"
	"boilerplate-go/shared/gogen"
	"boilerplate-go/shared/infrastructure/logger"
	"boilerplate-go/shared/model/payload"
	"boilerplate-go/shared/util"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (r *controller) testCreateHandler() gin.HandlerFunc {

	type InportRequest = testcreate.InportRequest
	type InportResponse = testcreate.InportResponse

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
			r.log.Error(ctx, "testCreate Binding", err)
			c.JSON(http.StatusBadRequest, payload.NewErrorResponse(err, traceID))
			return
		}

		var req InportRequest

		r.log.Info(ctx, "testCreate Request", r.log.Any("request", req))

		res, err := inport.Execute(ctx, req)
		if err != nil {
			r.log.Error(ctx, "testCreate Execute", err)
			c.JSON(http.StatusBadRequest, payload.NewErrorResponse(err, traceID))
			return
		}

		var jsonRes response
		_ = res

		r.log.Info(ctx, "testCreate Response", r.log.Any("response", util.MustJSON(res)))
		c.JSON(http.StatusOK, payload.NewSuccessResponse(jsonRes, traceID))

	}
}

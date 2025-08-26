package restapi

import (
	"boilerplate-go/domain_boilerplate/model/vo"
	"boilerplate-go/domain_boilerplate/usecase/testdelete"
	"boilerplate-go/shared/gogen"
	"boilerplate-go/shared/infrastructure/logger"
	"boilerplate-go/shared/model/payload"
	"boilerplate-go/shared/util"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (r *controller) testDeleteHandler() gin.HandlerFunc {

	type InportRequest = testdelete.InportRequest
	type InportResponse = testdelete.InportResponse

	inport := gogen.GetInport[InportRequest, InportResponse](r.GetUsecase(InportRequest{}))

	type request struct {
		TestID vo.TestID `json:"test_id"`
	}

	type response struct {
	}

	return func(c *gin.Context) {

		traceID := util.GenerateID(16)

		ctx := logger.SetTraceID(context.Background(), traceID)

		var jsonReq request
		err := c.ShouldBindJSON(&jsonReq)
		if err != nil {
			r.log.Error(ctx, "testDelete Binding", err)
			c.JSON(http.StatusBadRequest, payload.NewErrorResponse(err, traceID))
			return
		}

		var req InportRequest
		req.TestID = jsonReq.TestID

		r.log.Info(ctx, "testDelete Request", r.log.Any("request", req))

		res, err := inport.Execute(ctx, req)
		if err != nil {
			r.log.Error(ctx, "testDelete Execute", err)
			c.JSON(http.StatusBadRequest, payload.NewErrorResponse(err, traceID))
			return
		}

		var jsonRes response
		_ = res

		r.log.Info(ctx, "testDelete Response", r.log.Any("response", util.MustJSON(res)))
		c.JSON(http.StatusOK, payload.NewSuccessResponse(jsonRes, traceID))

	}
}

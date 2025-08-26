package restapi

func (r *controller) RegisterRouter() {
	resource := r.Router.Group("/api/v1", r.authentication())
	resource.POST("/test", r.authorization(), r.testCreateHandler())
	resource.DELETE("/test", r.authorization(), r.testDeleteHandler())
	resource.GET("/test", r.authorization(), r.testGetAllHandler())
	resource.GET("/test/:id", r.authorization(), r.testGetOneHandler())
	resource.PUT("/test/:id", r.authorization(), r.testUpdateHandler())
	//!

}

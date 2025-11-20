package sbi

import (
	"net/http"

	"github.com/free5gc/nef/internal/logger"
	"github.com/free5gc/openapi"
	"github.com/gin-gonic/gin"
)

func (s *Server) getQodRoutes() []Route {
	return []Route{
		{
			Method:  http.MethodPost,
			Pattern: "/sessions",
			APIFunc: s.apiPostQoDManagementTransactions,
		},
	}
}

func (s *Server) apiPostQoDManagementTransactions(gc *gin.Context) {
	// var pfdMng models.QoDManagement
	reqBody, err := gc.GetRawData()
	if err != nil {
		logger.SBILog.Errorf("Get Request Body error: %+v", err)
		gc.JSON(http.StatusInternalServerError,
			openapi.ProblemDetailsSystemFailure(err.Error()))
		return
	}

	logger.SBILog.Infof("Request Body: %s", string(reqBody))
	// call pfc processor
	s.Processor().PostQoDManagementTransactions(
		gc, reqBody)
}

package handler

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	appError "github.com/lelecodedev/villa-backend/internal/apperror"
	"github.com/lelecodedev/villa-backend/internal/dto"
	"github.com/lelecodedev/villa-backend/internal/pagination"
	"github.com/lelecodedev/villa-backend/internal/response"
	"github.com/lelecodedev/villa-backend/internal/service"
	"github.com/lelecodedev/villa-backend/internal/util"
)

type PaymentHandler struct{ service *service.PaymentService }

func NewPaymentHandler(service *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{service: service}
}

func (h *PaymentHandler) GetAllPayments(c *gin.Context) {
	var query dto.PaymentQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.HandleValidationError(c, err)
		return
	}

	query.SetDefault()
	ctx := c.Request.Context()

	payments, total, err := h.service.GetAll(ctx, query)
	if err != nil {
		response.HandleServiceError(c, err)
		return
	}

	if query.Unpage {
		response.Success(c, http.StatusOK, "All payments successfully fetched!", payments)
		return
	}

	pagination := pagination.BuildPagination(query.Page, query.Size, total)
	response.Paginated(c, http.StatusOK, "All payments successfully fetched!", payments, pagination)
}

func (h *PaymentHandler) GetPaymentByID(c *gin.Context) {
	id, err := util.GetParamsID(c)
	if err != nil {
		response.HandleServiceError(c, err)
		return
	}

	ctx := c.Request.Context()

	payment, err := h.service.GetByID(ctx, id)
	if err != nil {
		response.HandleServiceError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Payment successfully fetched!", payment)
}

func (h *PaymentHandler) Notification(c *gin.Context) {
	var req dto.MidtransCallbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Status(http.StatusBadRequest)
		return
	}

	ctx := c.Request.Context()

	err := h.service.HandleNotificationCallback(ctx, req)
	if err != nil {
		if serviceError, ok := err.(*appError.ServiceError); ok {
			log.Println(serviceError.Message)
			c.Status(serviceError.StatusCode)
			return
		}

		log.Println("Payment notification:", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	c.Status(http.StatusOK)
}

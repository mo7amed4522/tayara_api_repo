package payment

import (
	"context"
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/mo7amed4522/tayara_api/model/common/response"
	paymentReq "github.com/mo7amed4522/tayara_api/model/payment/request"
	"github.com/mo7amed4522/tayara_api/utils"
)

type PayoutApi struct{}

// PreparePayouts
//	@Tags		Payment
//	@Summary	Admin scans bookings and prepares payout records (eligible -> pending)
//	@Produce	application/json
//	@Success	200	{object}	response.Response
//	@Router		/api/v1/payment/payouts/prepare [post]
func (PayoutApi) PreparePayouts(c *gin.Context) {
	_, err := paymentService.PaymentServices.PreparePayouts()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("payouts prepared", c)
}

// PayAgent
//	@Tags		Payment
//	@Summary	Admin pays a pending payout for an eligible booking
//	@Produce	application/json
//	@Param		data	body		paymentReq.PayAgentReq	true	"payout payload"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/payment/payouts/pay [post]
func (PayoutApi) PayAgent(c *gin.Context) {
	adminID, ok := utils.GetPrincipalID(c, utils.PrincipalSystemAdmin)
	if !ok {
		response.FailWithMessage("unauthorized admin", c)
		return
	}
	var req paymentReq.PayAgentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	detail, err := paymentService.PaymentServices.PayAgent(context.Background(), adminID, req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(detail, c)
}

// ListAdminPayouts
//	@Tags		Payment
//	@Summary	Admin lists all payouts (paginated)
//	@Produce	application/json
//	@Param		data	query		paymentReq.PayoutPageReq	true	"page filter"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/payment/payouts [get]
func (PayoutApi) ListAdminPayouts(c *gin.Context) {
	var req paymentReq.PayoutPageReq
	_ = c.ShouldBindQuery(&req)
	// ceo + finance are the Casbin roles allowed on this route; both see every
	// payout, so the handler opts into ScopeAll explicitly.
	list, total, totalPage, err := paymentService.PaymentServices.ListPayouts(utils.ScopeForAll(), req)
	if err != nil {
		if errors.Is(err, utils.ErrUnscopedRead) {
			response.FailWithError(response.ForbiddenErr("forbidden: unscoped request"), c)
			return
		}
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{List: list, Total: total, TotalPage: totalPage, Page: req.Page, PageSize: req.PageSize}, "ok", c)
}

// ListAgentPayouts
//	@Tags		Payment
//	@Summary	Agent lists their own payouts (paginated)
//	@Produce	application/json
//	@Param		data	query		paymentReq.PayoutPageReq	true	"page filter"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/payment/payouts/manage [get]
func (PayoutApi) ListAgentPayouts(c *gin.Context) {
	scope, ok := utils.ScopeFromContext(c)
	if !ok || scope.Kind != utils.ScopeAgent {
		response.FailWithMessage("unauthorized agent", c)
		return
	}
	var req paymentReq.PayoutPageReq
	_ = c.ShouldBindQuery(&req)
	list, total, totalPage, err := paymentService.PaymentServices.ListPayouts(scope, req)
	if err != nil {
		if errors.Is(err, utils.ErrUnscopedRead) {
			response.FailWithError(response.ForbiddenErr("forbidden: unscoped request"), c)
			return
		}
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{List: list, Total: total, TotalPage: totalPage, Page: req.Page, PageSize: req.PageSize}, "ok", c)
}

// AgentEarnings
//	@Tags		Payment
//	@Summary	Agent views their earnings dashboard
//	@Produce	application/json
//	@Success	200	{object}	response.Response
//	@Router		/api/v1/payment/payouts/earnings [get]
func (PayoutApi) AgentEarnings(c *gin.Context) {
	agentID, ok := utils.GetPrincipalID(c, utils.PrincipalAgent)
	if !ok {
		response.FailWithMessage("unauthorized agent", c)
		return
	}
	out, err := paymentService.PaymentServices.AgentEarnings(agentID)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(out, c)
}

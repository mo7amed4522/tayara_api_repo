package engage

import (
	"errors"

	"github.com/gin-gonic/gin"
	commonReq "github.com/mo7amed4522/tayara_api/model/common/request"
	"github.com/mo7amed4522/tayara_api/model/common/response"
	engageReq "github.com/mo7amed4522/tayara_api/model/engage/request"
	"github.com/mo7amed4522/tayara_api/utils"
)

type NotificationApi struct{}

// ListNotifications
//
//	@Tags		Engage
//	@Summary	Admin lists notification log (all recipients, filterable)
//	@Produce	application/json
//	@Param		data	query		engageReq.NotificationPageReq	true	"filter"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/engage/admin/notifications [get]
func (NotificationApi) ListNotifications(c *gin.Context) {
	var req engageReq.NotificationPageReq
	_ = c.ShouldBindQuery(&req)
	// Admin route: admin-level listing over every recipient's notifications.
	list, total, totalPage, err := engageService.NotificationServices.ListNotifications(req, "", utils.ScopeForAll())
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

// ListMyNotifications
//
//	@Tags		Engage
//	@Summary	User lists their own notifications
//	@Produce	application/json
//	@Param		data	query		engageReq.NotificationPageReq	true	"filter"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/engage/notifications [get]
func (NotificationApi) ListMyNotifications(c *gin.Context) {
	scope, ok := utils.ScopeFromContext(c)
	if !ok || scope.Kind != utils.ScopeCustomer {
		response.FailWithMessage("unauthorized user", c)
		return
	}
	var req engageReq.NotificationPageReq
	_ = c.ShouldBindQuery(&req)
	list, total, totalPage, err := engageService.NotificationServices.ListNotifications(req, "user", scope)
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

// Resend
//
//	@Tags		Engage
//	@Summary	Admin resends a notification
//	@Produce	application/json
//	@Param		data	body		commonReq.GetById	true	"notification id"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/engage/admin/notifications/resend [post]
func (NotificationApi) Resend(c *gin.Context) {
	var req commonReq.GetById
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	rec, err := engageService.NotificationServices.Resend(uint(req.ID))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(rec, c)
}

// UpsertTemplate
//
//	@Tags		Engage
//	@Summary	Admin creates/updates a notification template
//	@Produce	application/json
//	@Param		data	body		engageReq.NotificationTemplateReq	true	"template payload"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/engage/admin/notification-templates [post]
func (NotificationApi) UpsertTemplate(c *gin.Context) {
	var req engageReq.NotificationTemplateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	tpl, err := engageService.NotificationServices.UpsertTemplate(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(tpl, c)
}

// ListTemplates
//
//	@Tags		Engage
//	@Summary	Admin lists all notification templates (design/moderate)
//	@Produce	application/json
//	@Param		page		query		int	false	"page number"	default(1)
//	@Param		pageSize	query		int	false	"page size"		default(10)
//	@Success	200			{object}	response.Response
//	@Router		/api/v1/engage/admin/notification-templates [get]
func (NotificationApi) ListTemplates(c *gin.Context) {
	var pageInfo commonReq.PageInfo
	if err := c.ShouldBindQuery(&pageInfo); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	list, total, totalPage, err := engageService.NotificationServices.ListTemplates(pageInfo.Page, pageInfo.PageSize)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if pageInfo.Page <= 0 {
		pageInfo.Page = 1
	}
	if pageInfo.PageSize <= 0 {
		pageInfo.PageSize = 10
	}
	response.OkWithDetailed(response.PageResult{List: list, Total: total, TotalPage: totalPage, Page: pageInfo.Page, PageSize: pageInfo.PageSize}, "ok", c)
}

// DeleteTemplate
//
//	@Tags		Engage
//	@Summary	Admin deletes a notification template
//	@Produce	application/json
//	@Param		query	query		commonReq.GetById	true	"template id"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/engage/admin/notification-templates [delete]
func (NotificationApi) DeleteTemplate(c *gin.Context) {
	var idReq commonReq.GetById
	if err := c.ShouldBindQuery(&idReq); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := engageService.NotificationServices.DeleteTemplate(idReq.Uint()); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("template deleted", c)
}

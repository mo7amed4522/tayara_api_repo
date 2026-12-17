package catalog

import (
	"github.com/gin-gonic/gin"
	catalogReq "github.com/mo7amed4522/tayara_api/model/catalog/request"
	commonReq "github.com/mo7amed4522/tayara_api/model/common/request"
	"github.com/mo7amed4522/tayara_api/model/common/response"
	"github.com/mo7amed4522/tayara_api/utils"
)

type CustomTripApi struct{}

// GetPublicTemplate
//
//	@Tags		Catalog
//	@Summary	Customer fetches the full custom-trip builder template for a destination country
//	@Produce	application/json
//	@Param		destinationCountryId	query		int	true	"destination country id"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/catalog/custom-trip/template [get]
func (CustomTripApi) GetPublicTemplate(c *gin.Context) {
	destinationCountryID := uint(utils.StringToInt(c.Query("destinationCountryId")))
	if destinationCountryID == 0 {
		response.FailWithMessage("destinationCountryId is required", c)
		return
	}
	tpl, err := catalogService.CustomTripCustomerServices.GetPublicTemplateByCountry(destinationCountryID)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(tpl, c)
}

// ListCountries
//
//	@Tags		Catalog
//	@Summary	Customer fetches the available destination countries
//	@Produce	application/json
//	@Success	200	{object}	response.Response
//	@Router		/api/v1/catalog/custom-trip/countries [get]
func (CustomTripApi) ListCountries(c *gin.Context) {
	list, err := catalogService.CustomTripCustomerServices.ListActiveCountries()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(list, c)
}

// ListDocumentTypes
//
//	@Tags		Catalog
//	@Summary	Customer fetches the available document types
//	@Produce	application/json
//	@Success	200	{object}	response.Response
//	@Router		/api/v1/catalog/custom-trip/document-types [get]
func (CustomTripApi) ListDocumentTypes(c *gin.Context) {
	list, err := catalogService.CustomTripCustomerServices.ListDocumentTypes()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(list, c)
}

// SubmitRequest
//
//	@Tags		Catalog
//	@Summary	Customer submits a custom-trip request from an agent template
//	@Produce	application/json
//	@Param		data	body		catalogReq.CustomTripCustomerRequestReq	true	"request payload"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/catalog/custom-trip/request [post]
func (CustomTripApi) SubmitRequest(c *gin.Context) {
	customerID, ok := utils.GetPrincipalID(c, utils.PrincipalCustomer)
	if !ok {
		response.FailWithMessage("unauthorized user", c)
		return
	}
	var req catalogReq.CustomTripCustomerRequestReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	ctr, err := catalogService.CustomTripCustomerServices.CreateCustomerRequest(customerID, req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(ctr, c)
}

// ListAgentRequests
//
//	@Tags		Catalog
//	@Summary	Agent lists custom-trip requests submitted to their templates
//	@Produce	application/json
//	@Param		page		query		int		false	"page number"	default(1)
//	@Param		pageSize	query		int		false	"page size"		default(10)
//	@Param		status		query		string	false	"filter by status"
//	@Success	200			{object}	response.Response
//	@Router		/api/v1/catalog/custom-trip/requests [get]
func (CustomTripApi) ListAgentRequests(c *gin.Context) {
	agentID, ok := utils.GetPrincipalID(c, utils.PrincipalAgent)
	if !ok {
		response.FailWithMessage("unauthorized agent", c)
		return
	}
	var req catalogReq.CustomTripRequestListReq
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	result, err := catalogService.CustomTripServices.ListRequests(agentID, req.Status, req.Page, req.PageSize)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List: result.Data, Total: result.Total, TotalPage: result.TotalPage,
		Page: result.Page, PageSize: result.PageSize,
	}, "ok", c)
}

// OfferRequest
//
//	@Tags		Catalog
//	@Summary	Agent accepts a custom-trip request and sets its final price
//	@Produce	application/json
//	@Param		data	body		catalogReq.CustomTripOfferReq	true	"offer payload"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/catalog/custom-trip/requests/offer [post]
func (CustomTripApi) OfferRequest(c *gin.Context) {
	agentID, ok := utils.GetPrincipalID(c, utils.PrincipalAgent)
	if !ok {
		response.FailWithMessage("unauthorized agent", c)
		return
	}
	var req catalogReq.CustomTripOfferReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	ctr, err := catalogService.CustomTripServices.OfferRequest(agentID, req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(ctr, c)
}

// CreateTemplate
//
//	@Tags		Catalog
//	@Summary	Agent creates a custom-trip builder template
//	@Produce	application/json
//	@Param		data	body		catalogReq.CustomTripTemplateReq	true	"template payload"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/catalog/templates [post]
func (CustomTripApi) CreateTemplate(c *gin.Context) {
	agentID, ok := utils.GetPrincipalID(c, utils.PrincipalAgent)
	if !ok {
		response.FailWithMessage("unauthorized agent", c)
		return
	}
	var req catalogReq.CustomTripTemplateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	tpl, err := catalogService.CustomTripServices.CreateTemplate(agentID, req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(tpl, c)
}

// UpdateTemplate
//
//	@Tags		Catalog
//	@Summary	Agent updates one of their own templates
//	@Produce	application/json
//	@Param		data	body		catalogReq.CustomTripTemplateReq	true	"template payload"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/catalog/templates [put]
func (CustomTripApi) UpdateTemplate(c *gin.Context) {
	agentID, ok := utils.GetPrincipalID(c, utils.PrincipalAgent)
	if !ok {
		response.FailWithMessage("unauthorized agent", c)
		return
	}
	var req catalogReq.CustomTripTemplateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	tpl, err := catalogService.CustomTripServices.UpdateTemplate(agentID, req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(tpl, c)
}

// ListOwnTemplates
//
//	@Tags		Catalog
//	@Summary	Agent lists their own custom-trip templates
//	@Produce	application/json
//	@Param		page		query		int	false	"page number"	default(1)
//	@Param		pageSize	query		int	false	"page size"		default(10)
//	@Success	200			{object}	response.Response
//	@Router		/api/v1/catalog/templates [get]
func (CustomTripApi) ListOwnTemplates(c *gin.Context) {
	agentID, ok := utils.GetPrincipalID(c, utils.PrincipalAgent)
	if !ok {
		response.FailWithMessage("unauthorized agent", c)
		return
	}
	var pageInfo commonReq.PageInfo
	if err := c.ShouldBindQuery(&pageInfo); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	result, err := catalogService.CustomTripServices.ListOwnTemplates(agentID, pageInfo.Page, pageInfo.PageSize)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List: result.Data, Total: result.Total, TotalPage: result.TotalPage,
		Page: result.Page, PageSize: result.PageSize,
	}, "ok", c)
}

// GetOwnTemplate
//
//	@Tags		Catalog
//	@Summary	Agent gets one of their own templates
//	@Produce	application/json
//	@Param		id	query		int	true	"template id"
//	@Success	200	{object}	response.Response
//	@Router		/api/v1/catalog/templates/detail [get]
func (CustomTripApi) GetOwnTemplate(c *gin.Context) {
	agentID, ok := utils.GetPrincipalID(c, utils.PrincipalAgent)
	if !ok {
		response.FailWithMessage("unauthorized agent", c)
		return
	}
	var idReq commonReq.GetById
	if err := c.ShouldBindQuery(&idReq); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	tpl, err := catalogService.CustomTripServices.GetOwnTemplate(agentID, uint(idReq.ID))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(tpl, c)
}

// DeleteTemplate
//
//	@Tags		Catalog
//	@Summary	Agent deletes one of their own templates
//	@Produce	application/json
//	@Param		id	query		int	true	"template id"
//	@Success	200	{object}	response.Response
//	@Router		/api/v1/catalog/templates [delete]
func (CustomTripApi) DeleteTemplate(c *gin.Context) {
	agentID, ok := utils.GetPrincipalID(c, utils.PrincipalAgent)
	if !ok {
		response.FailWithMessage("unauthorized agent", c)
		return
	}
	var idReq commonReq.GetById
	if err := c.ShouldBindQuery(&idReq); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := catalogService.CustomTripServices.DeleteTemplate(agentID, uint(idReq.ID)); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("template deleted", c)
}

package request

import commonReq "github.com/mo7amed4522/tayara_api/model/common/request"

// CustomerAgentDetailReq params for the customer agent detail page.
type CustomerAgentDetailReq struct {
	commonReq.PageInfo
	AgentID              uint  `json:"agentId" form:"agentId" binding:"required"`
	DestinationCountryID *uint `json:"destinationCountryId" form:"destinationCountryId"`
}

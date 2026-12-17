package booking

import (
	"time"

	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/model/common"
)

// CustomTripRequest a user's custom-trip builder request (CT- prefixed) that becomes a booking
// once converted/accepted. Single-country for MVP; required documents summarized as JSON.
// TemplateID is the agent's CustomTripTemplate the customer built the request from.
type CustomTripRequest struct {
	ID                       uint           `json:"id" gorm:"primarykey;comment:ID"`
	RequestCode              string         `json:"requestCode" form:"requestCode" gorm:"size:64;uniqueIndex;comment:CT- prefixed code"`
	TemplateID               uint           `json:"templateId" form:"templateId" gorm:"index;comment:Source custom-trip template ID"`
	UserID                   uint           `json:"userId" form:"userId" gorm:"index;comment:Requesting user ID"`
	AgentID                  uint           `json:"agentId" form:"agentId" gorm:"index;comment:Assigned agent ID"`
	DestinationCountryID     uint           `json:"destinationCountryId" form:"destinationCountryId" gorm:"index;comment:Destination country ID"`
	StartDate                *time.Time     `json:"startDate" form:"startDate" gorm:"comment:Requested start date"`
	EndDate                  *time.Time     `json:"endDate" form:"endDate" gorm:"comment:Requested end date"`
	TravelersCount           int            `json:"travelersCount" form:"travelersCount" gorm:"default:1;comment:Number of travelers"`
	HotelLevel               string         `json:"hotelLevel" form:"hotelLevel" gorm:"size:64;comment:Selected hotel category"`
	FlightClass              string         `json:"flightClass" form:"flightClass" gorm:"size:64;comment:Selected flight class"`
	Selections               common.JSONMap `json:"selections" form:"selections" gorm:"comment:Selected activities/itinerary/options"`
	Notes                    string         `json:"notes" form:"notes" gorm:"size:1000;comment:Customer notes"`
	EstimatedCost            int64          `json:"estimatedCost" form:"estimatedCost" gorm:"default:0;comment:Estimated cost, minor units"`
	FinalPrice               int64          `json:"finalPrice" form:"finalPrice" gorm:"default:0;comment:Agent-set final price, minor units"`
	PriceNotes               string         `json:"priceNotes" form:"priceNotes" gorm:"size:1000;comment:Agent offer notes"`
	OfferedAt                *time.Time     `json:"offeredAt" form:"offeredAt" gorm:"comment:Offer submitted at"`
	RequiredDocumentsSummary common.JSONMap `json:"requiredDocumentsSummary" form:"requiredDocumentsSummary" gorm:"comment:Required document summary"`
	Status                   string         `json:"status" form:"status" gorm:"size:32;index;default:pending;comment:Pending/status"`
	SubmittedAt              *time.Time     `json:"submittedAt" form:"submittedAt" gorm:"comment:Submitted at"`
	global.GVA_MODEL
}

func (CustomTripRequest) TableName() string { return "custom_trip_requests" }

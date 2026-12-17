package request

import (
	"github.com/mo7amed4522/tayara_api/model/common"
	commonReq "github.com/mo7amed4522/tayara_api/model/common/request"
)

type RequirementProfileReq struct {
	DocumentTypeID uint   `json:"documentTypeId"`
	TravelerField  string `json:"travelerField"`
	IsRequired     bool   `json:"isRequired"`
	Phase          string `json:"phase"` // before|after
	Notes          string `json:"notes"`
}

type SetRequirementProfilesReq struct {
	TemplateID uint                    `json:"templateId" binding:"required"`
	CountryID  uint                    `json:"countryId" binding:"required"`
	Profiles   []RequirementProfileReq `json:"profiles"`
}

type CustomTripCustomerRequestReq struct {
	TemplateID           uint           `json:"templateId" form:"templateId" binding:"required"`
	DestinationCountryID uint           `json:"destinationCountryId" form:"destinationCountryId"`
	StartDate            string         `json:"startDate" form:"startDate"` // YYYY-MM-DD or RFC3339
	EndDate              string         `json:"endDate" form:"endDate"`     // YYYY-MM-DD or RFC3339
	TravelersCount       int            `json:"travelersCount" form:"travelersCount"`
	HotelLevel           string         `json:"hotelLevel" form:"hotelLevel"`
	FlightClass          string         `json:"flightClass" form:"flightClass"`
	Selections           common.JSONMap `json:"selections" form:"selections"` // activities, itinerary, extras
	EstimatedCost        int64          `json:"estimatedCost" form:"estimatedCost"`
	Notes                string         `json:"notes" form:"notes"`
}

// CustomTripOfferReq agent accepts a custom-trip request and sets its final price (minor units).
type CustomTripOfferReq struct {
	RequestID  uint   `json:"requestId" binding:"required"`
	FinalPrice int64  `json:"finalPrice" binding:"required"`
	Notes      string `json:"notes"`
}

// CustomTripRequestListReq paginated listing of the agent's custom-trip requests.
type CustomTripRequestListReq struct {
	commonReq.PageInfo
	Status string `json:"status" form:"status"`
}

type CustomTripTemplateReq struct {
	ID                    uint           `json:"id"` // 0 on create
	Name                  string         `json:"name"`
	DestinationCountryIDs []uint         `json:"destinationCountryIDs"`
	DurationMinDays       int            `json:"durationMinDays"`
	DurationMaxDays       int            `json:"durationMaxDays"`
	TransportTypes        common.JSONMap `json:"transportTypes"`
	HotelLevels           common.JSONMap `json:"hotelLevels"`
	Activities            common.JSONMap `json:"activities"`
	VisaAddonsEnabled     bool           `json:"visaAddonsEnabled"`
	PricingLogicHidden    bool           `json:"pricingLogicHidden"`
	IsActive              bool           `json:"isActive"`
}

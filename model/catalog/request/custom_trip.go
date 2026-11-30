package request

import "github.com/mo7amed4522/tayara_api/model/common"

// RequirementProfileReq one dynamic document requirement for a template+country.
type RequirementProfileReq struct {
	DocumentTypeID uint   `json:"documentTypeId"`
	TravelerField  string `json:"travelerField"`
	IsRequired     bool   `json:"isRequired"`
	Phase          string `json:"phase"` // before|after
	Notes          string `json:"notes"`
}

// SetRequirementProfilesReq replaces a template+country's requirement profiles (agent-owned).
type SetRequirementProfilesReq struct {
	TemplateID uint                    `json:"templateId" binding:"required"`
	CountryID  uint                    `json:"countryId" binding:"required"`
	Profiles   []RequirementProfileReq `json:"profiles"`
}

// CustomTripCustomerRequestReq a customer's submitted custom-trip request, built from an agent template.
// TemplateID is authoritative: the agent, duration rules and supported countries are resolved server-side.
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

// CustomTripTemplateReq create/update payload for an agent's custom-trip builder configuration.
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

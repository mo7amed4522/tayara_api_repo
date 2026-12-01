package response

import (
	"time"

	"github.com/mo7amed4522/tayara_api/model/catalog"
	"github.com/mo7amed4522/tayara_api/model/common"
)

// CustomTripCountryView a supported destination country with display data for the mobile app.
type CustomTripCountryView struct {
	ID                  uint   `json:"id"`
	Code                string `json:"code"`
	NameEn              string `json:"nameEn"`
	NameAr              string `json:"nameAr"`
	Image               string `json:"image"`
	RequiresVisaFromUAE bool   `json:"requiresVisaFromUAE"`
}

// CustomTripRequirementView a required document/field for a destination, with its document type name.
type CustomTripRequirementView struct {
	ID             uint   `json:"id"`
	TemplateID     uint   `json:"templateId"`
	CountryID      uint   `json:"countryId"`
	DocumentTypeID uint   `json:"documentTypeId"`
	DocumentCode   string `json:"documentCode"`
	DocumentName   string `json:"documentName"`
	TravelerField  string `json:"travelerField"`
	IsRequired     bool   `json:"isRequired"`
	Phase          string `json:"phase"`
	Notes          string `json:"notes"`
}

// CustomTripTemplatePublic the active template an agent exposes to customers: template fields plus
// its supported countries (id/name/image) and the requirement profiles needed to submit a request.
type CustomTripTemplatePublic struct {
	CustomTripTemplateView
	Countries    []CustomTripCountryView     `json:"countries"`
	Requirements []CustomTripRequirementView `json:"requirements"`
}

// CustomTripTemplateView is the explicit response projection of catalog.CustomTripTemplate.
type CustomTripTemplateView struct {
	ID                 uint           `json:"id"`
	AgentID            uint           `json:"agentId"`
	Name               string         `json:"name"`
	DurationMinDays    int            `json:"durationMinDays"`
	DurationMaxDays    int            `json:"durationMaxDays"`
	TransportTypes     common.JSONMap `json:"transportTypes"`
	HotelLevels        common.JSONMap `json:"hotelLevels"`
	Activities         common.JSONMap `json:"activities"`
	VisaAddonsEnabled  bool           `json:"visaAddonsEnabled"`
	PricingLogicHidden bool           `json:"pricingLogicHidden"`
	IsActive           bool           `json:"isActive"`
	CreatedAt          time.Time      `json:"CreatedAt"`
	UpdatedAt          time.Time      `json:"UpdatedAt"`
}

// CustomTripTemplateViewFrom projects a template row into the response contract.
func CustomTripTemplateViewFrom(t catalog.CustomTripTemplate) CustomTripTemplateView {
	return CustomTripTemplateView{
		ID: t.ID, AgentID: t.AgentID, Name: t.Name, DurationMinDays: t.DurationMinDays,
		DurationMaxDays: t.DurationMaxDays, TransportTypes: t.TransportTypes,
		HotelLevels: t.HotelLevels, Activities: t.Activities,
		VisaAddonsEnabled: t.VisaAddonsEnabled, PricingLogicHidden: t.PricingLogicHidden,
		IsActive: t.IsActive, CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
	}
}

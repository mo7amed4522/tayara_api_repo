package response

import "github.com/mo7amed4522/tayara_api/model/catalog"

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
	catalog.CustomTripTemplate
	Countries    []CustomTripCountryView     `json:"countries"`
	Requirements []CustomTripRequirementView `json:"requirements"`
}

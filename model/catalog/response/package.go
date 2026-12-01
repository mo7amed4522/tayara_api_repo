package response

import (
	"time"

	"github.com/mo7amed4522/tayara_api/model/catalog"
	"github.com/mo7amed4522/tayara_api/model/common"
)

// PackageView is the explicit response projection of catalog.Package.
//
// A response struct is a contract; catalog.Package is the database. Embedding the model
// meant every column added to the table was silently published to every client of every
// package response. PackageView declares each field and its JSON tag on purpose, so a new
// column is invisible until someone adds it here.
type PackageView struct {
	ID                   uint           `json:"id"`
	PackageCode          string         `json:"packageCode"`
	AgentID              uint           `json:"agentId"`
	Type                 string         `json:"type"`
	Name                 string         `json:"name"`
	CoverImageURL        string         `json:"coverImageURL"`
	Description          string         `json:"description"`
	GalleryImages        common.JSONMap `json:"galleryImages"`
	DestinationCountryID uint           `json:"destinationCountryId"`
	CityID               *uint          `json:"cityId"`
	Location             string         `json:"location"`
	Category             string         `json:"category"`
	DaysDuration         int            `json:"daysDuration"`
	AvailabilityType     string         `json:"availabilityType"`
	DisplayPrice         int64          `json:"displayPrice"`
	EstimatedPrice       int64          `json:"estimatedPrice"`
	DiscountPercent      int64          `json:"discountPercent"`
	AvailableSeats       int            `json:"availableSeats"`
	NextDepartureDate    *time.Time     `json:"nextDepartureDate"`
	Status               string         `json:"status"`
	FlagIssueType        string         `json:"flagIssueType"`
	FlagDetails          string         `json:"flagDetails"`
	AdminNote            string         `json:"adminNote"`
	SubmittedAt          *time.Time     `json:"submittedAt"`
	ApprovedBy           *uint          `json:"approvedBy"`
	ApprovedAt           *time.Time     `json:"approvedAt"`
	StatusTour           string         `json:"statusTour"`
	TimeDisplay          string         `json:"timeDisplay"`
	Destination          string         `json:"destination"`
	OriginalPrice        int64          `json:"originalPrice"`
	PromoTag             string         `json:"promoTag"`
	CreatedAt            time.Time      `json:"CreatedAt"`
	UpdatedAt            time.Time      `json:"UpdatedAt"`
}

// PackageViewFrom projects a persistence row into the response contract. It copies field by
// field on purpose: a new column on catalog.Package does not reach the wire until it is added
// to PackageView and mapped here.
func PackageViewFrom(p catalog.Package) PackageView {
	return PackageView{
		ID:                   p.ID,
		PackageCode:          p.PackageCode,
		AgentID:              p.AgentID,
		Type:                 p.Type,
		Name:                 p.Name,
		CoverImageURL:        p.CoverImageURL,
		Description:          p.Description,
		GalleryImages:        p.GalleryImages,
		DestinationCountryID: p.DestinationCountryID,
		CityID:               p.CityID,
		Location:             p.Location,
		Category:             p.Category,
		DaysDuration:         p.DaysDuration,
		AvailabilityType:     p.AvailabilityType,
		DisplayPrice:         p.DisplayPrice,
		EstimatedPrice:       p.EstimatedPrice,
		DiscountPercent:      p.DiscountPercent,
		AvailableSeats:       p.AvailableSeats,
		NextDepartureDate:    p.NextDepartureDate,
		Status:               p.Status,
		FlagIssueType:        p.FlagIssueType,
		FlagDetails:          p.FlagDetails,
		AdminNote:            p.AdminNote,
		SubmittedAt:          p.SubmittedAt,
		ApprovedBy:           p.ApprovedBy,
		ApprovedAt:           p.ApprovedAt,
		StatusTour:           p.StatusTour,
		TimeDisplay:          p.TimeDisplay,
		Destination:          p.Destination,
		OriginalPrice:        p.OriginalPrice,
		PromoTag:             p.PromoTag,
		CreatedAt:            p.CreatedAt,
		UpdatedAt:            p.UpdatedAt,
	}
}

// PackageDetail package header + its child items (availability, hotels, activities, add-ons,
// required fields, document requirements, itinerary, includes, excludes, highlights).
type PackageDetail struct {
	PackageView
	Availability         []catalog.PackageAvailability        `json:"availability"`
	Hotels               []catalog.PackageHotel               `json:"hotels"`
	Activities           []catalog.PackageActivity            `json:"activities"`
	Addons               []catalog.PackageAddon               `json:"addons"`
	RequiredFields       []catalog.PackageRequiredField       `json:"requiredFields"`
	DocumentRequirements []catalog.PackageDocumentRequirement `json:"documentRequirements"`
	ItineraryDays        []catalog.ItineraryDay               `json:"itineraryDays"`
	Includes             []catalog.PackageInclusion           `json:"includes"`
	Excludes             []catalog.PackageExclusion           `json:"excludes"`
	Highlights           []catalog.PackageHighlight           `json:"highlights"`
}

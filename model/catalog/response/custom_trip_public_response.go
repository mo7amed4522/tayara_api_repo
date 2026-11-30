package response

import "time"

// CustomTripTransportOption one selectable transport/fare option shown in the builder.
// Prices are display units (not minor units) so the Flutter model can render them directly.
type CustomTripTransportOption struct {
	Type        string `json:"type"`
	Label       string `json:"label"`
	Price       int64  `json:"price"`
	Description string `json:"description"`
}

// CustomTripTransportOptions wraps the transport options to match the app's
// {"transportTypes": {"options": [...]}} shape.
type CustomTripTransportOptions struct {
	Options []CustomTripTransportOption `json:"options"`
}

// CustomTripHotelLevel one hotel category option with its nightly price.
type CustomTripHotelLevel struct {
	Level         int    `json:"level"`
	Label         string `json:"label"`
	PricePerNight int64  `json:"pricePerNight"`
	Description   string `json:"description"`
}

// CustomTripHotelLevels wraps the hotel levels to match {"hotelLevels": {"levels": [...]}}.
type CustomTripHotelLevels struct {
	Levels []CustomTripHotelLevel `json:"levels"`
}

// CustomTripActivityItem one bookable activity in the builder.
type CustomTripActivityItem struct {
	ID       uint   `json:"id"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Duration string `json:"duration"`
	Price    int64  `json:"price"`
	Image    string `json:"image"`
	Category string `json:"category"`
}

// CustomTripActivities wraps the activity list to match {"activities": {"items": [...]}}.
type CustomTripActivities struct {
	Items []CustomTripActivityItem `json:"items"`
}

// CustomTripAddOn an optional extra (transfer, insurance, rental) shown on the review step.
type CustomTripAddOn struct {
	ID       uint   `json:"id"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Price    int64  `json:"price"`
}

// CustomTripPopularDestination a destination teaser card (city + country + cover image).
type CustomTripPopularDestination struct {
	ID      uint   `json:"id"`
	Title   string `json:"title"`
	Country string `json:"country"`
	Image   string `json:"image"`
}

// CustomTripPublicDetail the full customer-facing custom-trip template: the agent's template
// fields plus countries, requirement profiles and the builder options (transport, hotels,
// activities, add-ons, popular destinations).
type CustomTripPublicDetail struct {
	ID                  uint                           `json:"id"`
	AgentID             uint                           `json:"agentId"`
	Name                string                         `json:"name"`
	DurationMinDays     int                            `json:"durationMinDays"`
	DurationMaxDays     int                            `json:"durationMaxDays"`
	TransportTypes      CustomTripTransportOptions     `json:"transportTypes"`
	HotelLevels         CustomTripHotelLevels          `json:"hotelLevels"`
	Activities          CustomTripActivities           `json:"activities"`
	AddOns              []CustomTripAddOn              `json:"addOns"`
	PopularDestinations []CustomTripPopularDestination `json:"popularDestinations"`
	Countries           []CustomTripCountryView        `json:"countries"`
	Requirements        []CustomTripRequirementView    `json:"requirements"`
	VisaAddonsEnabled   bool                           `json:"visaAddonsEnabled"`
	PricingLogicHidden  bool                           `json:"pricingLogicHidden"`
	IsActive            bool                           `json:"isActive"`
	CreatedAt           time.Time                      `json:"CreatedAt"`
	UpdatedAt           time.Time                      `json:"UpdatedAt"`
}

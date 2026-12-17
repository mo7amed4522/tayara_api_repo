package catalog

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mo7amed4522/tayara_api/constants"
	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/model/base"
	"github.com/mo7amed4522/tayara_api/model/booking"
	"github.com/mo7amed4522/tayara_api/model/catalog"
	catReq "github.com/mo7amed4522/tayara_api/model/catalog/request"
	catResp "github.com/mo7amed4522/tayara_api/model/catalog/response"
	"github.com/mo7amed4522/tayara_api/model/common"
	"github.com/mo7amed4522/tayara_api/utils"
)

// CustomTripCustomerServices serves the customer (mobile app) side of the custom-trip builder.
// The customer picks a destination country, not an agent: the template is looked up by the
// countries it supports and the agent is resolved from that template, so no agent
// authentication is required.
type CustomTripCustomerServices struct{}

// GetActiveTemplateByDestination returns the active custom-trip template that covers the given
// destination country, with its supported countries populated (id, code, name, image) and the
// requirement profiles (with document names) for that destination.
func (s CustomTripCustomerServices) GetActiveTemplateByDestination(destinationCountryID uint) (*catResp.CustomTripTemplatePublic, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	if destinationCountryID == 0 {
		return nil, errors.New("destinationCountryId is required")
	}

	templateIDs := global.GVA_DB.Model(&catalog.CustomTripTemplateCountry{}).
		Select("template_id").
		Where("country_id = ?", destinationCountryID)

	var tpl catalog.CustomTripTemplate
	err := global.GVA_DB.
		Preload("Countries").
		Preload("RequirementProfiles", "country_id = ?", destinationCountryID).
		Where("is_active = ?", true).
		Where("id IN (?)", templateIDs).
		Order("created_at desc").
		First(&tpl).Error
	if err != nil {
		return nil, errors.New("active template not found for this destination")
	}

	out := &catResp.CustomTripTemplatePublic{CustomTripTemplateView: catResp.CustomTripTemplateViewFrom(tpl)}

	// Country display data for the join rows (id/name/image), preserving template order.
	countryIDs := make([]uint, 0, len(tpl.Countries))
	for _, c := range tpl.Countries {
		countryIDs = append(countryIDs, c.CountryID)
	}
	var countries []base.Country
	if len(countryIDs) > 0 {
		if err := global.GVA_DB.Where("id IN ?", countryIDs).Find(&countries).Error; err != nil {
			return nil, err
		}
	}
	byCountry := make(map[uint]base.Country, len(countries))
	for _, c := range countries {
		byCountry[c.ID] = c
	}
	out.Countries = make([]catResp.CustomTripCountryView, 0, len(countryIDs))
	for _, id := range countryIDs {
		c, ok := byCountry[id]
		if !ok {
			continue
		}
		out.Countries = append(out.Countries, catResp.CustomTripCountryView{
			ID:                  c.ID,
			Code:                c.Code,
			NameEn:              c.NameEn,
			NameAr:              c.NameAr,
			Image:               c.FlagURL,
			RequiresVisaFromUAE: c.RequiresVisaFromUAE,
		})
	}

	// Document type names for the requirement profiles.
	docIDs := make([]uint, 0, len(tpl.RequirementProfiles))
	for _, p := range tpl.RequirementProfiles {
		if p.DocumentTypeID != 0 {
			docIDs = append(docIDs, p.DocumentTypeID)
		}
	}
	var docs []base.DocumentType
	if len(docIDs) > 0 {
		if err := global.GVA_DB.Where("id IN ?", docIDs).Find(&docs).Error; err != nil {
			return nil, err
		}
	}
	byDoc := make(map[uint]base.DocumentType, len(docs))
	for _, d := range docs {
		byDoc[d.ID] = d
	}
	out.Requirements = make([]catResp.CustomTripRequirementView, 0, len(tpl.RequirementProfiles))
	for _, p := range tpl.RequirementProfiles {
		d := byDoc[p.DocumentTypeID]
		out.Requirements = append(out.Requirements, catResp.CustomTripRequirementView{
			ID:             p.ID,
			TemplateID:     p.TemplateID,
			CountryID:      p.CountryID,
			DocumentTypeID: p.DocumentTypeID,
			DocumentCode:   d.Code,
			DocumentName:   d.Name,
			TravelerField:  p.TravelerField,
			IsRequired:     p.IsRequired,
			Phase:          p.Phase,
			Notes:          p.Notes,
		})
	}

	return out, nil
}

// ListActiveCountries returns the active countries the app can display (id, code, name, image).
func (s CustomTripCustomerServices) ListActiveCountries() ([]catResp.CustomTripCountryView, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	var rows []base.Country
	if err := global.GVA_DB.Where("is_active = ?", true).Order("name_en asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]catResp.CustomTripCountryView, 0, len(rows))
	for _, c := range rows {
		out = append(out, catResp.CustomTripCountryView{
			ID: c.ID, Code: c.Code, NameEn: c.NameEn, NameAr: c.NameAr,
			Image: c.FlagURL, RequiresVisaFromUAE: c.RequiresVisaFromUAE,
		})
	}
	return out, nil
}

// ListDocumentTypes returns the active platform document library (id, code, name, description).
func (s CustomTripCustomerServices) ListDocumentTypes() ([]base.DocumentType, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	var rows []base.DocumentType
	if err := global.GVA_DB.Where("is_active = ?", true).Order("name asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// GetPublicTemplateByCountry returns the enhanced customer-facing custom-trip template for a
// destination country: the agent's active template (resolved through the template<->country join),
// its countries/requirements, and the builder options the Flutter app renders (transports, hotels,
// activities, add-ons and popular destinations).
//
// Builder options are read from the template agent's own publicly visible (active) packages for
// the destination, so drafts, flagged packages and other agents' data never leak into the app.
// Static mock values are used only for options no seeded catalog row qualifies for.
func (s CustomTripCustomerServices) GetPublicTemplateByCountry(destinationCountryID uint) (*catResp.CustomTripPublicDetail, error) {
	public, err := s.GetActiveTemplateByDestination(destinationCountryID)
	if err != nil {
		return nil, err
	}
	tpl := public.CustomTripTemplateView

	detail := &catResp.CustomTripPublicDetail{
		ID:                 tpl.ID,
		AgentID:            tpl.AgentID,
		Name:               tpl.Name,
		DurationMinDays:    tpl.DurationMinDays,
		DurationMaxDays:    tpl.DurationMaxDays,
		Countries:          public.Countries,
		Requirements:       public.Requirements,
		VisaAddonsEnabled:  tpl.VisaAddonsEnabled,
		PricingLogicHidden: tpl.PricingLogicHidden,
		IsActive:           tpl.IsActive,
		CreatedAt:          tpl.CreatedAt,
		UpdatedAt:          tpl.UpdatedAt,
	}

	packageIDs := s.activePackageIDs(tpl.AgentID, destinationCountryID)
	detail.TransportTypes = buildTransportOptions(&tpl)
	detail.HotelLevels = s.buildHotelLevels(&tpl, packageIDs)
	detail.Activities = s.buildActivityItems(&tpl, packageIDs)
	detail.AddOns = s.buildAddOns(packageIDs)
	detail.PopularDestinations = s.buildPopularDestinations(&tpl, destinationCountryID)
	return detail, nil
}

// activePackageIDs returns the IDs of the template agent's active packages for the destination.
func (s CustomTripCustomerServices) activePackageIDs(agentID, destinationCountryID uint) []uint {
	if global.GVA_DB == nil || agentID == 0 || destinationCountryID == 0 {
		return nil
	}
	var ids []uint
	_ = global.GVA_DB.Model(&catalog.Package{}).
		Where("agent_id = ? AND destination_country_id = ? AND status = ?",
			agentID, destinationCountryID, constants.PackageStatusActive).
		Pluck("id", &ids).Error
	return ids
}

// buildTransportOptions maps the template's stored transport keys to priced fare options. There is
// no transport price table yet, so labels/prices come from the static builder defaults.
func buildTransportOptions(tpl *catResp.CustomTripTemplateView) catResp.CustomTripTransportOptions {
	transport := catResp.CustomTripTransportOptions{Options: []catResp.CustomTripTransportOption{}}
	seen := map[string]bool{}
	for _, key := range jsonStringList(tpl.TransportTypes, "options") {
		key = strings.ToLower(strings.TrimSpace(key))
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		transport.Options = append(transport.Options, mockTransportOptions(key)...)
	}
	if len(transport.Options) == 0 {
		transport.Options = mockTransportOptions("flight")
	}
	return transport
}

// buildHotelLevels maps the template's star levels to nightly prices taken from the agent's active
// packages for the destination; levels with no seeded hotel row fall back to the static defaults.
func (s CustomTripCustomerServices) buildHotelLevels(tpl *catResp.CustomTripTemplateView, packageIDs []uint) catResp.CustomTripHotelLevels {
	prices := map[int]int64{}
	if len(packageIDs) > 0 {
		var rows []catalog.PackageHotel
		_ = global.GVA_DB.
			Where("package_id IN ?", packageIDs).
			Order("price_per_night_est asc").
			Find(&rows).Error
		for _, r := range rows {
			if _, ok := prices[r.HotelStars]; !ok {
				prices[r.HotelStars] = r.PricePerNightEst / 100 // catalog money is stored in fils
			}
		}
	}

	hotels := catResp.CustomTripHotelLevels{Levels: []catResp.CustomTripHotelLevel{}}
	seenLevel := map[int]bool{}
	for _, level := range jsonIntList(tpl.HotelLevels, "levels") {
		if seenLevel[level] {
			continue
		}
		seenLevel[level] = true
		item := mockHotelLevel(level)
		if price, ok := prices[level]; ok && price > 0 {
			item.PricePerNight = price
		}
		hotels.Levels = append(hotels.Levels, item)
	}
	if len(hotels.Levels) == 0 {
		for _, level := range []int{3, 4, 5, 0} {
			hotels.Levels = append(hotels.Levels, mockHotelLevel(level))
		}
	}
	return hotels
}

// buildActivityItems maps the template's activity keys (e.g. ["pilgrimage","city"]) to full
// activity cards. Only activities belonging to the agent's active packages for the destination are
// considered; the static builder activity is used when none qualifies.
func (s CustomTripCustomerServices) buildActivityItems(tpl *catResp.CustomTripTemplateView, packageIDs []uint) catResp.CustomTripActivities {
	keys := jsonStringList(tpl.Activities, "items")
	out := catResp.CustomTripActivities{Items: make([]catResp.CustomTripActivityItem, 0, len(keys))}
	for _, key := range keys {
		mock := matchMockActivity(key)
		item := catResp.CustomTripActivityItem{
			ID:       mock.ID,
			Title:    mock.Title,
			Subtitle: mock.Subtitle,
			Duration: mock.Duration,
			Price:    mock.Price,
			Image:    mock.Image,
			Category: mock.Category,
		}
		if row, found := findBuilderActivity(packageIDs, key); found {
			if row.ID != 0 {
				item.ID = row.ID
			}
			if row.Title != "" {
				item.Title = row.Title
			}
			if row.ImageURL != "" {
				item.Image = row.ImageURL
			}
			if row.EstimatedCost > 0 {
				item.Price = row.EstimatedCost / 100
			}
		}
		out.Items = append(out.Items, item)
	}
	return out
}

// findBuilderActivity looks for an activity on the agent's public packages whose title matches the
// template's activity key.
func findBuilderActivity(packageIDs []uint, key string) (catalog.PackageActivity, bool) {
	key = strings.TrimSpace(key)
	if global.GVA_DB == nil || len(packageIDs) == 0 || key == "" {
		return catalog.PackageActivity{}, false
	}
	var rows []catalog.PackageActivity
	if err := global.GVA_DB.
		Where("package_id IN ? AND LOWER(title) LIKE ?", packageIDs, "%"+strings.ToLower(key)+"%").
		Order("id asc").
		Limit(1).
		Find(&rows).Error; err != nil || len(rows) == 0 {
		return catalog.PackageActivity{}, false
	}
	return rows[0], true
}

// buildAddOns returns the optional extras of the agent's active packages for the destination,
// falling back to the static builder add-ons when none is seeded.
func (s CustomTripCustomerServices) buildAddOns(packageIDs []uint) []catResp.CustomTripAddOn {
	out := []catResp.CustomTripAddOn{}
	if global.GVA_DB != nil && len(packageIDs) > 0 {
		var rows []catalog.PackageAddon
		_ = global.GVA_DB.
			Where("package_id IN ? AND active = ?", packageIDs, true).
			Order("id asc").
			Find(&rows).Error
		seen := map[string]bool{}
		for _, r := range rows {
			if r.AddonType == "" || seen[r.AddonType] {
				continue
			}
			seen[r.AddonType] = true
			title, subtitle := addonLabel(r.AddonType)
			out = append(out, catResp.CustomTripAddOn{
				ID: r.ID, Title: title, Subtitle: subtitle, Price: r.EstimatedPrice / 100,
			})
		}
	}
	if len(out) == 0 {
		out = mockAddOns()
	}
	return out
}

// buildPopularDestinations returns the top 4 destinations from the template agent's active
// packages for the country (highest display price first), falling back to static teaser cards
// only when nothing qualifies.
func (s CustomTripCustomerServices) buildPopularDestinations(tpl *catResp.CustomTripTemplateView, destinationCountryID uint) []catResp.CustomTripPopularDestination {
	out := []catResp.CustomTripPopularDestination{}
	if global.GVA_DB != nil && tpl.AgentID != 0 && destinationCountryID != 0 {
		var countryName string
		var country base.Country
		if err := global.GVA_DB.Where("id = ?", destinationCountryID).First(&country).Error; err == nil {
			countryName = country.NameEn
		}
		var pkgs []catalog.Package
		_ = global.GVA_DB.
			Where("agent_id = ? AND destination_country_id = ? AND status = ?",
				tpl.AgentID, destinationCountryID, constants.PackageStatusActive).
			Order("display_price desc").
			Limit(4).
			Find(&pkgs).Error
		seen := map[string]bool{}
		for _, p := range pkgs {
			title := firstNonEmptyValue(p.Location, p.Destination, p.Name)
			if title == "" || seen[title] {
				continue
			}
			seen[title] = true
			out = append(out, catResp.CustomTripPopularDestination{
				ID: p.ID, Title: title, Country: countryName, Image: p.CoverImageURL,
			})
		}
	}
	if len(out) == 0 {
		out = mockPopularDestinations()
	}
	return out
}

// mockTransportOptions returns the priced fares for one stored transport key.
func mockTransportOptions(key string) []catResp.CustomTripTransportOption {
	switch key {
	case "flight", "plane", "air":
		return []catResp.CustomTripTransportOption{
			{Type: "flight", Label: "Economy Class", Price: 450, Description: "Standard seating & service"},
			{Type: "flight", Label: "Business Class", Price: 1200, Description: "Premium comfort & dining"},
		}
	case "bus", "coach":
		return []catResp.CustomTripTransportOption{{Type: "bus", Label: "Air-Conditioned Coach", Price: 120, Description: "Comfortable group travel"}}
	case "train", "rail":
		return []catResp.CustomTripTransportOption{{Type: "train", Label: "Train", Price: 80, Description: "Scenic rail journey"}}
	case "car", "private_car", "transfer":
		return []catResp.CustomTripTransportOption{{Type: "car", Label: "Private Car", Price: 200, Description: "Chauffeur-driven transfers"}}
	case "cruise", "ferry", "yacht", "boat":
		return []catResp.CustomTripTransportOption{{Type: key, Label: humanizeKeyword(key), Price: 250, Description: "Water transfer & sightseeing"}}
	default:
		return []catResp.CustomTripTransportOption{{Type: key, Label: humanizeKeyword(key), Price: 150, Description: "Available for this trip"}}
	}
}

// mockHotelLevel returns the default priced hotel category for a star level (0 == luxury resort).
func mockHotelLevel(level int) catResp.CustomTripHotelLevel {
	switch level {
	case 3:
		return catResp.CustomTripHotelLevel{Level: 3, Label: "3-Star Hotels", PricePerNight: 150, Description: "Comfortable accommodation"}
	case 4:
		return catResp.CustomTripHotelLevel{Level: 4, Label: "4-Star Hotels", PricePerNight: 220, Description: "Premium comfort & amenities"}
	case 5:
		return catResp.CustomTripHotelLevel{Level: 5, Label: "5-Star Hotels", PricePerNight: 350, Description: "Luxury experience"}
	case 0:
		return catResp.CustomTripHotelLevel{Level: 0, Label: "Luxury Resorts", PricePerNight: 550, Description: "Ultimate luxury & service"}
	default:
		return catResp.CustomTripHotelLevel{
			Level: level, Label: fmt.Sprintf("%d-Star Hotels", level),
			PricePerNight: int64(100 + level*40), Description: "Comfortable accommodation",
		}
	}
}

// addonLabel turns a stored add-on type into a display title/subtitle.
func addonLabel(addonType string) (string, string) {
	switch addonType {
	case "airport_transfer":
		return "Airport Transfer", "Private car service"
	case "travel_insurance":
		return "Travel Insurance", "Comprehensive coverage"
	case "car_rental":
		return "Car Rental", "3 days economy car"
	case "tour_guide":
		return "Local Tour Guide", "Licensed guide for your trip"
	case "photographer":
		return "Photographer", "Capture your journey"
	case "pocket_wifi":
		return "Pocket WiFi", "Stay connected on the go"
	case "vip_transfer":
		return "VIP Transfer", "Premium chauffeured transfer"
	default:
		return humanizeKeyword(addonType), "Optional add-on"
	}
}

// The static builder fallbacks below are only used for options the seeded catalog has no row for.

type mockActivity struct {
	ID       uint
	Title    string
	Subtitle string
	Duration string
	Price    int64
	Image    string
	Category string
}

var mockActivities = []mockActivity{
	{1, "Pyramids of Giza Tour", "Explore the ancient wonders", "4 hours", 95, "https://images.unsplash.com/photo-1503177119275-0aa32b3a9368?auto=format&fit=crop&w=800&q=80", "Cultural"},
	{2, "Egyptian Museum", "Ancient artifacts & treasures", "3 hours", 75, "https://images.unsplash.com/photo-1553913861-c0fddf2619ee?auto=format&fit=crop&w=800&q=80", "Cultural"},
	{3, "Hot Air Balloon Ride", "Sunrise flight over the Nile", "2 hours", 180, "https://images.unsplash.com/photo-1507608616759-54f48f0af0ee?auto=format&fit=crop&w=800&q=80", "Adventure"},
	{4, "Desert Safari", "Dunes, camels & Bedouin dinner", "6 hours", 120, "https://images.unsplash.com/photo-1509316785289-025f5b846b35?auto=format&fit=crop&w=800&q=80", "Adventure"},
	{5, "Nile Dinner Cruise", "Dinner & live entertainment on the Nile", "3 hours", 85, "https://images.unsplash.com/photo-1548013146-72479768bada?auto=format&fit=crop&w=800&q=80", "Leisure"},
	{6, "Khan el-Khalili", "Historic bazaar shopping", "2 hours", 65, "https://images.unsplash.com/photo-1512632578888-169bbbc64f33?auto=format&fit=crop&w=800&q=80", "Shopping"},
	{7, "Egyptian Cooking Class", "Learn local recipes with a chef", "3 hours", 55, "https://images.unsplash.com/photo-1556910103-1c02745aae4d?auto=format&fit=crop&w=800&q=80", "Food"},
}

// matchMockActivity finds the builder activity matching a template activity key. When nothing
// matches, a placeholder activity keyed to the template value is returned (default price 95).
func matchMockActivity(key string) mockActivity {
	norm := strings.ToLower(strings.TrimSpace(key))
	for _, a := range mockActivities {
		if strings.Contains(strings.ToLower(a.Title), norm) || strings.Contains(norm, strings.ToLower(a.Title)) {
			return a
		}
	}
	for _, a := range mockActivities {
		for _, word := range strings.Fields(strings.ToLower(a.Title)) {
			if len(word) > 3 && strings.Contains(norm, word) {
				return a
			}
		}
	}
	return mockActivity{
		ID:       0,
		Title:    humanizeKeyword(key),
		Subtitle: "Curated experience for your trip",
		Duration: "Half day",
		Price:    95,
		Image:    "https://images.unsplash.com/photo-1488646953014-85cb44e25828?auto=format&fit=crop&w=800&q=80",
		Category: "General",
	}
}

// mockAddOns are the optional extras offered when the agent's packages seed none.
func mockAddOns() []catResp.CustomTripAddOn {
	return []catResp.CustomTripAddOn{
		{ID: 1, Title: "Airport Transfer", Subtitle: "Private car service", Price: 35},
		{ID: 2, Title: "Travel Insurance", Subtitle: "Comprehensive coverage", Price: 49},
		{ID: 3, Title: "Car Rental", Subtitle: "3 days economy car", Price: 89},
	}
}

// mockPopularDestinations are the destination teasers used only when the agent has no active
// packages for the country.
func mockPopularDestinations() []catResp.CustomTripPopularDestination {
	return []catResp.CustomTripPopularDestination{
		{ID: 1, Title: "Cairo", Country: "Egypt", Image: "https://images.unsplash.com/photo-1572252009286-268acec5ca0a?auto=format&fit=crop&w=800&q=80"},
		{ID: 2, Title: "Bali", Country: "Indonesia", Image: "https://images.unsplash.com/photo-1537996194471-e657df975ab4?auto=format&fit=crop&w=800&q=80"},
		{ID: 3, Title: "Rome", Country: "Italy", Image: "https://images.unsplash.com/photo-1552832230-c0197dd311b5?auto=format&fit=crop&w=800&q=80"},
		{ID: 4, Title: "Tokyo", Country: "Japan", Image: "https://images.unsplash.com/photo-1540959733332-eab4deabeeaf?auto=format&fit=crop&w=800&q=80"},
	}
}

// jsonStringList reads a string list stored under key in a template JSONMap, ignoring other shapes.
func jsonStringList(m common.JSONMap, key string) []string {
	if m == nil {
		return nil
	}
	raw, ok := m[key]
	if !ok {
		return nil
	}
	switch list := raw.(type) {
	case []interface{}:
		out := make([]string, 0, len(list))
		for _, item := range list {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, s)
			}
		}
		return out
	case []string:
		return list
	case string:
		if strings.TrimSpace(list) != "" {
			return []string{list}
		}
	}
	return nil
}

// jsonIntList reads an integer list stored under key in a template JSONMap (JSON numbers arrive
// as float64; ints are accepted for programmatically built maps).
func jsonIntList(m common.JSONMap, key string) []int {
	if m == nil {
		return nil
	}
	raw, ok := m[key]
	if !ok {
		return nil
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil
	}
	out := make([]int, 0, len(list))
	for _, item := range list {
		switch v := item.(type) {
		case float64:
			out = append(out, int(v))
		case int:
			out = append(out, v)
		case int64:
			out = append(out, int(v))
		}
	}
	return out
}

// humanizeKeyword turns a stored key ("private_car", "city") into a display label ("Private Car",
// "City").
func humanizeKeyword(key string) string {
	key = strings.TrimSpace(strings.NewReplacer("_", " ", "-", " ").Replace(key))
	if key == "" {
		return "Option"
	}
	words := strings.Fields(strings.ToLower(key))
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}

func firstNonEmptyValue(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// CreateCustomerRequest validates the agent's template (exists + active), checks the selected
// country/dates against the template's rules, snapshots the required documents and stores the
// customer's selections as a pending request. AgentID is derived from the template, never the body.
func (s CustomTripCustomerServices) CreateCustomerRequest(customerID uint, req catReq.CustomTripCustomerRequestReq) (*booking.CustomTripRequest, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	if customerID == 0 {
		return nil, errors.New("unauthorized customer")
	}
	if req.TemplateID == 0 {
		return nil, errors.New("templateId is required")
	}
	if req.EstimatedCost < 0 {
		return nil, errors.New("estimatedCost must not be negative")
	}

	var tpl catalog.CustomTripTemplate
	if err := global.GVA_DB.
		Preload("Countries").
		Where("id = ? AND is_active = ?", req.TemplateID, true).
		First(&tpl).Error; err != nil {
		return nil, errors.New("active template not found")
	}

	// Destination must be one of the template's supported countries.
	supported := make([]uint, 0, len(tpl.Countries))
	for _, c := range tpl.Countries {
		supported = append(supported, c.CountryID)
	}
	countryID := req.DestinationCountryID
	if countryID == 0 && len(supported) == 1 {
		countryID = supported[0]
	}
	if countryID == 0 {
		return nil, errors.New("destinationCountryId is required")
	}
	if len(supported) > 0 && !containsUint(supported, countryID) {
		return nil, errors.New("destination country is not supported by this template")
	}

	start, end, err := parseCustomTripDates(req.StartDate, req.EndDate)
	if err != nil {
		return nil, err
	}
	if start != nil && end != nil {
		if end.Before(*start) {
			return nil, errors.New("endDate must be after startDate")
		}
		days := int(end.Sub(*start).Hours()/24) + 1
		if tpl.DurationMinDays > 0 && days < tpl.DurationMinDays {
			return nil, errors.New("duration is below the template minimum")
		}
		if tpl.DurationMaxDays > 0 && days > tpl.DurationMaxDays {
			return nil, errors.New("duration exceeds the template maximum")
		}
	}

	travelers := req.TravelersCount
	if travelers <= 0 {
		travelers = 1
	}

	selections := req.Selections
	if selections == nil {
		selections = common.JSONMap{}
	}

	summary, err := s.requirementSnapshot(tpl.ID, countryID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	ctr := &booking.CustomTripRequest{
		RequestCode:              utils.NextCode(constants.CodePrefixCustomTrip),
		TemplateID:               tpl.ID,
		UserID:                   customerID,
		AgentID:                  tpl.AgentID,
		DestinationCountryID:     countryID,
		StartDate:                start,
		EndDate:                  end,
		TravelersCount:           travelers,
		HotelLevel:               req.HotelLevel,
		FlightClass:              req.FlightClass,
		Selections:               selections,
		Notes:                    req.Notes,
		EstimatedCost:            req.EstimatedCost,
		RequiredDocumentsSummary: summary,
		Status:                   "pending",
		SubmittedAt:              &now,
	}
	if err := global.GVA_DB.Create(ctr).Error; err != nil {
		return nil, err
	}
	return ctr, nil
}

// requirementSnapshot stores the template's requirement profiles for the chosen country so the
// customer's request keeps the document list it was created against.
func (s CustomTripCustomerServices) requirementSnapshot(templateID, countryID uint) (common.JSONMap, error) {
	var profiles []catalog.CustomTripRequirementProfile
	if err := global.GVA_DB.
		Where("template_id = ? AND country_id = ?", templateID, countryID).
		Order("phase asc, id asc").
		Find(&profiles).Error; err != nil {
		return nil, err
	}
	items := make([]interface{}, 0, len(profiles))
	for _, p := range profiles {
		var doc base.DocumentType
		_ = global.GVA_DB.Where("id = ?", p.DocumentTypeID).First(&doc).Error
		items = append(items, map[string]interface{}{
			"countryId":      p.CountryID,
			"documentTypeId": p.DocumentTypeID,
			"documentCode":   doc.Code,
			"documentName":   doc.Name,
			"travelerField":  p.TravelerField,
			"isRequired":     p.IsRequired,
			"phase":          p.Phase,
		})
	}
	return common.JSONMap{"items": items}, nil
}

// parseCustomTripDates accepts empty strings (nil dates), YYYY-MM-DD, or RFC3339 timestamps.
func parseCustomTripDates(startRaw, endRaw string) (*time.Time, *time.Time, error) {
	start, err := parseCustomTripDate(startRaw)
	if err != nil {
		return nil, nil, errors.New("invalid startDate")
	}
	end, err := parseCustomTripDate(endRaw)
	if err != nil {
		return nil, nil, errors.New("invalid endDate")
	}
	return start, end, nil
}

func parseCustomTripDate(raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	for _, layout := range []string{"2006-01-02", time.RFC3339} {
		if t, err := time.Parse(layout, raw); err == nil {
			return &t, nil
		}
	}
	return nil, errors.New("invalid date")
}

func containsUint(list []uint, v uint) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

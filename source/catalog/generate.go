package catalog

import (
	"fmt"
	"time"

	catmodel "github.com/mo7amed4522/tayara_api/model/catalog"
	"github.com/mo7amed4522/tayara_api/model/common"
	"github.com/mo7amed4522/tayara_api/source/seedkit"
	"gorm.io/gorm"
)

// catalogDestination is one generated package. Codes continue the PK-10xx series used by the
// hand-written hero packages (PK-1001..PK-1030), so bookings/ads/reviews that reference a code
// keep resolving.
type catalogDestination struct {
	Code     string
	Name     string
	Country  string // base_country.code
	City     string // base_city.name
	Category string
	Type     string // inbound|outbound
	Status   string
	Days     int
	Price    int64 // minor units (fils)
}

// catalogDestinations adds 30 more packages on top of the hero set, covering every seeded region
// so the catalog has enough rows for region/category/price/duration filters.
var catalogDestinations = []catalogDestination{
	{"PK-1031", "Santorini Sunset Escape", "GR", "Santorini", "honeymoon", "outbound", "active", 5, 780000},
	{"PK-1032", "Mykonos Beach Week", "GR", "Mykonos", "beach", "outbound", "active", 6, 690000},
	{"PK-1033", "Prague Old Town", "CZ", "Prague", "cultural", "outbound", "active", 4, 420000},
	{"PK-1034", "Vienna Imperial Weekend", "AT", "Vienna", "cultural", "outbound", "active", 5, 560000},
	{"PK-1035", "Budapest Thermal Spa", "HU", "Budapest", "wellness", "outbound", "active", 4, 380000},
	{"PK-1036", "Amsterdam Canals & Museums", "NL", "Amsterdam", "city_break", "outbound", "active", 4, 520000},
	{"PK-1037", "Lisbon & Porto Discovery", "PT", "Lisbon", "cultural", "outbound", "active", 6, 610000},
	{"PK-1038", "Marrakesh Souks & Riads", "MA", "Marrakesh", "cultural", "outbound", "active", 4, 340000},
	{"PK-1039", "Cape Town Explorer", "ZA", "Cape Town", "adventure", "outbound", "active", 7, 820000},
	{"PK-1040", "Mombasa Beach & Safari", "KE", "Mombasa", "safari", "outbound", "pending_approval", 6, 700000},
	{"PK-1041", "Colombo & Kandy Heritage", "LK", "Colombo", "cultural", "outbound", "active", 6, 430000},
	{"PK-1042", "Kathmandu Himalaya Trek", "NP", "Kathmandu", "adventure", "outbound", "active", 8, 620000},
	{"PK-1043", "Maldives Overwater Dream", "MV", "Malé", "honeymoon", "outbound", "active", 6, 1520000},
	{"PK-1044", "Bali Wellness Retreat", "ID", "Bali", "wellness", "outbound", "active", 5, 470000},
	{"PK-1045", "Singapore City Lights", "SG", "Singapore", "city_break", "outbound", "active", 4, 580000},
	{"PK-1046", "Kuala Lumpur & Penang", "MY", "Kuala Lumpur", "city_break", "outbound", "active", 5, 410000},
	{"PK-1047", "Hanoi & Halong Bay", "VN", "Hanoi", "adventure", "outbound", "active", 5, 420000},
	{"PK-1048", "Ho Chi Minh Street Food", "VN", "Ho Chi Minh City", "cultural", "outbound", "draft", 4, 350000},
	{"PK-1049", "Seoul K-Culture Week", "KR", "Seoul", "city_break", "outbound", "active", 6, 740000},
	{"PK-1050", "Beijing & The Great Wall", "CN", "Beijing", "cultural", "outbound", "active", 6, 690000},
	{"PK-1051", "Tbilisi & Batumi Family", "GE", "Tbilisi", "family", "outbound", "active", 6, 310000},
	{"PK-1052", "Baku Old & Modern", "AZ", "Baku", "cultural", "outbound", "active", 5, 290000},
	{"PK-1053", "Samarkand Silk Road", "UZ", "Samarkand", "cultural", "outbound", "active", 7, 540000},
	{"PK-1054", "Almaty Mountain Escape", "KZ", "Almaty", "adventure", "outbound", "flagged", 5, 450000},
	{"PK-1055", "Amman & Dead Sea Retreat", "JO", "Amman", "wellness", "outbound", "active", 4, 330000},
	{"PK-1056", "Beirut Food & Nightlife", "LB", "Beirut", "city_break", "outbound", "active", 4, 360000},
	{"PK-1057", "Cairo & The Pyramids", "EG", "Cairo", "cultural", "outbound", "active", 4, 300000},
	{"PK-1058", "Aswan & Abu Simbel", "EG", "Aswan", "cultural", "outbound", "active", 5, 400000},
	{"PK-1059", "Doha Modern Heritage", "QA", "Doha", "city_break", "inbound", "active", 3, 260000},
	{"PK-1060", "Muscat & Wahiba Sands", "OM", "Muscat", "adventure", "inbound", "active", 4, 310000},
}

func tourLabel(category string) string {
	switch category {
	case "cultural":
		return "Cultural Tour"
	case "beach":
		return "Beach & Resort"
	case "adventure":
		return "Adventure Tour"
	case "honeymoon":
		return "Luxury Honeymoon"
	case "family":
		return "Family Holiday"
	case "wellness":
		return "Wellness Retreat"
	case "safari":
		return "Safari & Wildlife"
	case "cruise":
		return "Cruise"
	case "ski":
		return "Winter Tour"
	case "city_break":
		return "City Tour"
	case "religious":
		return "Pilgrimage"
	case "luxury":
		return "Luxury Tour"
	default:
		return "Holiday Package"
	}
}

func promoFor(i int) string {
	promos := []string{"Save 5%", "Save 8%", "Save 10%", "Limited Time", "Best Seller", "Early Bird", "Family Deal", "Premium Pick"}
	return promos[i%len(promos)]
}

// seedGeneratedCatalog writes 30 additional packages and then a complete, consistent child graph
// (availability, hotels, activities, add-ons, required fields, document requirements, views,
// itinerary, highlights, inclusions, exclusions) for EVERY package in the table. Running the
// child pass over all packages guarantees no package is a dead end in the detail screen.
func seedGeneratedCatalog(db *gorm.DB) error {
	now := time.Now()
	agents := []uint{
		agentIDByEmail(db, "hello@desertsafari.ae"),
		agentIDByEmail(db, "book@luxurytravel.ae"),
		agentIDByEmail(db, "partners@emiratestravel.ae"),
	}
	agentIDs := make([]uint, 0, len(agents))
	for _, a := range agents {
		if a != 0 {
			agentIDs = append(agentIDs, a)
		}
	}
	if len(agentIDs) == 0 {
		return nil
	}

	approvedAt := now.Add(-360 * time.Hour)
	packages := make([]catmodel.Package, 0, len(catalogDestinations))
	for i, d := range catalogDestinations {
		city := cityIDByName(db, d.City)
		p := catmodel.Package{
			PackageCode:          d.Code,
			AgentID:              agentIDs[i%len(agentIDs)],
			Type:                 d.Type,
			Name:                 d.Name,
			CoverImageURL:        seedkit.Wide(d.Name),
			Description:          fmt.Sprintf("%d days in %s: curated stays, transfers and hand-picked experiences.", d.Days, d.City),
			GalleryImages:        common.JSONMap{"images": []string{seedkit.Image(d.Name + " 1"), seedkit.Image(d.Name + " 2"), seedkit.Image(d.Name + " 3")}},
			DestinationCountryID: countryByCode(db, d.Country),
			CityID:               uintPtrIfSet(city),
			Location:             d.City,
			Category:             d.Category,
			DaysDuration:         d.Days,
			AvailabilityType:     "open_calendar",
			DisplayPrice:         d.Price,
			EstimatedPrice:       d.Price - d.Price*4/100,
			DiscountPercent:      int64(300 + (i%4)*100),
			AvailableSeats:       8 + (i*3)%40,
			Status:               d.Status,
			StatusTour:           tourLabel(d.Category),
			TimeDisplay:          fmt.Sprintf("%d Days / %d Nights", d.Days, d.Days-1),
			Destination:          d.City,
			OriginalPrice:        d.Price,
			PromoTag:             promoFor(i),
			NextDepartureDate:    seedkit.Days(now, 7+(i%45)),
		}
		if d.Status == "fixed_dates" {
			p.AvailabilityType = "fixed_dates"
		}
		switch d.Status {
		case "active":
			p.ApprovedBy = seedkit.UintPtr(1)
			p.ApprovedAt = &approvedAt
		case "pending_approval":
			p.SubmittedAt = &now
			p.NextDepartureDate = nil
		case "flagged":
			p.FlagIssueType = "price_mismatch"
			p.FlagDetails = "Display price differs from the estimated component cost by more than 10%."
			p.NextDepartureDate = nil
		default: // draft
			p.NextDepartureDate = nil
		}
		packages = append(packages, p)
	}
	if err := db.Create(&packages).Error; err != nil {
		return err
	}
	return seedCatalogChildrenForAll(db, now)
}

// catalogRow is the projection the child generator needs for every package.
type catalogRow struct {
	ID                   uint
	PackageCode          string
	Name                 string
	Category             string
	Type                 string
	Location             string
	DaysDuration         int
	DisplayPrice         int64
	DestinationCountryID uint
}

// seedCatalogChildrenForAll builds the package detail graph for every package row currently in
// the database (hero + generated), so counts stay proportional to the catalog.
func seedCatalogChildrenForAll(db *gorm.DB, now time.Time) error {
	var rows []catalogRow
	if err := db.Table("catalog_package").
		Select("id, package_code, name, category, type, location, days_duration, display_price, destination_country_id").
		Order("id asc").Scan(&rows).Error; err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}

	var userIDs []uint
	_ = db.Table("bx_user_profile").Order("id asc").Pluck("id", &userIDs).Error

	docTypes := []uint{
		docTypeID(db, "passport_copy"),
		docTypeID(db, "personal_photo"),
		docTypeID(db, "travel_insurance"),
		docTypeID(db, "vaccination_certificate"),
	}

	avail := make([]catmodel.PackageAvailability, 0, len(rows)*2)
	hotels := make([]catmodel.PackageHotel, 0, len(rows)*3)
	activities := make([]catmodel.PackageActivity, 0, len(rows)*3)
	addons := make([]catmodel.PackageAddon, 0, len(rows)*2)
	fields := make([]catmodel.PackageRequiredField, 0, len(rows)*3)
	docReqs := make([]catmodel.PackageDocumentRequirement, 0, len(rows)*2)
	views := make([]catmodel.PackageView, 0, len(rows)*4)
	highlights := make([]catmodel.PackageHighlight, 0, len(rows)*4)
	includes := make([]catmodel.PackageInclusion, 0, len(rows)*3)
	excludes := make([]catmodel.PackageExclusion, 0, len(rows)*2)
	days := make([]catmodel.ItineraryDay, 0, len(rows)*4)

	highlightPool := []string{"Expert local guide", "4-star central hotels", "Airport transfers", "Daily breakfast", "Small group", "Free cancellation", "24/7 concierge", "Flexible payment"}
	dayTitles := []string{"Arrival & welcome", "City highlights", "Experience day", "Free day & departure"}

	for i, r := range rows {
		nights := r.DaysDuration - 1
		if nights < 1 {
			nights = 1
		}
		plan := r.PackageCode + " " + r.Location

		avail = append(avail,
			catmodel.PackageAvailability{
				PackageID: r.ID, StartDate: seedkit.Days(now, 5+(i%30)), EndDate: seedkit.Days(now, 35+(i%30)*3),
				IsFixedGroup: false, Notes: "Open calendar — daily departures",
			},
			catmodel.PackageAvailability{
				PackageID: r.ID, StartDate: seedkit.Days(now, 12+(i%20)), EndDate: seedkit.Days(now, 90+(i%20)),
				IsFixedGroup: true, MaxSeats: seedkit.IntPtr(10 + (i*3)%30), Notes: "Guaranteed group departure",
			},
		)

		for star := 3; star <= 5; star++ {
			nightly := (r.DisplayPrice / int64(maxInt(nights, 1))) / 3
			hotels = append(hotels, catmodel.PackageHotel{
				PackageID: r.ID, HotelStars: star,
				RoomType:         roomTypeFor(star),
				OptionName:       fmt.Sprintf("%s %d-Star %s", r.Location, star, roomTypeFor(star)),
				PricePerNightEst: nightly * int64(star-2),
				IncludeInPackage: star == 3,
				Nights:           nights,
				SortOrder:        10 + star,
			})
		}

		activities = append(activities,
			catmodel.PackageActivity{PackageID: r.ID, Title: r.Location + " City Walk", ImageURL: seedkit.Image(plan + " city walk"), EstimatedCost: 6500, IncludeInPackage: true, SortOrder: 20},
			catmodel.PackageActivity{PackageID: r.ID, Title: r.Location + " Food Tour", ImageURL: seedkit.Image(plan + " food tour"), EstimatedCost: 5500, IncludeInPackage: false, SortOrder: 21},
			catmodel.PackageActivity{PackageID: r.ID, Title: r.Location + " Sunset Cruise", ImageURL: seedkit.Image(plan + " sunset cruise"), EstimatedCost: 9000, IncludeInPackage: false, SortOrder: 22},
		)

		addons = append(addons,
			catmodel.PackageAddon{PackageID: r.ID, AddonType: "airport_transfer", EstimatedPrice: 4500, PriceModel: "fixed", Active: true},
			catmodel.PackageAddon{PackageID: r.ID, AddonType: "travel_insurance", EstimatedPrice: 5900, PriceModel: "per_traveler", Active: true},
		)

		fields = append(fields,
			catmodel.PackageRequiredField{PackageID: r.ID, FieldCode: "passport_copy", IsAgentSelectable: true, IsAdminLocked: true, IsRequired: true, SortOrder: 1},
			catmodel.PackageRequiredField{PackageID: r.ID, FieldCode: "dob", IsAgentSelectable: true, IsAdminLocked: false, IsRequired: true, SortOrder: 2},
			catmodel.PackageRequiredField{PackageID: r.ID, FieldCode: "emergency_contact", IsAgentSelectable: true, IsAdminLocked: false, IsRequired: false, SortOrder: 3},
		)

		if len(docTypes) > 0 && docTypes[0] != 0 {
			docReqs = append(docReqs, catmodel.PackageDocumentRequirement{
				PackageID: r.ID, DocumentTypeID: docTypes[0],
				IsRequired: true, RequiredAfter: "payment", Notes: "Passport valid for 6 months",
			})
		}
		if len(docTypes) > 1 && docTypes[1] != 0 {
			docReqs = append(docReqs, catmodel.PackageDocumentRequirement{
				PackageID: r.ID, DocumentTypeID: docTypes[1],
				IsRequired: false, IsOptional: true, RequiredAfter: "booking",
			})
		}

		for v := 0; v < 4; v++ {
			var uid *uint
			if len(userIDs) > 0 {
				uid = seedkit.UintPtr(userIDs[(i*4+v)%len(userIDs)])
			}
			views = append(views, catmodel.PackageView{
				PackageID: r.ID, UserID: uid,
				ViewDate: seedkit.Days(now, -(v * 2)),
				IP:       fmt.Sprintf("10.%d.%d.%d", 20+i%200, 10+v, 1+(i%250)),
				Session:  []string{"web", "mobile", "ios", "android"}[v],
			})
		}

		for h := 0; h < 4; h++ {
			highlights = append(highlights, catmodel.PackageHighlight{
				PackageID: r.ID, Name: highlightPool[(i+h)%len(highlightPool)], SortOrder: 10 + h,
			})
		}

		includes = append(includes,
			catmodel.PackageInclusion{PackageID: r.ID, Category: "Accommodation", ItemText: fmt.Sprintf("%d nights at a %s hotel", nights, "4-star"), SortOrder: 10},
			catmodel.PackageInclusion{PackageID: r.ID, Category: "Meals", ItemText: "Daily breakfast", SortOrder: 11},
			catmodel.PackageInclusion{PackageID: r.ID, Category: "Tours", ItemText: "Guided " + r.Location + " highlights", SortOrder: 12},
		)
		excludes = append(excludes,
			catmodel.PackageExclusion{PackageID: r.ID, ItemText: "International flights", SortOrder: 10},
			catmodel.PackageExclusion{PackageID: r.ID, ItemText: "Personal expenses and tips", SortOrder: 11},
		)

		d := r.DaysDuration
		if d > 4 {
			d = 4
		}
		if d < 1 {
			d = 1
		}
		for n := 1; n <= d; n++ {
			title := fmt.Sprintf("Day %d: %s", n, dayTitles[(n-1)%len(dayTitles)])
			days = append(days, catmodel.ItineraryDay{
				PackageID: r.ID, DayNumber: n, Title: title,
				Description: fmt.Sprintf("%s in %s", dayTitles[(n-1)%len(dayTitles)], r.Location),
				SortOrder:   n,
			})
		}
	}

	if err := db.Create(&avail).Error; err != nil {
		return err
	}
	if err := db.Create(&hotels).Error; err != nil {
		return err
	}
	if err := db.Create(&activities).Error; err != nil {
		return err
	}
	if err := db.Create(&addons).Error; err != nil {
		return err
	}
	if err := db.Create(&fields).Error; err != nil {
		return err
	}
	if len(docReqs) > 0 {
		if err := db.Create(&docReqs).Error; err != nil {
			return err
		}
	}
	if err := db.Create(&views).Error; err != nil {
		return err
	}
	if err := db.Create(&highlights).Error; err != nil {
		return err
	}
	if err := db.Create(&includes).Error; err != nil {
		return err
	}
	if err := db.Create(&excludes).Error; err != nil {
		return err
	}
	if err := db.Create(&days).Error; err != nil {
		return err
	}

	// Itinerary items need their day IDs, so they are written in a second pass.
	items := make([]catmodel.ItineraryItem, 0, len(days)*2)
	for i, d := range days {
		items = append(items,
			catmodel.ItineraryItem{ItineraryDayID: d.ID, Time: "09:00", Title: "Morning activity", Description: "Guided morning program", SortOrder: 1},
			catmodel.ItineraryItem{ItineraryDayID: d.ID, Time: "19:00", Title: "Dinner", Description: "Dinner at a recommended local restaurant", SortOrder: 2},
		)
		_ = i
	}
	if len(items) == 0 {
		return nil
	}
	return db.Create(&items).Error
}

func roomTypeFor(star int) string {
	switch star {
	case 5:
		return "suite"
	case 4:
		return "double"
	default:
		return "double"
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

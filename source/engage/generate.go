package engage

import (
	"fmt"
	"time"

	engmodel "github.com/mo7amed4522/tayara_api/model/engage"
	"github.com/mo7amed4522/tayara_api/source/seedkit"
	"gorm.io/gorm"
)

type engageBooking struct {
	ID        uint
	UserID    uint
	AgentID   uint
	PackageID *uint
	Status    string
}

type engageUser struct {
	ID       uint
	FullName string
}

type engagePackage struct {
	ID       uint
	Name     string
	Category string
}

var reviewTexts = []string{
	"Amazing trip, everything ran exactly as planned.",
	"Great value for money and a very responsive agent.",
	"Hotels were excellent; the transfers were on time.",
	"The guide was outstanding and the itinerary was well paced.",
	"Good experience overall — would book again.",
	"Smooth booking process from request to tickets.",
	"Beautiful destination, slightly rushed on day three.",
	"Perfect honeymoon; the private dinner was a highlight.",
	"Family friendly and easy for the kids.",
	"Communication could be faster, but the trip itself was great.",
}

var notifEvents = []string{
	"booking_request", "price_confirmed", "payment_success", "offer_expiring",
	"payout", "refund", "docs_requested", "booking_issued",
}

// seedGeneratedEngagement expands reviews, notifications, ad creatives/clicks, wishlists, shares,
// coupons, device tokens and package↔topic links so every engagement surface has 50+ rows and the
// filters (status, placement, rating, topic) return varied data.
func seedGeneratedEngagement(db *gorm.DB, now time.Time) error {
	var users []engageUser
	if err := db.Table("bx_user_profile").Select("id, full_name").Order("id asc").Scan(&users).Error; err != nil {
		return err
	}
	var pkgs []engagePackage
	if err := db.Table("catalog_package").Select("id, name, category").Order("id asc").Scan(&pkgs).Error; err != nil {
		return err
	}
	var bookings []engageBooking
	if err := db.Table("bookings").
		Select("id, user_id, agent_id, package_id, booking_status").
		Where("booking_status IN ?", []string{"completed", "issued_ready", "booking_confirmed", "processing"}).
		Order("id asc").Scan(&bookings).Error; err != nil {
		return err
	}
	if len(users) == 0 || len(pkgs) == 0 {
		return nil
	}

	// ── Reviews (60) ────────────────────────────────────────────────────────
	reviews := make([]engmodel.Review, 0, 60)
	for i := 0; i < 60; i++ {
		u := users[i%len(users)]
		p := pkgs[(i*5)%len(pkgs)]
		agent := seedkit.UintPtr(1 + uint(i%3))
		status := "active"
		if i%11 == 0 {
			status = "disabled"
		}
		r := engmodel.Review{
			UserID: u.ID, AgentID: agent, PackageID: seedkit.UintPtr(p.ID),
			Rating:       3 + i%3,
			ReviewText:   reviewTexts[i%len(reviewTexts)],
			ReviewStatus: status,
		}
		if len(bookings) > 0 {
			b := bookings[i%len(bookings)]
			r.BookingID = b.ID
			r.UserID = b.UserID
			if b.AgentID != 0 {
				r.AgentID = seedkit.UintPtr(b.AgentID)
			}
			if b.PackageID != nil {
				r.PackageID = b.PackageID
			}
		}
		reviews = append(reviews, r)
	}
	if err := db.Create(&reviews).Error; err != nil {
		return err
	}

	// ── Notifications (60) ──────────────────────────────────────────────────
	var agentIDs []uint
	_ = db.Table("dx_agent_profile").Where("status = ?", "active").Order("id asc").Pluck("id", &agentIDs).Error
	notifications := make([]engmodel.Notification, 0, 60)
	for i := 0; i < 60; i++ {
		event := notifEvents[i%len(notifEvents)]
		recipientType := "user"
		var recipientID uint
		if event == "booking_request" || event == "payout" {
			recipientType = "agent"
			if len(agentIDs) > 0 {
				recipientID = agentIDs[i%len(agentIDs)]
			}
		} else {
			recipientID = users[i%len(users)].ID
		}
		channel := "push"
		if i%4 == 0 {
			channel = "email"
		}
		status := "sent"
		if i%9 == 0 {
			status = "pending"
		}
		notifications = append(notifications, engmodel.Notification{
			NotificationCode: fmt.Sprintf("NT-%d", 7101+i),
			EventType:        event,
			RecipientType:    recipientType,
			RecipientID:      recipientID,
			Channel:          channel,
			Status:           status,
			Title:            fmt.Sprintf("%s notification", event),
			Body:             fmt.Sprintf("Demo %s event for %s #%d", event, recipientType, recipientID),
			ImageURL:         seedkit.Thumb(event + " notification"),
		})
	}
	if err := db.Create(&notifications).Error; err != nil {
		return err
	}

	// ── Ad creatives (24) ───────────────────────────────────────────────────
	placements := []string{"home_top_banner", "explore_top_banner"}
	adStatuses := []string{"active", "active", "scheduled", "disabled", "expired"}
	redirects := []string{"packages_by_destination", "single_agent_packages", "agents_by_destination"}
	ads := make([]engmodel.AdCreative, 0, 24)
	for i := 0; i < 24; i++ {
		p := pkgs[(i*7)%len(pkgs)]
		status := adStatuses[i%len(adStatuses)]
		start := seedkit.Days(now, -10)
		end := seedkit.Days(now, 20)
		if status == "scheduled" {
			start, end = seedkit.Days(now, 3), seedkit.Days(now, 30)
		}
		if status == "expired" {
			start, end = seedkit.Days(now, -60), seedkit.Days(now, -20)
		}
		ad := engmodel.AdCreative{
			AdCode:          fmt.Sprintf("AD-%d", 5101+i),
			Title:           p.Name,
			Placement:       placements[i%len(placements)],
			Status:          status,
			DisplayOrder:    1 + i%4,
			StartDatetime:   start,
			EndDatetime:     end,
			BannerImageURL:  seedkit.Banner(p.Name + " banner"),
			OverlayTitle:    p.Name,
			OverlaySubtitle: "From AED " + fmt.Sprintf("%d", 1900+i*120),
			CtaLabel:        []string{"Explore", "View deals", "Book now"}[i%3],
			RedirectType:    redirects[i%len(redirects)],
			Impressions:     int64(500 + i*137),
			Clicks:          int64(20 + i*7),
			CreatedBy:       uint(1 + i%2),
		}
		switch ad.RedirectType {
		case "packages_by_destination":
			if pkg, ok := pkgCountry(db, p.ID); ok {
				ad.TargetCountryID = seedkit.UintPtr(pkg)
			}
		case "single_agent_packages":
			ad.TargetPackageID = seedkit.UintPtr(p.ID)
			ad.TargetAgentID = seedkit.UintPtr(1 + uint(i%3))
		case "agents_by_destination":
			if pkg, ok := pkgCountry(db, p.ID); ok {
				ad.TargetCountryID = seedkit.UintPtr(pkg)
			}
			ad.TargetAgentID = seedkit.UintPtr(1 + uint(i%3))
		}
		ads = append(ads, ad)
	}
	if err := db.Create(&ads).Error; err != nil {
		return err
	}

	// ── Ad clicks (120) ─────────────────────────────────────────────────────
	var adIDs []uint
	_ = db.Table("engage_ad_creative").Order("id asc").Pluck("id", &adIDs).Error
	clicks := make([]engmodel.AdClick, 0, 120)
	for i := 0; i < 120 && len(adIDs) > 0; i++ {
		clicks = append(clicks, engmodel.AdClick{
			AdID:       adIDs[i%len(adIDs)],
			UserID:     seedkit.UintPtr(users[i%len(users)].ID),
			SourcePage: []string{"home", "explore", "search", "package_detail"}[i%4],
		})
	}
	if len(clicks) > 0 {
		if err := db.Create(&clicks).Error; err != nil {
			return err
		}
	}

	// ── Wishlist (100, unique user+package) ─────────────────────────────────
	wishlist := make([]engmodel.Wishlist, 0, 100)
	seen := map[string]bool{}
	var existingWish []engmodel.Wishlist
	if err := db.Select("user_id, package_id").Find(&existingWish).Error; err != nil {
		return err
	}
	for _, w := range existingWish {
		seen[fmt.Sprintf("%d-%d", w.UserID, w.PackageID)] = true
	}
	for i := 0; i < len(users)*8 && len(wishlist) < 100; i++ {
		u := users[i%len(users)]
		p := pkgs[(i*3)%len(pkgs)]
		key := fmt.Sprintf("%d-%d", u.ID, p.ID)
		if seen[key] {
			continue
		}
		seen[key] = true
		wishlist = append(wishlist, engmodel.Wishlist{UserID: u.ID, PackageID: p.ID})
	}
	if len(wishlist) > 0 {
		if err := db.Create(&wishlist).Error; err != nil {
			return err
		}
	}

	// ── Shares (60) ─────────────────────────────────────────────────────────
	channels := []string{"whatsapp", "instagram", "facebook", "x", "copy_link"}
	shares := make([]engmodel.Share, 0, 60)
	shareSeen := map[string]bool{}
	var existingShares []engmodel.Share
	if err := db.Select("user_id, package_id, channel").Find(&existingShares).Error; err != nil {
		return err
	}
	for _, s := range existingShares {
		shareSeen[fmt.Sprintf("%d-%d-%s", s.UserID, s.PackageID, s.Channel)] = true
	}
	for i := 0; i < len(users)*8 && len(shares) < 60; i++ {
		s := engmodel.Share{
			UserID:    users[i%len(users)].ID,
			PackageID: pkgs[(i*2)%len(pkgs)].ID,
			Channel:   channels[(i/len(users))%len(channels)],
			SharedAt:  seedkit.Days(now, -(i % 45)),
		}
		key := fmt.Sprintf("%d-%d-%s", s.UserID, s.PackageID, s.Channel)
		if shareSeen[key] {
			continue
		}
		shareSeen[key] = true
		shares = append(shares, s)
	}
	if len(shares) > 0 {
		if err := db.Create(&shares).Error; err != nil {
			return err
		}
	}

	// ── Coupons (30) ────────────────────────────────────────────────────────
	coupons := make([]engmodel.Coupon, 0, 30)
	for i := 0; i < 30; i++ {
		c := engmodel.Coupon{
			Code:      fmt.Sprintf("TAYARA%02d", i+1),
			Value:     int64(2500 + i*500),
			Status:    []string{"active", "active", "used", "expired"}[i%4],
			ValidFrom: seedkit.Days(now, -30),
			ValidTo:   seedkit.Days(now, 60),
		}
		if i%3 == 0 {
			c.UserID = seedkit.UintPtr(users[i%len(users)].ID)
		}
		if c.Status == "expired" {
			c.ValidFrom = seedkit.Days(now, -120)
			c.ValidTo = seedkit.Days(now, -30)
		}
		coupons = append(coupons, c)
	}
	if err := db.Create(&coupons).Error; err != nil {
		return err
	}

	// ── Device tokens (40) ──────────────────────────────────────────────────
	tokens := make([]engmodel.DeviceToken, 0, 40)
	for i := 0; i < 40; i++ {
		tokens = append(tokens, engmodel.DeviceToken{
			UserID:   users[i%len(users)].ID,
			Token:    fmt.Sprintf("fcm-gen-%04d", i+1),
			Platform: []string{"ios", "android"}[i%2],
			IsActive: i%10 != 0,
		})
	}
	if err := db.Create(&tokens).Error; err != nil {
		return err
	}

	// ── Package ↔ topic links ───────────────────────────────────────────────
	var topics []engmodel.ExploreTopic
	if err := db.Select("id, code").Order("id asc").Find(&topics).Error; err != nil {
		return err
	}
	topicByCode := make(map[string]uint, len(topics))
	for _, t := range topics {
		topicByCode[t.Code] = t.ID
	}
	existing := map[string]bool{}
	var links []engmodel.PackageTopic
	if err := db.Select("package_id, topic_id").Find(&links).Error; err != nil {
		return err
	}
	for _, l := range links {
		existing[fmt.Sprintf("%d-%d", l.PackageID, l.TopicID)] = true
	}
	newLinks := make([]engmodel.PackageTopic, 0, len(pkgs)*2)
	for _, p := range pkgs {
		for _, code := range topicsForCategory(p.Category) {
			tid, ok := topicByCode[code]
			if !ok {
				continue
			}
			key := fmt.Sprintf("%d-%d", p.ID, tid)
			if existing[key] {
				continue
			}
			existing[key] = true
			newLinks = append(newLinks, engmodel.PackageTopic{
				PackageID: p.ID, TopicID: tid, AddedBy: 1, AddedAt: now.Add(-24 * time.Hour),
			})
		}
	}
	if len(newLinks) == 0 {
		return nil
	}
	return db.Create(&newLinks).Error
}

func topicsForCategory(category string) []string {
	switch category {
	case "adventure", "safari", "ski":
		return []string{"adventure", "friends"}
	case "beach":
		return []string{"family", "honeymoon"}
	case "cultural", "religious":
		return []string{"cultural"}
	case "honeymoon":
		return []string{"honeymoon", "luxury"}
	case "family":
		return []string{"family"}
	case "wellness":
		return []string{"luxury", "cultural"}
	case "cruise", "luxury":
		return []string{"luxury"}
	case "city_break":
		return []string{"cultural", "friends"}
	default:
		return []string{"cultural"}
	}
}

// pkgCountry resolves the destination country of a package for ad targeting.
func pkgCountry(db *gorm.DB, packageID uint) (uint, bool) {
	var r struct{ DestinationCountryID uint }
	if err := db.Table("catalog_package").
		Select("destination_country_id").Where("id = ?", packageID).Scan(&r).Error; err != nil {
		return 0, false
	}
	if r.DestinationCountryID == 0 {
		return 0, false
	}
	return r.DestinationCountryID, true
}

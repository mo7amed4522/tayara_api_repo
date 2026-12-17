package booking

import (
	"fmt"
	"time"

	bookingmodel "github.com/mo7amed4522/tayara_api/model/booking"
	"github.com/mo7amed4522/tayara_api/model/common"
	"github.com/mo7amed4522/tayara_api/source/seedkit"
	"gorm.io/gorm"
)

// generatedBookingStatuses is the status rotation used by the generated bookings. Every lifecycle
// state (plus the two terminals) appears, so admin/agent filters and dashboards all have rows.
var generatedBookingStatuses = []string{
	"completed", "docs_pending", "processing", "awaiting_payment", "agent_reviewing",
	"price_confirmed", "payment_authorized", "docs_submitted", "issued_ready", "cancelled",
	"refunded", "requested", "paid_confirmed", "docs_pending_correction", "booking_confirmed",
}

// paymentStatusFor keeps the three booking axes (lifecycle / payment / KYC) coherent.
func paymentStatusFor(status string) string {
	switch status {
	case "completed", "processing", "issued_ready", "docs_pending", "docs_submitted",
		"docs_pending_correction", "booking_confirmed", "paid_confirmed":
		return "captured"
	case "awaiting_payment", "payment_authorized":
		return "authorized"
	case "cancelled":
		return "cancelled"
	case "refunded":
		return "refunded"
	default:
		return "pending"
	}
}

func kycStatusFor(status string) string {
	switch status {
	case "cancelled", "refunded":
		return "approved"
	case "completed", "processing", "issued_ready", "booking_confirmed", "paid_confirmed":
		return "approved"
	case "docs_pending", "docs_submitted", "docs_pending_correction":
		return "pending"
	default:
		return "not_submitted"
	}
}

// historyChain returns the lifecycle transitions that lead to status (in order).
func historyChain(status string) [][2]string {
	steps := [][2]string{
		{"", "requested"},
		{"requested", "agent_reviewing"},
		{"agent_reviewing", "price_confirmed"},
		{"price_confirmed", "payment_authorized"},
		{"payment_authorized", "docs_pending"},
		{"docs_pending", "docs_submitted"},
		{"docs_submitted", "booking_confirmed"},
		{"booking_confirmed", "processing"},
		{"processing", "issued_ready"},
		{"issued_ready", "completed"},
	}
	note := map[string]string{
		"requested":          "Request submitted",
		"agent_reviewing":    "Agent opened the request",
		"price_confirmed":    "Final price offer accepted",
		"payment_authorized": "Payment authorized",
		"docs_pending":       "Payment captured, documents requested",
		"docs_submitted":     "Traveler documents submitted",
		"booking_confirmed":  "Documents verified by agent",
		"processing":         "Agent processing the booking",
		"issued_ready":       "Tickets and vouchers issued",
		"completed":          "Trip completed",
	}

	target := status
	switch status {
	case "cancelled":
		return [][2]string{{"requested", "cancelled"}}
	case "refunded":
		return [][2]string{
			{"requested", "price_confirmed"},
			{"price_confirmed", "paid_confirmed"},
			{"paid_confirmed", "refunded"},
		}
	case "paid_confirmed":
		return [][2]string{
			{"requested", "agent_reviewing"},
			{"agent_reviewing", "price_confirmed"},
			{"price_confirmed", "paid_confirmed"},
		}
	case "docs_pending_correction":
		return append(steps[:5], [2]string{"docs_pending", "docs_pending_correction"})
	}
	out := make([][2]string, 0, len(steps))
	for _, s := range steps {
		out = append(out, s)
		if s[1] == target {
			return out
		}
	}
	_ = note
	return out
}

type genUser struct {
	ID       uint
	FullName string
	Email    string
}

type genAgent struct {
	ID                uint
	CommissionPercent int64
}

type genPackage struct {
	ID                   uint
	PackageCode          string
	DisplayPrice         int64
	DestinationCountryID uint
	DaysDuration         int
}

var travelerSurnames = []string{"Al Mansouri", "Haddad", "Rahman", "Karim", "Nasser", "Farouk", "Siddiqui", "Hassan", "Bakr", "Yilmaz"}
var travelerFirstNames = []string{"Sara", "Omar", "Noor", "Lina", "Yousef", "Amina", "Zaid", "Hala", "Tariq", "Maya"}

// seedGeneratedBookings adds 120 more bookings (BK-6101..BK-6220) covering the full lifecycle, and
// builds their dependent rows: travelers, offers, status history, SLA timers, traveler/booking
// documents, disputes, audit logs and custom-trip requests.
func seedGeneratedBookings(db *gorm.DB, now time.Time) error {
	var users []genUser
	if err := db.Table("bx_user_profile").
		Select("id, full_name, email").Order("id asc").Scan(&users).Error; err != nil {
		return err
	}
	var agents []genAgent
	if err := db.Table("dx_agent_profile").
		Select("id, commission_percent").
		Where("status = ?", "active").Order("id asc").Scan(&agents).Error; err != nil {
		return err
	}
	var packages []genPackage
	if err := db.Table("catalog_package").
		Select("id, package_code, display_price, destination_country_id, days_duration").
		Where("status = ?", "active").Order("id asc").Scan(&packages).Error; err != nil {
		return err
	}
	if len(users) == 0 || len(agents) == 0 || len(packages) == 0 {
		// Dependencies are not seeded (partial boot); the hand-written hero bookings still apply.
		return nil
	}

	const total = 120
	bookings := make([]bookingmodel.Booking, 0, total)
	type plan struct {
		code       string
		user       genUser
		agent      genAgent
		pkg        *genPackage
		status     string
		travelers  int
		gross      int64
		discount   int64
		net        int64
		commission int64
		fee        int64
		start      *time.Time
		end        *time.Time
	}
	plans := make([]plan, 0, total)

	for i := 0; i < total; i++ {
		status := generatedBookingStatuses[i%len(generatedBookingStatuses)]
		u := users[i%len(users)]
		a := agents[i%len(agents)]
		p := &packages[(i*3)%len(packages)]
		travelers := 1 + i%3

		gross := p.DisplayPrice * int64(travelers)
		discount := seedkit.MoneyPercentOf(gross, int64(300+(i%3)*200))
		net := gross - discount
		commission := seedkit.MoneyPercentOf(net, a.CommissionPercent)
		fee := seedkit.MoneyPercentOf(net, 230)

		start := seedkit.Days(now, -20+i*2)
		end := seedkit.Days(now, -20+i*2+p.DaysDuration)
		if status == "awaiting_payment" || status == "agent_reviewing" || status == "requested" || status == "price_confirmed" {
			start = seedkit.Days(now, 20+i)
			end = seedkit.Days(now, 20+i+p.DaysDuration)
		}

		plans = append(plans, plan{
			code: fmt.Sprintf("BK-%d", 6101+i), user: u, agent: a, pkg: p, status: status,
			travelers: travelers, gross: gross, discount: discount, net: net,
			commission: commission, fee: fee, start: start, end: end,
		})

		b := bookingmodel.Booking{
			BookingCode:          fmt.Sprintf("BK-%d", 6101+i),
			UserID:               u.ID,
			AgentID:              a.ID,
			PackageID:            &p.ID,
			Type:                 "package",
			BookingStatus:        status,
			PaymentStatus:        paymentStatusFor(status),
			KYCStatus:            kycStatusFor(status),
			AmountGross:          gross,
			DiscountPercent:      int64(300 + (i%3)*200),
			DiscountAmount:       discount,
			CommissionPercent:    a.CommissionPercent,
			CommissionAmount:     commission,
			StripeFee:            fee,
			AgentShare:           net - fee - commission,
			Currency:             "AED",
			DestinationCountryID: p.DestinationCountryID,
			StartDate:            start,
			EndDate:              end,
			TravelerCount:        travelers,
			SelectedActivities:   common.JSONMap{"items": []string{"City Walk", "Sunset Cruise"}},
			Notes:                "Generated demo booking for dashboard and filter coverage.",
			RequestedAt:          seedkit.Days(now, -(40 - i%25)),
			PriceConfirmedAt:     seedkit.Days(now, -(39 - i%25)),
			PaidAt:               seedkit.Days(now, -(38 - i%25)),
			CapturedAt:           seedkit.Days(now, -(38 - i%25)),
			ConfirmedAt:          seedkit.Days(now, -(36 - i%25)),
		}
		switch status {
		case "cancelled":
			b.CancellationReason = "Traveler changed plans"
			b.CancelledBy = seedkit.UintPtr(u.ID)
			b.CancelledAt = seedkit.Days(now, -10)
			b.PaidAt, b.CapturedAt = nil, nil
		case "refunded":
			b.CancellationReason = "Agent could not confirm the requested dates"
			b.CancelledAt = seedkit.Days(now, -8)
		case "awaiting_payment":
			b.HoldExpiresAt = seedkit.Days(now, 3)
			b.PaidAt, b.CapturedAt, b.ConfirmedAt = nil, nil, nil
		case "payment_authorized", "price_confirmed", "agent_reviewing", "requested":
			b.PaidAt, b.CapturedAt, b.ConfirmedAt = nil, nil, nil
		}
		bookings = append(bookings, b)
	}
	if err := db.Create(&bookings).Error; err != nil {
		return err
	}

	// ── Custom trip requests (10 linked to bookings, 5 standalone) ──────────
	var templates []struct{ ID uint }
	_ = db.Table("catalog_custom_trip_template").Select("id").Order("id asc").Limit(5).Scan(&templates).Error

	customTrips := make([]bookingmodel.CustomTripRequest, 0, 15)
	for i := 0; i < 15; i++ {
		var tplID uint
		if len(templates) > 0 {
			tplID = templates[i%len(templates)].ID
		}
		ct := bookingmodel.CustomTripRequest{
			RequestCode:          fmt.Sprintf("CT-%d", 6101+i),
			TemplateID:           tplID,
			UserID:               users[i%len(users)].ID,
			AgentID:              agents[i%len(agents)].ID,
			DestinationCountryID: packages[i%len(packages)].DestinationCountryID,
			StartDate:            seedkit.Days(now, 30+i*3),
			EndDate:              seedkit.Days(now, 35+i*3),
			TravelersCount:       1 + i%4,
			HotelLevel:           []string{"3", "4", "5"}[i%3],
			FlightClass:          []string{"economy", "premium", "business"}[i%3],
			Selections:           common.JSONMap{"activities": []string{"city_walk", "food_tour"}, "transport": "car"},
			Notes:                "Custom itinerary request generated for the demo builder.",
			EstimatedCost:        int64(220000 + i*35000),
			FinalPrice:           int64(220000 + i*35000),
			RequiredDocumentsSummary: common.JSONMap{
				"docs": []string{"passport_copy", "personal_photo"},
			},
			Status:      []string{"offer_submitted", "pending", "converted", "expired"}[i%4],
			SubmittedAt: seedkit.Days(now, -(20 - i)),
		}
		customTrips = append(customTrips, ct)
	}
	if err := db.Create(&customTrips).Error; err != nil {
		return err
	}
	// Point 10 of the generated bookings at a custom trip request so type=custom_trip is real.
	for i := 0; i < 10 && i < len(customTrips) && i < len(bookings); i++ {
		other := customTrips[i]
		db.Model(&bookingmodel.Booking{}).
			Where("booking_code = ?", bookings[i*5].BookingCode).
			Updates(map[string]interface{}{
				"type":                   "custom_trip",
				"package_id":             nil,
				"custom_trip_request_id": other.ID,
				"destination_country_id": other.DestinationCountryID,
			})
	}

	// ── Travelers, docs, offers, history, SLA, disputes, audit ──────────────
	var saved []bookingmodel.Booking
	if err := db.Where("booking_code LIKE ?", "BK-61%").
		Order("id asc").Find(&saved).Error; err != nil {
		return err
	}

	travelers := make([]bookingmodel.BookingTraveler, 0, len(saved)*2)
	offers := make([]bookingmodel.BookingOffer, 0, len(saved))
	history := make([]bookingmodel.BookingStatusHistory, 0, len(saved)*6)
	sla := make([]bookingmodel.SLAEvent, 0, len(saved))
	bookingDocs := make([]bookingmodel.BookingDocument, 0, len(saved))
	disputes := make([]bookingmodel.Dispute, 0, 12)
	logs := make([]bookingmodel.DocumentAccessLog, 0, len(saved))

	planByCode := make(map[string]plan, len(plans))
	for _, p := range plans {
		planByCode[p.code] = p
	}

	for i, b := range saved {
		user := users[i%len(users)]

		for t := 0; t < b.TravelerCount; t++ {
			name := user.FullName
			email := ""
			isBooker := t == 0
			if isBooker {
				email = user.Email
			} else {
				name = travelerFirstNames[(i+t)%len(travelerFirstNames)] + " " + travelerSurnames[(i+t)%len(travelerSurnames)]
			}
			travelers = append(travelers, bookingmodel.BookingTraveler{
				BookingID:      b.ID,
				IsBooker:       isBooker,
				FullName:       name,
				DOB:            seedkit.Days(now, -(365 * (25 + (i+t)%25))),
				PassportNumber: fmt.Sprintf("P%07d", 3000000+i*13+t),
				PassportExpiry: seedkit.Days(now, 500+(i+t)*17),
				AdultOrChild:   "adult",
				Email:          email,
				DocStatus:      docStatusForBooking(b.BookingStatus),
			})
		}

		if b.BookingStatus != "requested" && b.BookingStatus != "cancelled" {
			status := "accepted"
			switch b.BookingStatus {
			case "awaiting_payment":
				status = "active"
			case "agent_reviewing":
				status = "active"
			}
			price := b.AmountGross - b.DiscountAmount
			offers = append(offers, bookingmodel.BookingOffer{
				BookingID: b.ID, AgentID: b.AgentID, FinalPrice: price, Status: status,
				OfferedAt:   seedkit.Days(now, -(30 - i%20)),
				ExpiresAt:   seedkit.Days(now, 3),
				RespondedAt: seedkit.Days(now, -(29 - i%20)),
			})
		}

		for _, step := range historyChain(b.BookingStatus) {
			actorType, actorID := "system", uint(0)
			if step[1] == "requested" || step[1] == "payment_authorized" {
				actorType, actorID = "user", b.UserID
			} else if step[1] == "price_confirmed" || step[1] == "docs_submitted" ||
				step[1] == "booking_confirmed" || step[1] == "processing" || step[1] == "issued_ready" {
				actorType, actorID = "agent", b.AgentID
			}
			history = append(history, bookingmodel.BookingStatusHistory{
				BookingID: b.ID, ActorType: actorType, ActorID: actorID,
				FromStatus: step[0], ToStatus: step[1],
				Notes: fmt.Sprintf("%s → %s", orDash(step[0]), step[1]),
			})
		}

		switch b.BookingStatus {
		case "awaiting_payment":
			sla = append(sla, bookingmodel.SLAEvent{
				BookingID: b.ID, SLAType: "user_payment",
				DeadlineAt: *seedkit.Days(now, 3), Active: true,
			})
		case "agent_reviewing", "requested":
			sla = append(sla, bookingmodel.SLAEvent{
				BookingID: b.ID, SLAType: "agent_response",
				DeadlineAt: *seedkit.TimePtr(now.Add(4 * time.Hour)), Active: true,
			})
		case "docs_pending", "docs_pending_correction":
			sla = append(sla, bookingmodel.SLAEvent{
				BookingID: b.ID, SLAType: "user_docs",
				DeadlineAt: *seedkit.Days(now, 7), Active: true,
			})
		case "cancelled":
			sla = append(sla, bookingmodel.SLAEvent{
				BookingID: b.ID, SLAType: "agent_response",
				DeadlineAt: *seedkit.Days(now, -9), Breached: true, Active: false,
				AutoActionTaken: "auto_cancel",
			})
		default:
			// Completed milestones keep their closed timer for history/audit views.
			sla = append(sla, bookingmodel.SLAEvent{
				BookingID: b.ID, SLAType: "agent_response",
				DeadlineAt: *seedkit.Days(now, -(20 - i%15)), Active: false,
			})
		}

		if b.PaymentStatus == "captured" || b.PaymentStatus == "refunded" {
			if b.BookingStatus == "completed" || b.BookingStatus == "issued_ready" || b.BookingStatus == "processing" ||
				b.BookingStatus == "booking_confirmed" || b.BookingStatus == "docs_submitted" || b.BookingStatus == "paid_confirmed" {
				bookingDocs = append(bookingDocs,
					bookingmodel.BookingDocument{
						BookingID: b.ID, DocRole: "issued_ticket", FileURL: seedkit.Document(b.BookingCode + "-tickets"),
						OriginalName: "tickets.pdf", UploaderRole: "agent", UploadedBy: b.AgentID, Status: "verified",
					},
					bookingmodel.BookingDocument{
						BookingID: b.ID, DocRole: "voucher", FileURL: seedkit.Document(b.BookingCode + "-voucher"),
						OriginalName: "voucher.pdf", UploaderRole: "agent", UploadedBy: b.AgentID, Status: "verified",
					},
				)
			}
			if b.BookingStatus == "docs_pending" {
				bookingDocs = append(bookingDocs, bookingmodel.BookingDocument{
					BookingID: b.ID, DocRole: "agent_confirmation", FileURL: seedkit.Document(b.BookingCode + "-confirmation"),
					OriginalName: "agent_confirmation.pdf", UploaderRole: "agent", UploadedBy: b.AgentID, Status: "uploaded",
				})
			}
		}

		if b.BookingStatus == "refunded" || b.BookingStatus == "cancelled" {
			disputeStatus := []string{"open", "resolved", "closed"}[i%3]
			d := bookingmodel.Dispute{
				BookingID: b.ID, RaisedBy: "user", RaisedByID: b.UserID,
				Status:  disputeStatus,
				Details: "Traveler disputes the cancellation charge.",
			}
			if disputeStatus != "open" {
				d.Resolution = "Partial refund approved by finance."
				d.ResolvedBy = seedkit.UintPtr(1)
				d.ResolvedAt = seedkit.Days(now, -5)
			}
			disputes = append(disputes, d)
		}

		if i%3 == 0 {
			logs = append(logs, bookingmodel.DocumentAccessLog{
				BookingID: b.ID, ActorType: "agent", ActorID: b.AgentID,
				Action: "view", Detail: "Agent reviewed traveler passport before issuing tickets",
			})
		}
		if i%7 == 0 {
			logs = append(logs, bookingmodel.DocumentAccessLog{
				BookingID: b.ID, ActorType: "admin", ActorID: 1,
				Action: "download", Detail: "Compliance spot-check of traveler documents",
			})
		}
	}

	if err := db.Create(&travelers).Error; err != nil {
		return err
	}
	if err := db.Create(&offers).Error; err != nil {
		return err
	}
	if err := db.Create(&history).Error; err != nil {
		return err
	}
	if err := db.Create(&sla).Error; err != nil {
		return err
	}
	if len(bookingDocs) > 0 {
		if err := db.Create(&bookingDocs).Error; err != nil {
			return err
		}
	}
	if len(disputes) > 0 {
		if err := db.Create(&disputes).Error; err != nil {
			return err
		}
	}
	if len(logs) > 0 {
		if err := db.Create(&logs).Error; err != nil {
			return err
		}
	}

	// Traveler documents for every traveler whose docs were approved/pending on the booking.
	var pending []bookingmodel.BookingTraveler
	if err := db.Where("booking_id IN ?", bookingIDsOf(saved)).Find(&pending).Error; err != nil {
		return err
	}
	docType := docTypeID(db, "passport_copy")
	travelerDocs := make([]bookingmodel.TravelerDocument, 0, len(pending))
	for i, tr := range pending {
		switch tr.DocStatus {
		case "approved", "pending":
			travelerDocs = append(travelerDocs, bookingmodel.TravelerDocument{
				BookingTravelerID: tr.ID,
				DocumentTypeID:    docType,
				FileURL:           seedkit.Image(tr.FullName + " passport"),
				OriginalName:      "passport.jpg",
				MIME:              "image/jpeg",
				DocStatus:         tr.DocStatus,
				ReviewNote:        "Machine-readable passport page",
				ReviewedBy:        seedkit.UintPtr(1),
				ReviewedAt:        seedkit.Days(now, -(3 + i%10)),
			})
		}
	}
	if len(travelerDocs) == 0 {
		return nil
	}
	return db.Create(&travelerDocs).Error
}

func bookingIDsOf(list []bookingmodel.Booking) []uint {
	out := make([]uint, 0, len(list))
	for _, b := range list {
		out = append(out, b.ID)
	}
	return out
}

func docStatusForBooking(status string) string {
	switch status {
	case "completed", "processing", "issued_ready", "booking_confirmed", "paid_confirmed":
		return "approved"
	case "docs_pending", "docs_submitted", "docs_pending_correction":
		return "pending"
	default:
		return "missing"
	}
}

func orDash(s string) string {
	if s == "" {
		return "new"
	}
	return s
}

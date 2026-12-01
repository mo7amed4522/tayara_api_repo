package response

import (
	"time"

	"github.com/mo7amed4522/tayara_api/model/booking"
	"github.com/mo7amed4522/tayara_api/model/common"
)

// BookingDetail a booking header plus its travelers, offers, documents, and status timeline.
//
// Every element is a response projection, not a persistence row: BookingHeaderView is the
// explicit header contract, TravelerView decides masked vs full PII per caller, and
// DocumentView carries document metadata only (never the stored file key — links are minted
// by the gated /documents/url route, PH1-7).
type BookingDetail struct {
	BookingHeaderView
	Travelers     []TravelerView      `json:"travelers"`
	Offers        []OfferView         `json:"offers"`
	Documents     []DocumentView      `json:"documents"`
	StatusHistory []StatusHistoryView `json:"statusHistory"`
}

// BookingHeaderView the explicit response projection of booking.Booking.
type BookingHeaderView struct {
	ID                   uint           `json:"id"`
	BookingCode          string         `json:"bookingCode"`
	UserID               uint           `json:"userId"`
	AgentID              uint           `json:"agentId"`
	PackageID            *uint          `json:"packageId"`
	CustomTripRequestID  *uint          `json:"customTripRequestId"`
	Type                 string         `json:"type"`
	BookingStatus        string         `json:"bookingStatus"`
	PaymentStatus        string         `json:"paymentStatus"`
	KYCStatus            string         `json:"kycStatus"`
	AmountGross          int64          `json:"amountGross"`
	DiscountAmount       int64          `json:"discountAmount"`
	DiscountPercent      int64          `json:"discountPercent"`
	CouponCode           string         `json:"couponCode"`
	CommissionPercent    int64          `json:"commissionPercent"`
	CommissionAmount     int64          `json:"commissionAmount"`
	StripeFee            int64          `json:"stripeFee"`
	AgentShare           int64          `json:"agentShare"`
	Currency             string         `json:"currency"`
	DestinationCountryID uint           `json:"destinationCountryId"`
	StartDate            *time.Time     `json:"startDate"`
	EndDate              *time.Time     `json:"endDate"`
	TravelerCount        int            `json:"travelerCount"`
	HotelChoiceID        *uint          `json:"hotelChoiceId"`
	SelectedActivities   common.JSONMap `json:"selectedActivities"`
	Notes                string         `json:"notes"`
	AdminNotes           string         `json:"adminNotes"`
	CancellationReason   string         `json:"cancellationReason"`
	CancelledBy          *uint          `json:"cancelledBy"`
	RequestedAt          *time.Time     `json:"requestedAt"`
	PriceConfirmedAt     *time.Time     `json:"priceConfirmedAt"`
	HoldExpiresAt        *time.Time     `json:"holdExpiresAt"`
	PaidAt               *time.Time     `json:"paidAt"`
	CapturedAt           *time.Time     `json:"capturedAt"`
	ConfirmedAt          *time.Time     `json:"confirmedAt"`
	CancelledAt          *time.Time     `json:"cancelledAt"`
	CreatedAt            time.Time      `json:"CreatedAt"`
	UpdatedAt            time.Time      `json:"UpdatedAt"`
}

// BookingHeaderViewFrom projects a booking row. adminNotes is cleared for everyone but an
// admin caller: it is the reviewer's note, not the customer's or the vendor's.
func BookingHeaderViewFrom(b booking.Booking, includeAdminNotes bool) BookingHeaderView {
	v := BookingHeaderView{
		ID:                   b.ID,
		BookingCode:          b.BookingCode,
		UserID:               b.UserID,
		AgentID:              b.AgentID,
		PackageID:            b.PackageID,
		CustomTripRequestID:  b.CustomTripRequestID,
		Type:                 b.Type,
		BookingStatus:        b.BookingStatus,
		PaymentStatus:        b.PaymentStatus,
		KYCStatus:            b.KYCStatus,
		AmountGross:          b.AmountGross,
		DiscountAmount:       b.DiscountAmount,
		DiscountPercent:      b.DiscountPercent,
		CouponCode:           b.CouponCode,
		CommissionPercent:    b.CommissionPercent,
		CommissionAmount:     b.CommissionAmount,
		StripeFee:            b.StripeFee,
		AgentShare:           b.AgentShare,
		Currency:             b.Currency,
		DestinationCountryID: b.DestinationCountryID,
		StartDate:            b.StartDate,
		EndDate:              b.EndDate,
		TravelerCount:        b.TravelerCount,
		HotelChoiceID:        b.HotelChoiceID,
		SelectedActivities:   b.SelectedActivities,
		Notes:                b.Notes,
		CancellationReason:   b.CancellationReason,
		CancelledBy:          b.CancelledBy,
		RequestedAt:          b.RequestedAt,
		PriceConfirmedAt:     b.PriceConfirmedAt,
		HoldExpiresAt:        b.HoldExpiresAt,
		PaidAt:               b.PaidAt,
		CapturedAt:           b.CapturedAt,
		ConfirmedAt:          b.ConfirmedAt,
		CancelledAt:          b.CancelledAt,
		CreatedAt:            b.CreatedAt,
		UpdatedAt:            b.UpdatedAt,
	}
	if includeAdminNotes {
		v.AdminNotes = b.AdminNotes
	}
	return v
}

// TravelerView the traveler contract. The PII fields are the masked variants only; their
// values may be the full value when the caller is entitled to it (see the booking service's
// field-level visibility rule), but there is exactly one field per PII item — never a masked
// field plus a raw one the client could read by accident.
type TravelerView struct {
	ID             uint       `json:"id"`
	BookingID      uint       `json:"bookingId"`
	IsBooker       bool       `json:"isBooker"`
	FullName       string     `json:"fullName"`
	NationalityID  *uint      `json:"nationalityId"`
	PassportExpiry *time.Time `json:"passportExpiry"`
	AdultOrChild   string     `json:"adultOrChild"`
	DocStatus      string     `json:"docStatus"`
	PassportMasked string     `json:"passport_masked"`
	DOBMonthYear   string     `json:"dob_month_year"`
	EmailMasked    string     `json:"email_masked"`
	PhoneMasked    string     `json:"phone_masked"`
	CreatedAt      time.Time  `json:"CreatedAt"`
	UpdatedAt      time.Time  `json:"UpdatedAt"`
}

// OfferView the explicit response projection of booking.BookingOffer.
type OfferView struct {
	ID                        uint           `json:"id"`
	BookingID                 uint           `json:"bookingId"`
	AgentID                   uint           `json:"agentId"`
	FinalPrice                int64          `json:"finalPrice"`
	AvailableDates            common.JSONMap `json:"availableDates"`
	Notes                     string         `json:"notes"`
	Status                    string         `json:"status"`
	RejectedReason            string         `json:"rejectedReason"`
	AlternativeDatesSuggested common.JSONMap `json:"alternativeDatesSuggested"`
	OfferedAt                 *time.Time     `json:"offeredAt"`
	RespondedAt               *time.Time     `json:"respondedAt"`
	ExpiresAt                 *time.Time     `json:"expiresAt"`
	CreatedAt                 time.Time      `json:"CreatedAt"`
	UpdatedAt                 time.Time      `json:"UpdatedAt"`
}

// DocumentView document metadata for a booking detail. It has no storage key and no URL: the
// bytes are reached only through a signed, audited link minted by the gated route (PH1-7).
type DocumentView struct {
	ID           uint      `json:"id"`
	BookingID    uint      `json:"bookingId"`
	DocRole      string    `json:"docRole"`
	OriginalName string    `json:"originalName"`
	UploaderRole string    `json:"uploaderRole"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"CreatedAt"`
	UpdatedAt    time.Time `json:"UpdatedAt"`
}

// StatusHistoryView the explicit response projection of booking.BookingStatusHistory.
type StatusHistoryView struct {
	ID         uint      `json:"id"`
	BookingID  uint      `json:"bookingId"`
	ActorType  string    `json:"actorType"`
	ActorID    uint      `json:"actorId"`
	FromStatus string    `json:"fromStatus"`
	ToStatus   string    `json:"toStatus"`
	Notes      string    `json:"notes"`
	CreatedAt  time.Time `json:"CreatedAt"`
	UpdatedAt  time.Time `json:"UpdatedAt"`
}

package booking

import (
	"errors"
	"fmt"
	"time"

	"github.com/mo7amed4522/tayara_api/constants"
	"github.com/mo7amed4522/tayara_api/global"
	bookingModel "github.com/mo7amed4522/tayara_api/model/booking"
	"github.com/mo7amed4522/tayara_api/service/engage"
)

// WarnExpiringDocuments is the daily cron entry point for kyc.doc_expiry_warning_days: every
// booking traveler whose passport expires inside the warning window gets one notification per
// (traveler, expiry date). The notification code is deterministic, so re-running the job is
// idempotent and it never spams the same traveler twice for the same passport.
func (b *BookingServices) WarnExpiringDocuments() (int, error) {
	if global.GVA_DB == nil {
		return 0, errors.New("db not init")
	}
	days := slaHours("doc_expiry_warning_days", 30)
	now := time.Now()
	cutoff := now.AddDate(0, 0, days)

	var travelers []bookingModel.BookingTraveler
	if err := global.GVA_DB.Where("passport_expiry IS NOT NULL AND passport_expiry >= ? AND passport_expiry <= ?", now, cutoff).
		Limit(500).Find(&travelers).Error; err != nil {
		return 0, err
	}
	if len(travelers) == 0 {
		return 0, nil
	}

	ids := make([]uint, 0, len(travelers))
	for _, t := range travelers {
		ids = append(ids, t.BookingID)
	}
	var bookings []bookingModel.Booking
	if err := global.GVA_DB.Where("id IN ?", ids).Find(&bookings).Error; err != nil {
		return 0, err
	}
	byID := make(map[uint]bookingModel.Booking, len(bookings))
	for _, bk := range bookings {
		byID[bk.ID] = bk
	}

	notifier := engage.NotificationServices{}
	sent := 0
	for _, t := range travelers {
		bk, ok := byID[t.BookingID]
		if !ok || isTerminal(bk.BookingStatus) {
			continue
		}
		code := fmt.Sprintf("DOCEXP-%d-%s", t.ID, t.PassportExpiry.Format("20060102"))
		body := fmt.Sprintf("The passport for %s expires on %s. Please upload a renewed document.",
			t.FullName, t.PassportExpiry.Format("2006-01-02"))
		id, created, err := notifier.Record(code, constants.NotifEventDocExpiring, constants.NotifRecipientUser,
			bk.UserID, constants.NotifChannelPush, "Document expiring soon", body, "")
		if err != nil {
			continue
		}
		if !created {
			continue // already warned for this traveler + expiry date
		}
		_ = notifier.DeliverByID(id)
		sent++
	}
	return sent, nil
}

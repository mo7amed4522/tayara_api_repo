package bloom

import (
	"time"

	"github.com/bits-and-blooms/bloom/v3"
	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/model/booking"
	"gorm.io/gorm"
)

var BookingCodeFilter *bloom.BloomFilter

func InitBookingCodeFilter() error {
	BookingCodeFilter = bloom.NewWithEstimates(100000, 0.001)
	var codes []string
	err := global.GVA_DB.Model(&booking.Booking{}).Pluck("booking_code", &codes).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	for _, code := range codes {
		BookingCodeFilter.AddString(code)
	}
	return nil
}

func TestConfirmsBookingCode(code string) bool {
	if BookingCodeFilter == nil {
		return false
	}
	return BookingCodeFilter.TestString(code)
}

func TestInvoiceCode(code string) bool {
	return false
}

func StartAutoRebuild(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		for range ticker.C {
			if err := RebuildBookingCodeFilter(); err != nil {
				// Log error but don't crash
			}
		}
	}()
}

// RebuildBookingCodeFilter rebuilds the filter from scratch (for high update frequency).
func RebuildBookingCodeFilter() error {
	if BookingCodeFilter == nil {
		return nil
	}

	// Create new filter
	newFilter := bloom.NewWithEstimates(100000, 0.001)

	// Load fresh data
	var codes []string
	err := global.GVA_DB.Model(&booking.Booking{}).Pluck("booking_code", &codes).Error
	if err != nil {
		return err
	}

	for _, code := range codes {
		newFilter.AddString(code)
	}

	// Replace old filter (atomic swap - old filter still exists until GC)
	BookingCodeFilter = newFilter
	return nil
}

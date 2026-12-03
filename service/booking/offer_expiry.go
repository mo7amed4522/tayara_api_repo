package booking

import (
	"errors"
	"time"

	"github.com/mo7amed4522/tayara_api/constants"
	"github.com/mo7amed4522/tayara_api/global"
	bookingModel "github.com/mo7amed4522/tayara_api/model/booking"
	"go.uber.org/zap"
)

// ExpireOffers is the cron entry point for offer time-expiry: every active offer whose expires_at
// passed becomes `expired`. Before this job the only place an offer expired was the submission of
// the next offer, so stale offers stayed readable as active.
func (b *BookingServices) ExpireOffers() error {
	if global.GVA_DB == nil {
		return errors.New("db not init")
	}
	res := global.GVA_DB.Model(&bookingModel.BookingOffer{}).
		Where("status = ? AND expires_at IS NOT NULL AND expires_at <= ?", constants.OfferStatusActive, time.Now()).
		Update("status", constants.OfferStatusExpired)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected > 0 && global.GVA_LOG != nil {
		global.GVA_LOG.Info("offers expired", zap.Int64("count", res.RowsAffected))
	}
	return nil
}

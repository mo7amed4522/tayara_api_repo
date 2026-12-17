package catalog

import (
	"errors"
	"strings"
	"time"

	"github.com/mo7amed4522/tayara_api/constants"
	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/model/booking"
	"github.com/mo7amed4522/tayara_api/model/catalog"
	"github.com/mo7amed4522/tayara_api/model/catalog/request"
	"github.com/mo7amed4522/tayara_api/utils"
	"gorm.io/gorm"
)

type CustomTripServices struct{}

// CreateTemplate creates a custom-trip builder configuration owned by the agent, plus its countries.
func (c *CustomTripServices) CreateTemplate(agentID uint, req request.CustomTripTemplateReq) (*catalog.CustomTripTemplate, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	tpl := &catalog.CustomTripTemplate{
		AgentID:            agentID,
		Name:               req.Name,
		DurationMinDays:    req.DurationMinDays,
		DurationMaxDays:    req.DurationMaxDays,
		TransportTypes:     req.TransportTypes,
		HotelLevels:        req.HotelLevels,
		Activities:         req.Activities,
		VisaAddonsEnabled:  req.VisaAddonsEnabled,
		PricingLogicHidden: req.PricingLogicHidden,
		IsActive:           req.IsActive,
	}
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(tpl).Error; err != nil {
			return err
		}
		// These columns have DB defaults of true, so an explicit false sent by the agent would
		// otherwise be dropped on insert (GORM also fills the defaults back into tpl); write the
		// requested values explicitly and keep the returned struct truthful.
		if err := tx.Model(&catalog.CustomTripTemplate{}).Where("id = ?", tpl.ID).Updates(map[string]interface{}{
			"is_active": req.IsActive, "pricing_logic_hidden": req.PricingLogicHidden,
		}).Error; err != nil {
			return err
		}
		tpl.IsActive = req.IsActive
		tpl.PricingLogicHidden = req.PricingLogicHidden
		return replaceTemplateCountries(tx, tpl.ID, req.DestinationCountryIDs)
	})
	return tpl, err
}

// UpdateTemplate updates one of the agent's own templates and replaces its countries.
func (c *CustomTripServices) UpdateTemplate(agentID uint, req request.CustomTripTemplateReq) (*catalog.CustomTripTemplate, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	var tpl catalog.CustomTripTemplate
	if err := global.GVA_DB.Where("id = ? AND agent_id = ?", req.ID, agentID).First(&tpl).Error; err != nil {
		return nil, errors.New("template not found")
	}
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&catalog.CustomTripTemplate{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
			"name": req.Name, "duration_min_days": req.DurationMinDays, "duration_max_days": req.DurationMaxDays,
			"transport_types": req.TransportTypes, "hotel_levels": req.HotelLevels, "activities": req.Activities,
			"visa_addons_enabled": req.VisaAddonsEnabled, "pricing_logic_hidden": req.PricingLogicHidden, "is_active": req.IsActive,
		}).Error; err != nil {
			return err
		}
		if err := tx.Where("template_id = ?", req.ID).Delete(&catalog.CustomTripTemplateCountry{}).Error; err != nil {
			return err
		}
		return replaceTemplateCountries(tx, req.ID, req.DestinationCountryIDs)
	})
	if err != nil {
		return nil, err
	}
	return c.GetOwnTemplate(agentID, req.ID)
}

// ListOwnTemplates returns a paginated list of the agent's templates.
func (c *CustomTripServices) ListOwnTemplates(agentID uint, page, pageSize int) (*utils.PaginateResult, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	var list []catalog.CustomTripTemplate
	countDB := global.GVA_DB.Model(&catalog.CustomTripTemplate{}).Where("agent_id = ?", agentID)
	queryDB := global.GVA_DB.Model(&catalog.CustomTripTemplate{}).
		Where("agent_id = ?", agentID).
		Order("updated_at desc")
	return utils.PaginateWithCustomQuery(countDB, queryDB, page, pageSize, &list)
}

// GetOwnTemplate returns one of the agent's own templates.
func (c *CustomTripServices) GetOwnTemplate(agentID, id uint) (*catalog.CustomTripTemplate, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	var tpl catalog.CustomTripTemplate
	if err := global.GVA_DB.Where("id = ? AND agent_id = ?", id, agentID).First(&tpl).Error; err != nil {
		return nil, errors.New("template not found")
	}
	return &tpl, nil
}

// DeleteTemplate soft-deletes one of the agent's own templates.
func (c *CustomTripServices) DeleteTemplate(agentID, id uint) error {
	if global.GVA_DB == nil {
		return errors.New("db not init")
	}
	return global.GVA_DB.Where("id = ? AND agent_id = ?", id, agentID).Delete(&catalog.CustomTripTemplate{}).Error
}

// agentTemplateSubquery selects the templates that still belong to the agent now, not the
// agent_id snapshot taken when the request was created.
func agentTemplateSubquery(agentID uint) *gorm.DB {
	return global.GVA_DB.Model(&catalog.CustomTripTemplate{}).Select("id").Where("agent_id = ?", agentID)
}

// ListRequests returns the custom-trip requests whose template still belongs to this agent.
// A filter by status is optional.
func (c *CustomTripServices) ListRequests(agentID uint, status string, page, pageSize int) (*utils.PaginateResult, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	if agentID == 0 {
		return nil, errors.New("unauthorized agent")
	}
	owned := func(db *gorm.DB) *gorm.DB {
		return db.Where("template_id IN (?)", agentTemplateSubquery(agentID))
	}
	countDB := global.GVA_DB.Model(&booking.CustomTripRequest{}).Scopes(owned)
	queryDB := global.GVA_DB.Model(&booking.CustomTripRequest{}).Scopes(owned).
		Order("submitted_at desc, id desc")
	if status = strings.TrimSpace(status); status != "" {
		if !validCustomTripStatus(status) {
			return nil, errors.New("invalid status filter")
		}
		countDB = countDB.Where("status = ?", status)
		queryDB = queryDB.Where("status = ?", status)
	}
	var list []booking.CustomTripRequest
	return utils.PaginateWithCustomQuery(countDB, queryDB, page, pageSize, &list)
}

// OfferRequest lets the agent accept a pending/reviewing request and set its final price.
// The request moves to offer_submitted; the customer's estimatedCost is never used as the
// booking price once the agent has priced the request.
func (c *CustomTripServices) OfferRequest(agentID uint, req request.CustomTripOfferReq) (*booking.CustomTripRequest, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	if agentID == 0 {
		return nil, errors.New("unauthorized agent")
	}
	if req.RequestID == 0 {
		return nil, errors.New("requestId is required")
	}
	if req.FinalPrice <= 0 {
		return nil, errors.New("finalPrice must be greater than zero")
	}

	var ctr booking.CustomTripRequest
	if err := global.GVA_DB.Where("id = ? AND template_id IN (?)", req.RequestID, agentTemplateSubquery(agentID)).
		First(&ctr).Error; err != nil {
		return nil, errors.New("custom-trip request not found")
	}
	if ctr.Status != constants.CustomTripStatusPending && ctr.Status != constants.CustomTripStatusReviewing {
		return nil, errors.New("request cannot be priced in status: " + ctr.Status)
	}

	now := time.Now()
	res := global.GVA_DB.Model(&booking.CustomTripRequest{}).
		Where("id = ? AND template_id IN (?) AND status IN ?", req.RequestID, agentTemplateSubquery(agentID),
			[]string{constants.CustomTripStatusPending, constants.CustomTripStatusReviewing}).
		Updates(map[string]interface{}{
			"status":      constants.CustomTripStatusOfferSubmitted,
			"final_price": req.FinalPrice,
			"price_notes": req.Notes,
			"offered_at":  &now,
		})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, errors.New("request was updated by another operation; retry")
	}
	if err := global.GVA_DB.Where("id = ? AND template_id IN (?)", req.RequestID, agentTemplateSubquery(agentID)).
		First(&ctr).Error; err != nil {
		return nil, err
	}
	return &ctr, nil
}

func validCustomTripStatus(status string) bool {
	switch status {
	case constants.CustomTripStatusPending, constants.CustomTripStatusReviewing,
		constants.CustomTripStatusOfferSubmitted, constants.CustomTripStatusRejected:
		return true
	}
	return false
}

// replaceTemplateCountries persists the countries for a template (called inside a transaction).
func replaceTemplateCountries(tx *gorm.DB, templateID uint, countryIDs []uint) error {
	if len(countryIDs) == 0 {
		return nil
	}
	rows := make([]catalog.CustomTripTemplateCountry, 0, len(countryIDs))
	for _, cid := range countryIDs {
		rows = append(rows, catalog.CustomTripTemplateCountry{TemplateID: templateID, CountryID: cid})
	}
	return tx.Create(&rows).Error
}

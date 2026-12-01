package response

import (
	"time"

	"github.com/mo7amed4522/tayara_api/model/engage"
)

// AdCreativeView is the explicit response projection of engage.AdCreative.
type AdCreativeView struct {
	ID              uint       `json:"id"`
	AdCode          string     `json:"adCode"`
	Title           string     `json:"title"`
	Placement       string     `json:"placement"`
	Status          string     `json:"status"`
	DisplayOrder    int        `json:"displayOrder"`
	StartDatetime   *time.Time `json:"startDatetime"`
	EndDatetime     *time.Time `json:"endDatetime"`
	BannerImageURL  string     `json:"bannerImageURL"`
	OverlayTitle    string     `json:"overlayTitle"`
	OverlaySubtitle string     `json:"overlaySubtitle"`
	CtaLabel        string     `json:"ctaLabel"`
	RedirectType    string     `json:"redirectType"`
	TargetCountryID *uint      `json:"targetCountryId"`
	TargetAgentID   *uint      `json:"targetAgentId"`
	TargetPackageID *uint      `json:"targetPackageId"`
	Impressions     int64      `json:"impressions"`
	Clicks          int64      `json:"clicks"`
	CreatedBy       uint       `json:"createdBy"`
	CreatedAt       time.Time  `json:"CreatedAt"`
	UpdatedAt       time.Time  `json:"UpdatedAt"`
}

// AdCreativeViewFrom projects an ad creative row into the response contract.
func AdCreativeViewFrom(a engage.AdCreative) AdCreativeView {
	return AdCreativeView{
		ID: a.ID, AdCode: a.AdCode, Title: a.Title, Placement: a.Placement, Status: a.Status,
		DisplayOrder: a.DisplayOrder, StartDatetime: a.StartDatetime, EndDatetime: a.EndDatetime,
		BannerImageURL: a.BannerImageURL, OverlayTitle: a.OverlayTitle,
		OverlaySubtitle: a.OverlaySubtitle, CtaLabel: a.CtaLabel, RedirectType: a.RedirectType,
		TargetCountryID: a.TargetCountryID, TargetAgentID: a.TargetAgentID,
		TargetPackageID: a.TargetPackageID, Impressions: a.Impressions, Clicks: a.Clicks,
		CreatedBy: a.CreatedBy, CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt,
	}
}

// AdDetail an ad creative plus its click-through-rate (computed).
type AdDetail struct {
	AdCreativeView
	CTR float64 `json:"ctr"` // clicks / impressions * 100
}

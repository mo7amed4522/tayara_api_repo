package response

import (
	"time"

	"github.com/mo7amed4522/tayara_api/model/dxapi"
)

// AgentLoginResponse returned on successful agent login (token + profile).
type AgentLoginResponse struct {
	Agent     dxapi.DxAgentProfile `json:"agent"`
	Token     string               `json:"token"`
	ExpiresAt int64                `json:"expiresAt"`
}

// AgentOwnProfile the VENDOR'S OWN projection of its agent account (GET /api/v1/agent/profile).
//
// It exposes what the vendor may know about itself: its display data, its own commercial
// terms (its commission and SLA are its business), its own contact and licence data, and its
// application state. approvedBy and planId are internal and are not declared at all;
// RejectionReason is only populated when the application was rejected.
type AgentOwnProfile struct {
	AgentID           uint     `json:"agentId"`
	DisplayName       string   `json:"displayName"`
	ProfilePhotoURL   string   `json:"profilePhotoUrl"`
	City              string   `json:"city"`
	Country           string   `json:"country"`
	Languages         []string `json:"languages"`
	Specializations   []string `json:"specializations"`
	Rating            float64  `json:"rating"`
	ReviewCount       int      `json:"reviewCount"`
	YearsOfExperience int      `json:"yearsOfExperience"`

	// the vendor's own account data
	BusinessEmail     string `json:"businessEmail"`
	PhoneCountryCode  string `json:"phoneCountryCode"`
	Phone             string `json:"phone"`
	LicenseNumber     string `json:"licenseNumber"`
	CommissionPercent int64  `json:"commissionPercent"`
	SLAHours          int    `json:"slaHours"`

	ApplicationStatus string     `json:"applicationStatus"` // approved / pending / suspended / rejected
	RejectionReason   string     `json:"rejectionReason,omitempty"`
	ApprovedAt        *time.Time `json:"approvedAt,omitempty"`
}

// AgentOwnProfileFrom projects an agent row for the vendor's own screens. The rating is the
// public aggregate (the vendor may see its own rating); the rejection reason is only carried
// when the application actually was rejected.
func AgentOwnProfileFrom(a dxapi.DxAgentProfile, rating float64, reviewCount int) AgentOwnProfile {
	v := AgentOwnProfile{
		AgentID:           a.ID,
		DisplayName:       a.CompanyName,
		ProfilePhotoURL:   a.HeaderImg,
		City:              a.City,
		Country:           a.Country,
		Languages:         []string{},
		Specializations:   []string{},
		Rating:            rating,
		ReviewCount:       reviewCount,
		BusinessEmail:     a.BusinessEmail,
		PhoneCountryCode:  a.PhoneCountryCode,
		Phone:             a.Phone,
		LicenseNumber:     a.LicenseNumber,
		CommissionPercent: a.CommissionPercent,
		SLAHours:          a.SLAHours,
		ApplicationStatus: a.Status,
		ApprovedAt:        a.ApprovedAt,
	}
	if a.Status == "rejected" {
		v.RejectionReason = a.RejectedReason
	}
	return v
}

// AgentAdminView the ADMIN projection of an agent: the full account record the reviewer needs,
// with every column declared explicitly and the password never declared at all.
type AgentAdminView struct {
	ID                    uint       `json:"id"`
	CompanyName           string     `json:"companyName"`
	ResponsibleName       string     `json:"responsibleName"`
	HeaderImg             string     `json:"headerImg"`
	PhoneCountryCode      string     `json:"phoneCountryCode"`
	Phone                 string     `json:"phone"`
	BusinessEmail         string     `json:"businessEmail"`
	CountryID             *uint      `json:"countryId"`
	CityID                *uint      `json:"cityId"`
	Country               string     `json:"country"`
	City                  string     `json:"city"`
	CompanyAddress        string     `json:"companyAddress"`
	LicenseNumber         string     `json:"licenseNumber"`
	Status                string     `json:"status"`
	PlanID                *uint      `json:"planId"`
	ShortDescription      *string    `json:"shortDescription"`
	LongDescription       *string    `json:"longDescription"`
	BackgroundImage       string     `json:"backgroundImage"`
	TrustedTravelersCount int64      `json:"trustedTravelersCount"`
	CommissionPercent     int64      `json:"commissionPercent"`
	SLAHours              int        `json:"slaHours"`
	ApprovedBy            *uint      `json:"approvedBy"`
	RejectedReason        string     `json:"rejectedReason"`
	ApprovedAt            *time.Time `json:"approvedAt"`
	LastLoginAt           *time.Time `json:"lastLoginAt"`
	CreatedAt             time.Time  `json:"CreatedAt"`
	UpdatedAt             time.Time  `json:"UpdatedAt"`
}

// AgentAdminViewFrom projects an agent row for the admin screens.
func AgentAdminViewFrom(a dxapi.DxAgentProfile) AgentAdminView {
	return AgentAdminView{
		ID:                    a.ID,
		CompanyName:           a.CompanyName,
		ResponsibleName:       a.ResponsibleName,
		HeaderImg:             a.HeaderImg,
		PhoneCountryCode:      a.PhoneCountryCode,
		Phone:                 a.Phone,
		BusinessEmail:         a.BusinessEmail,
		CountryID:             a.CountryID,
		CityID:                a.CityID,
		Country:               a.Country,
		City:                  a.City,
		CompanyAddress:        a.CompanyAddress,
		LicenseNumber:         a.LicenseNumber,
		Status:                a.Status,
		PlanID:                a.PlanID,
		ShortDescription:      a.ShortDescription,
		LongDescription:       a.LongDescription,
		BackgroundImage:       a.BackgroundImage,
		TrustedTravelersCount: a.TrustedTravelersCount,
		CommissionPercent:     a.CommissionPercent,
		SLAHours:              a.SLAHours,
		ApprovedBy:            a.ApprovedBy,
		RejectedReason:        a.RejectedReason,
		ApprovedAt:            a.ApprovedAt,
		LastLoginAt:           a.LastLoginAt,
		CreatedAt:             a.CreatedAt,
		UpdatedAt:             a.UpdatedAt,
	}
}

// AgentDetail an agent profile plus its documents and notes (admin view).
type AgentDetail struct {
	AgentAdminView
	Documents []dxapi.AgentDocument `json:"documents"`
	Notes     []dxapi.AgentNote     `json:"notes"`
}

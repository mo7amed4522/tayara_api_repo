package dxapi

import (
	"fmt"
	"time"

	dxmodel "github.com/mo7amed4522/tayara_api/model/dxapi"
	"github.com/mo7amed4522/tayara_api/source/seedkit"
	"github.com/mo7amed4522/tayara_api/utils"
	"gorm.io/gorm"
)

type agentOffice struct {
	Country      string // base_country.code
	City         string // base_city.name
	CountryLabel string
	PhoneCC      string
}

var agentOffices = []agentOffice{
	{"AE", "Dubai", "UAE", "+971"},
	{"AE", "Abu Dhabi", "UAE", "+971"},
	{"AE", "Sharjah", "UAE", "+971"},
	{"TR", "Istanbul", "Turkey", "+90"},
	{"TR", "Antalya", "Turkey", "+90"},
	{"EG", "Cairo", "Egypt", "+20"},
	{"EG", "Sharm El Sheikh", "Egypt", "+20"},
	{"JO", "Amman", "Jordan", "+962"},
	{"QA", "Doha", "Qatar", "+974"},
	{"SA", "Riyadh", "Saudi Arabia", "+966"},
	{"SA", "Jeddah", "Saudi Arabia", "+966"},
	{"OM", "Muscat", "Oman", "+968"},
	{"GE", "Tbilisi", "Georgia", "+995"},
	{"AZ", "Baku", "Azerbaijan", "+994"},
	{"TH", "Bangkok", "Thailand", "+66"},
	{"ID", "Bali", "Indonesia", "+62"},
}

var agentBrands = []string{
	"Falcon Travel", "Oasis Holidays", "Cedar Voyages", "Pearl Escapes", "Dune & Sea",
	"Blue Horizon Tours", "Silk Road Journeys", "Marina Getaways", "Atlas Explorers", "Golden Sands Travel",
	"Coral Reef Holidays", "Mountain Pass Tours", "Orient Express Travel", "Nomad Trails",
}

var agentPlans = []string{"basic", "premium", "custom", "enterprise", "starter"}

// seedGeneratedAgents adds 48 more agents (60 total with the hero agents) plus verification
// documents and admin notes for every agent, so admin moderation lists, status filters and the
// agent directory are full.
func seedGeneratedAgents(db *gorm.DB) error {
	now := time.Now()
	password := utils.BcryptHash("123456")

	agents := make([]dxmodel.DxAgentProfile, 0, 48)
	for i := 0; i < 48; i++ {
		office := agentOffices[i%len(agentOffices)]
		company := fmt.Sprintf("%s %d", agentBrands[i%len(agentBrands)], 1+i/len(agentBrands)+1)
		email := fmt.Sprintf("partners%d@%s-demo.ae", 101+i, seedkit.Slug(agentBrands[i%len(agentBrands)]))
		status := []string{"active", "active", "active", "pending", "suspended", "rejected"}[i%6]
		commission := int64(400 + (i%5)*200)
		plan := agentPlans[i%len(agentPlans)]
		approvedAt := now.Add(-time.Duration(200+i*7) * time.Hour)

		a := dxmodel.DxAgentProfile{
			CompanyName:           company,
			Password:              password,
			ResponsibleName:       seedkit.Pick([]string{"Amina Saleh", "Hassan Nabil", "Mariam Adel", "Faisal Omar", "Rania Zaki", "Bilal Hamdan"}, i),
			HeaderImg:             seedkit.Avatar(company),
			BackgroundImage:       seedkit.Wide(company + " office"),
			PhoneCountryCode:      office.PhoneCC,
			Phone:                 fmt.Sprintf("5%08d", 10000000+i*913),
			BusinessEmail:         email,
			CountryID:             countryIDByCode(db, office.Country),
			CityID:                cityIDByName(db, office.City),
			Country:               office.CountryLabel,
			City:                  office.City,
			CompanyAddress:        fmt.Sprintf("Business Bay Tower %d, %s", 1+i%15, office.City),
			LicenseNumber:         fmt.Sprintf("DEMO-%04d", 2001+i),
			Status:                status,
			ShortDescription:      strPtr("Curated travel experience provider"),
			LongDescription:       strPtr(fmt.Sprintf("Licensed operator in %s offering packages, transfers and guided experiences since %d.", office.City, 2010+i%12)),
			TrustedTravelersCount: int64(120 + i*73),
			CommissionPercent:     commission,
			SLAHours:              1 + i%6,
		}
		if status == "active" || status == "suspended" {
			a.PlanID = planID(db, plan)
			a.ApprovedBy = uintPtr(1)
			a.ApprovedAt = &approvedAt
		}
		if status == "rejected" {
			a.RejectedReason = "Trade license could not be verified against the national registry"
		}
		if status == "suspended" {
			a.RejectedReason = "Suspended pending SLA improvement plan"
		}
		if status == "active" {
			last := now.Add(-time.Duration(2+i) * time.Hour)
			a.LastLoginAt = &last
		}
		agents = append(agents, a)
	}
	if err := db.Create(&agents).Error; err != nil {
		return err
	}

	// Verification documents: every agent has a trade licence (PDF) and a responsible-person
	// passport scan (image), so the admin document viewer has something real to open.
	var all []dxmodel.DxAgentProfile
	if err := db.Where("business_email LIKE ?", "%@%-demo.ae").Find(&all).Error; err != nil {
		return err
	}
	docs := make([]dxmodel.AgentDocument, 0, len(all)*2)
	notes := make([]dxmodel.AgentNote, 0, len(all)*2)
	for i, a := range all {
		docStatus := "approved"
		switch a.Status {
		case "pending":
			docStatus = "pending"
		case "rejected":
			docStatus = "rejected"
		}
		docs = append(docs,
			dxmodel.AgentDocument{
				AgentID: a.ID, DocType: "trade_license",
				FileURL: seedkit.Document(a.CompanyName + " license"), OriginalName: "trade_license.pdf",
				MIME: "application/pdf", Status: docStatus,
			},
			dxmodel.AgentDocument{
				AgentID: a.ID, DocType: "passport",
				FileURL: seedkit.Image(a.ResponsibleName + " passport"), OriginalName: "passport.jpg",
				MIME: "image/jpeg", Status: docStatus,
			},
		)
		notes = append(notes,
			dxmodel.AgentNote{
				AgentID: a.ID, AdminID: 1,
				NoteText: fmt.Sprintf("Onboarding review for %s (%s): documents %s.", a.CompanyName, a.City, docStatus),
			},
			dxmodel.AgentNote{
				AgentID: a.ID, AdminID: 2,
				NoteText: fmt.Sprintf("SLA target %dh; commission %d bps. Follow up at the next quarterly review.", a.SLAHours, a.CommissionPercent),
			},
		)
		_ = i
	}
	if err := db.Create(&docs).Error; err != nil {
		return err
	}
	return db.Create(&notes).Error
}

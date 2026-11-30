package booking

import (
	"time"

	bookingmodel "github.com/mo7amed4522/tayara_api/model/booking"
	"gorm.io/gorm"
)

// userID resolves a user ID by username or email.
func userID(db *gorm.DB, usernameOrEmail string) uint {
	var id uint
	db.Table("bx_user_profile").
		Select("id").
		Where("username = ? OR email = ?", usernameOrEmail, usernameOrEmail).
		Limit(1).Scan(&id)
	return id
}

// agentID resolves an agent (dx_agent_profile) ID by business email.
// The agent table is dx_agent_profile; the booking seed must use the same table the agent
// seed writes to, otherwise every booking would point at agent 0.
func agentID(db *gorm.DB, email string) uint {
	var id uint
	db.Table("dx_agent_profile").
		Select("id").
		Where("business_email = ?", email).
		Limit(1).Scan(&id)
	return id
}

// packageID resolves a catalog.package ID by package_code (table catalog_package).
func packageID(db *gorm.DB, code string) uint {
	var id uint
	db.Table("catalog_package").
		Select("id").
		Where("package_code = ?", code).
		Limit(1).Scan(&id)
	return id
}

// countryID resolves a base.Country ID by ISO alpha-2 code (table base_country, column code).
func countryID(db *gorm.DB, iso2 string) uint {
	var id uint
	db.Table("base_country").
		Select("id").
		Where("code = ?", iso2).
		Limit(1).Scan(&id)
	return id
}

// docTypeID resolves a base.DocumentType ID by machine code (table base_document_type, column code).
func docTypeID(db *gorm.DB, code string) uint {
	var id uint
	db.Table("base_document_type").
		Select("id").
		Where("code = ?", code).
		Limit(1).Scan(&id)
	return id
}

// bookingByCode resolves a booking ID by booking_code.
func bookingByCode(db *gorm.DB, code string) uint {
	var b bookingmodel.Booking
	db.Select("id").Where("booking_code = ?", code).First(&b)
	return b.ID
}

// tAdd returns now + hours*duration. Negative hours = past.
func tAdd(now time.Time, d time.Duration) *time.Time {
	t := now.Add(d)
	return &t
}

// uintPtr returns a pointer to a uint value.
func uintPtr(v uint) *uint {
	return &v
}

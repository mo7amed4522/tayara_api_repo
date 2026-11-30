package bxapi

import (
	"fmt"
	"time"

	bxmodel "github.com/mo7amed4522/tayara_api/model/bxapi"
	"github.com/mo7amed4522/tayara_api/source/seedkit"
	"github.com/mo7amed4522/tayara_api/utils"
	"gorm.io/gorm"
)

var demoNationalities = []string{
	"Emirati", "Egyptian", "Indian", "Pakistani", "Filipino", "Jordanian", "Lebanese",
	"Saudi", "British", "French", "German", "Turkish", "Indonesian", "Thai", "Kenyan", "Moroccan",
}

// seedGeneratedUsers adds 54 customers (60 in total with the hand-written hero users) with mixed
// KYC / status / auth-provider / nationality values so user lists and their filters are realistic.
func seedGeneratedUsers(db *gorm.DB) error {
	now := time.Now()
	password := utils.BcryptHash("123456")
	providers := []string{"email", "google", "apple", "phone", "facebook"}
	kycStates := []string{"approved", "pending", "not_submitted", "rejected"}

	users := make([]bxmodel.BxsUserProfile, 0, 54)
	for i := 0; i < 54; i++ {
		first := seedkit.Pick([]string{"Sara", "Omar", "Noor", "Lina", "Yousef", "Amina", "Zaid", "Hala", "Tariq", "Maya", "Rakan", "Dana"}, i)
		last := seedkit.Pick([]string{"Al Mansouri", "Haddad", "Rahman", "Karim", "Nasser", "Farouk", "Siddiqui", "Hassan", "Bakr", "Yilmaz"}, i/2)
		fullName := first + " " + last
		kyc := kycStates[i%len(kycStates)]
		status := "active"
		blockReason := ""
		if i%17 == 3 {
			status = "blocked"
			blockReason = "Repeated failed payments and chargeback risk"
		}
		lastLogin := now.Add(-time.Duration(i*11+1) * time.Hour)
		if i%8 == 0 {
			lastLogin = now.Add(-time.Duration(i*24) * time.Hour)
		}

		users = append(users, bxmodel.BxsUserProfile{
			FullName:         fullName,
			Username:         fmt.Sprintf("demo.user.%02d", i+1),
			Password:         password,
			NickName:         first,
			HeaderImg:        seedkit.Avatar(fullName),
			PhoneCountryCode: "+971",
			Phone:            fmt.Sprintf("05%08d", 20000000+i*137),
			Email:            fmt.Sprintf("demo.user.%02d@mail.test", i+1),
			Nationality:      demoNationalities[i%len(demoNationalities)],
			DateOfBirth:      seedkit.Days(now, -(365 * (22 + i%24))),
			KYCStatus:        kyc,
			TotalSpend:       int64(0),
			Status:           status,
			BlockReason:      blockReason,
			LastLoginAt:      &lastLogin,
			FirebaseUID:      fmt.Sprintf("demo-firebase-uid-%03d", i+1),
			AuthProvider:     providers[i%len(providers)],
		})
	}
	// Give the approved half a believable spend history.
	for idx := range users {
		if users[idx].KYCStatus == "approved" {
			users[idx].TotalSpend = int64(150000 + idx*24000)
		}
	}
	return db.Create(&users).Error
}

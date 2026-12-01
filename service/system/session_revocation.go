package system

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/mo7amed4522/tayara_api/global"
	bxapiModel "github.com/mo7amed4522/tayara_api/model/bxapi"
	"github.com/mo7amed4522/tayara_api/model/dxapi"
	"github.com/mo7amed4522/tayara_api/model/system"
	"github.com/mo7amed4522/tayara_api/utils"
)

// Session revocation (PH1-9).
//
// The tokens carry no jti, and the existing blacklist is keyed by the raw token string, so
// "revoke every session of account X" cannot be expressed by blacklisting: the server only
// sees the tokens it is handed.
//
// Instead every identity row carries a session_epoch counter and every token carries the
// epoch it was minted under. Revoking increments the counter once; from then on every token
// whose claim no longer matches the row is rejected, on any device, without enumerating
// tokens. A monotonic counter was chosen over a "password changed at" timestamp because JWT
// iat has one-second resolution: a token minted in the same second as the reset would compare
// as "not older than" the reset and survive it. The counter has no such window.
//
// password_changed_at is still stamped (audit: when were this account's sessions revoked) but
// no decision reads it.

// identityModelFor maps a principal type to the table that owns its password. It is the one
// place that knows the three identity tables, so a future reset path cannot revoke the wrong
// domain's sessions by picking a different model.
func identityModelFor(principalType utils.PrincipalType) (interface{}, error) {
	switch principalType {
	case utils.PrincipalSystemAdmin:
		return &system.SysAdminProfile{}, nil
	case utils.PrincipalAgent:
		return &dxapi.DxAgentProfile{}, nil
	case utils.PrincipalCustomer:
		return &bxapiModel.BxsUserProfile{}, nil
	default:
		return nil, errors.New("session revocation: unknown principal type")
	}
}

// RevokeSessions invalidates every session token already issued for one account.
//
// It increments session_epoch on the account row (and records the moment). Every guard
// compares the token's SessionEpoch claim to that column, so every token minted before the
// call — the caller's, a thief's, and every other device's — is rejected from the next
// request on. Tokens minted after the call (a fresh login) carry the new epoch and keep
// working.
//
// db may be a transaction handle so a reset can write the new password and the revocation in
// one atomic step; pass nil to use global.GVA_DB.
func (jwtService *JwtService) RevokeSessions(db *gorm.DB, principalType utils.PrincipalType, id uint) error {
	if db == nil {
		db = global.GVA_DB
	}
	if db == nil {
		return errors.New("session revocation: db not init")
	}
	if id == 0 {
		return errors.New("session revocation: account id is required")
	}
	model, err := identityModelFor(principalType)
	if err != nil {
		return err
	}
	res := db.Model(model).Where("id = ?", id).Updates(map[string]interface{}{
		"session_epoch":       gorm.Expr("session_epoch + 1"),
		"password_changed_at": time.Now(),
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("session revocation: account not found")
	}
	return nil
}

// SessionRejected reports whether the token was minted under an epoch the account has since
// left. It is the runtime half of RevokeSessions: the guard calls it for every guarded
// request, on every domain, instead of repeating the comparison in three places.
func (jwtService *JwtService) SessionRejected(principalType utils.PrincipalType, id, tokenEpoch uint) (bool, error) {
	if global.GVA_DB == nil || id == 0 {
		return false, nil
	}
	model, err := identityModelFor(principalType)
	if err != nil {
		return false, nil
	}
	var row struct {
		SessionEpoch uint `gorm:"column:session_epoch"`
	}
	if err := global.GVA_DB.Model(model).Select("session_epoch").
		Where("id = ?", id).Take(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return tokenEpoch != row.SessionEpoch, nil
}

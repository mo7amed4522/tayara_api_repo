package system

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"mime/multipart"

	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/model/system"
	"github.com/mo7amed4522/tayara_api/model/system/request"
	"github.com/mo7amed4522/tayara_api/utils"
	"github.com/mo7amed4522/tayara_api/utils/upload"
	"gorm.io/gorm"
)

type SysAdminProfileServices struct{}

var jwtService = &JwtService{}

var SysAdminProfileServiceApp = new(SysAdminProfileServices)

//	@author:		[mo7amed4522](https://github.com/mo7amed4522)
//	@function:		Register
//	@description:	Register
//	@param:			u model.SysAdminProfile
//	@return:		admin system.SysAdminProfile, err error
//
// PH1-10: registration of a system admin is a privileged account mutation, so every
// attempt — accepted or rejected — appends a row to sys_account_audit. The X-Admin-Key
// check lives here (not in the handler) because the service is what records the attempt;
// the handler only passes the presented key, the client ip and the request id in.
func (sysAdminProfileServices *SysAdminProfileServices) Register(u request.SysRegisterReq, headerImage *multipart.FileHeader, providedKey, requestIP, requestID string) (userInter system.SysAdminProfile, err error) {
	// Re-check the key: a caller that reaches the service directly (CLI, job) must not
	// bypass the guard the route applies.
	if err := sysAdminProfileServices.VerifyRegistrationKey(providedKey, requestIP, requestID); err != nil {
		return userInter, err
	}
	var user system.SysAdminProfile
	lookupErr := global.GVA_DB.Where("email = ?", u.Email).First(&user).Error
	if lookupErr == nil { // Check if the username is registered
		recordRegistrationFailure(AccountAuditReasonValidation, providedKey, requestIP, requestID)
		return userInter, errors.New("email already registered")
	}
	if !errors.Is(lookupErr, gorm.ErrRecordNotFound) {
		recordRegistrationFailure(AccountAuditReasonDBError, providedKey, requestIP, requestID)
		return userInter, errors.New("registration failed, please retry")
	}
	if headerImage != nil {
		headerImgURL, _, err := upload.NewOss().UploadFileWithPath(headerImage, "system/profile-images")
		if err != nil {
			recordRegistrationFailure(AccountAuditReasonValidation, providedKey, requestIP, requestID)
			return system.SysAdminProfile{}, err
		}
		u.HeaderImg = headerImgURL
	}
	user = system.SysAdminProfile{
		Username:         u.Username,
		Password:         utils.BcryptHash(u.Password),
		NickName:         u.NickName,
		PhoneCountryCode: u.PhoneCountryCode,
		Phone:            u.Phone,
		Email:            u.Email,
		HeaderImg:        u.HeaderImg,
		Department:       u.Department,
		JobTitle:         u.JobTitle,
	}
	if err := global.GVA_DB.Create(&user).Error; err != nil {
		recordRegistrationFailure(AccountAuditReasonDBError, providedKey, requestIP, requestID)
		return user, err
	}
	// Written after the insert succeeded: the row records the fact of the commit.
	AccountAuditServiceApp.Record(AccountAuditEvent{
		Actor:        AccountAuditActorSuperAdminKey,
		ActorKeyHash: HashActorKey(providedKey),
		TargetType:   AccountAuditTargetSystemAdmin,
		TargetID:     user.ID,
		Action:       AccountAuditActionAdminRegistrationCreate,
		Outcome:      AccountAuditOutcomeSuccess,
		RequestIP:    requestIP,
		RequestID:    requestID,
	})
	return
}

// VerifyRegistrationKey checks the presented X-Admin-Key against system.super-admin-key and
// audits a rejection. It fails closed: with no key configured, registration is disabled and
// the attempt is recorded as invalid_super_admin_key (no key can ever match an empty one).
// The comparison is constant-time so the check is not a timing oracle on the key.
func (sysAdminProfileServices *SysAdminProfileServices) VerifyRegistrationKey(providedKey, requestIP, requestID string) error {
	configured := global.GVA_CONFIG.System.SuperAdminKey
	if configured == "" {
		recordRegistrationFailure(AccountAuditReasonInvalidKey, providedKey, requestIP, requestID)
		return errors.New("System admin registration is disabled: set system.super-admin-key")
	}
	if subtle.ConstantTimeCompare([]byte(providedKey), []byte(configured)) != 1 {
		recordRegistrationFailure(AccountAuditReasonInvalidKey, providedKey, requestIP, requestID)
		return errors.New("Unauthorized: invalid admin key")
	}
	return nil
}

// recordRegistrationFailure appends a failure row for a rejected registration attempt. The
// presented key is reduced to its hash before it reaches the row. A rejected attempt created
// no account, so the row carries no target (TargetID stays 0 and TargetType stays empty).
func recordRegistrationFailure(reason, providedKey, requestIP, requestID string) {
	AccountAuditServiceApp.Record(AccountAuditEvent{
		Actor:         AccountAuditActorSuperAdminKey,
		ActorKeyHash:  HashActorKey(providedKey),
		Action:        AccountAuditActionAdminRegistrationCreate,
		Outcome:       AccountAuditOutcomeFailure,
		FailureReason: reason,
		RequestIP:     requestIP,
		RequestID:     requestID,
	})
}

//	@author:		[mo7amed4522](https://github.com/mo7amed4522)
//	@function:		Login
//	@description:	Login
//	@param:			u *model.SysAdminProfile
//	@return:		err error, adminInter *model.SysAdminProfile
//
// dummyPasswordHash is a valid bcrypt hash used only to keep login timing uniform
// when the email does not exist, so attackers cannot enumerate accounts by timing.
var dummyPasswordHash = utils.BcryptHash("invalid-account-timing")

func (sysAdminProfileServices *SysAdminProfileServices) Login(u request.SysLoginReq) (userInter *system.SysAdminProfile, err error) {
	if nil == global.GVA_DB {
		return nil, fmt.Errorf("db not init")
	}
	var user system.SysAdminProfile
	err = global.GVA_DB.Where("email = ?", u.Email).First(&user).Error
	if err == nil {
		if ok := utils.BcryptCheck(u.Password, user.Password); !ok {
			return nil, errors.New("invalid email or password")
		}
		return &user, nil
	}
	// Account not found: burn a bcrypt comparison so response timing does not reveal
	// whether the email is registered, then return the same generic error. This
	// removes the previous "record not found" vs "password error" enumeration leak.
	utils.BcryptCheck(u.Password, dummyPasswordHash)
	return nil, errors.New("invalid email or password")
}

// @author:		[mo7amed4522](https://github.com/mo7amed4522)
// @function:		ChangePassword
// @description:	Change password
// @param:			u *model.SysAdminProfile
// @return:		userInter *model.SysAdminProfile,err error
func (sysAdminProfileServices *SysAdminProfileServices) ChangePassword(u *request.SysChangePasswordReq) (err error) {
	var user system.SysAdminProfile
	if err = global.GVA_DB.Where("id = ?", u.ID).First(&user).Error; err != nil {
		return err
	}
	if ok := utils.BcryptCheck(u.OldPassword, user.Password); !ok {
		return errors.New("original password error")
	}
	user.Password = utils.BcryptHash(u.NewPassword)
	err = global.GVA_DB.Save(&user).Error
	return err

}

// @author:		[mo7amed4522](https://github.com/mo7amed4522)
// @function:		UpdatePassword
// @description:	Update password
// @param:			u *model.SysAdminProfile, newPassword string
// @return:		userInter *model.SysAdminProfile,err error
func (sysAdminProfileServices *SysAdminProfileServices) UpdatePassword(u *system.SysAdminProfile, newPassword string) (userInter *system.SysAdminProfile, err error) {
	var user system.SysAdminProfile
	if err = global.GVA_DB.Where("id = ?", u.ID).First(&user).Error; err != nil {
		return nil, err
	}
	user.Password = utils.BcryptHash(newPassword)
	err = global.GVA_DB.Save(&user).Error
	return &user, err

}

// @author:		[mo7amed4522](https://github.com/mo7amed4522)
// @function:		SetSelfInfo
// @description:	Set user info
// @param:			reqUser model.SysAdminProfile
// @return:		err error, user system.SysAdminProfile
func (sysAdminProfileServices *SysAdminProfileServices) SetSelfInfo(req system.SysAdminProfile) error {
	return global.GVA_DB.Model(&system.SysAdminProfile{}).
		Where("id=?", req.ID).
		Updates(req).Error
}

// @author:		[mo7amed4522](https://github.com/mo7amed4522)
// @function:		FindUserById
// @description:	Get user info by id
// @param:			id int
// @return:		err error, user *system.SysAdminProfile
func (sysAdminProfileServices *SysAdminProfileServices) FindUserById(id int) (user *system.SysAdminProfile, err error) {
	var u system.SysAdminProfile
	err = global.GVA_DB.Where("id = ?", id).First(&u).Error
	return &u, err
}

// @author:		[mo7amed4522](https://github.com/mo7amed4522)
// @function:		Logout
// @description:	Logout user
// @param:			username string
// @return:		err error
func (sysAdminProfileServices *SysAdminProfileServices) Logout(username string) error {
	if username == "" {
		return errors.New("username cannot be empty")
	}
	jwtStr, err := jwtService.GetRedisJWT(username)
	if err != nil {
		return nil
	}

	var blackJWT system.JwtBlacklist
	blackJWT.Jwt = jwtStr
	if err := jwtService.JsonInBlacklist(blackJWT); err != nil {
		return fmt.Errorf("failed to add JWT to blacklist: %v", err)
	}

	if err := global.GVA_REDIS.Del(context.Background(), username).Err(); err != nil {
		return fmt.Errorf("failed to delete JWT from Redis: %v", err)
	}

	return nil
}

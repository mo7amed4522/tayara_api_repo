package request

import (
	"time"

	commonReq "github.com/mo7amed4522/tayara_api/model/common/request"
)

type UserRegisterReq struct {
	FullName         string `json:"fullName" binding:"required"`
	Username         string `json:"username" binding:"required"`
	Password         string `json:"password" binding:"required,min=6"`
	NickName         string `json:"nickName"`
	Email            string `json:"email" binding:"required,email"`
	PhoneCountryCode string `json:"phoneCountryCode"`
	Phone            string `json:"phone"`
	Nationality      string `json:"nationality"`
}

type UserLoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type FirebaseLoginReq struct {
	IDToken   string `json:"idToken" binding:"required"`
	DeviceID  string `json:"device_id"`
	Platform  string `json:"platform"`
	PushToken string `json:"push_token"`
}

type UserBlockReq struct {
	UserID uint   `json:"userId" binding:"required"`
	Reason string `json:"reason"`
}

type UserPageReq struct {
	commonReq.PageInfo
	Status string `json:"status" form:"status"`
}

type ChangeUserPasswordReq struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=6"`
}

type UserUpdateProfileReq struct {
	FullName         string     `json:"fullName"`
	NickName         string     `json:"nickName"`
	Email            string     `json:"email" binding:"omitempty,email"`
	PhoneCountryCode string     `json:"phoneCountryCode"`
	Phone            string     `json:"phone"`
	Nationality      string     `json:"nationality"`
	DateOfBirth      *time.Time `json:"dateOfBirth"`
	HeaderImg        string     `json:"headerImg"`
}

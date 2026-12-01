package system

import (
	"mime/multipart"

	"github.com/gin-gonic/gin"
	"github.com/mo7amed4522/tayara_api/middleware"
	"github.com/mo7amed4522/tayara_api/model/common/response"
	"github.com/mo7amed4522/tayara_api/model/system"
	"github.com/mo7amed4522/tayara_api/model/system/request"
	req "github.com/mo7amed4522/tayara_api/model/system/request"
	res "github.com/mo7amed4522/tayara_api/model/system/response"
	"github.com/mo7amed4522/tayara_api/utils"
)

type SysAdminProfileApi struct{}

// Register
//
//	@Tags		SystemAuth
//	@Summary	Register system admin (requires X-Admin-Key header)
//	@Produce	application/json
//	@Param		X-Admin-Key	header		string				true	"Super-admin secret key"
//	@Param		data		body		req.SysRegisterReq	true	"register"
//	@Success	200			{object}	response.Response
//	@Router		/api/v1/system/register [post]
func (SysAdminProfileApi) Register(c *gin.Context) {
	// Check admin key before the body is read. Fail closed: if no key is configured, admin
	// registration is disabled entirely rather than left open. Set `system.super-admin-key`
	// to enable it. PH1-10: the check (and its audit row) lives in the service; the handler
	// only supplies the presented key, the client ip and the request id.
	if err := sysAdminProfile.VerifyRegistrationKey(c.GetHeader("X-Admin-Key"), c.ClientIP(), requestID(c)); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	var req request.SysRegisterReq
	var headerImageFile = (*multipart.FileHeader)(nil)
	// Handle both JSON and multipart/form-data
	if c.ContentType() == "multipart/form-data" {
		// Bind form data
		if err := c.ShouldBind(&req); err != nil {
			response.FailWithMessage(err.Error(), c)
			return
		}
		// Try to get the image file (try both common field names)
		if file, err := c.FormFile("headerImage"); err == nil {
			headerImageFile = file
		} else if file, err := c.FormFile("headerImg"); err == nil {
			headerImageFile = file
		} else if file, err := c.FormFile("header_img"); err == nil {
			headerImageFile = file
		}
	} else if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	// Call the service with both request and optional image
	user, err := sysAdminProfile.Register(req, headerImageFile, c.GetHeader("X-Admin-Key"), c.ClientIP(), requestID(c))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithData(user, c)
}

// requestID returns the request correlation id the audit row records. The API has no
// request-id middleware, so the caller's X-Request-ID is used when present and "" otherwise.
func requestID(c *gin.Context) string {
	if id := c.GetHeader("X-Request-ID"); id != "" {
		return id
	}
	return ""
}

// Login
//
//	@Tags		SystemAuth
//	@Summary	System login
//	@Produce	application/json
//	@Param		data	body		req.SysLoginReq	true	"login"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/system/login [post]
func (sysAdminProfileApi SysAdminProfileApi) Login(c *gin.Context) {
	var req req.SysLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	user, err := sysAdminProfile.Login(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	sysAdminProfileApi.TokenNext(c, middleware.SystemTokenHeader, *user)
}

// ChangePassword
//
//	@Tags		SystemAuth
//	@Summary	Change system password
//	@Security	ApiKeyAuth
//	@Produce	application/json
//	@Param		data	body		req.SysChangePasswordReq	true	"password"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/system/change-password [post]
func (sysAdminProfileApi SysAdminProfileApi) ChangePassword(c *gin.Context) {
	var req req.SysChangePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	adminID, ok := utils.GetPrincipalID(c, utils.PrincipalSystemAdmin)
	if !ok {
		response.FailWithMessage("unauthorized admin", c)
		return
	}
	req.ID = adminID
	if err := sysAdminProfile.ChangePassword(&req, c.ClientIP(), requestID(c)); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("Password changed", c)
}

// ForgotPassword
//
//	@Tags		SystemAuth
//	@Summary	Request a password-reset email for an admin
//	@Produce	application/json
//	@Param		data	body		req.SysForgotPasswordReq	true	"email"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/system/forgot-password [post]
func (sysAdminProfileApi SysAdminProfileApi) ForgotPassword(c *gin.Context) {
	var req req.SysForgotPasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := sysAdminProfile.RequestForgotPassword(req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("If the account exists, a reset link was emailed", c)
}

// ResetPassword
//
//	@Tags		SystemAuth
//	@Summary	Reset an admin password using a one-time emailed token
//	@Produce	application/json
//	@Param		data	body		req.SysResetPasswordReq	true	"token + new password"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/system/reset-password [post]
func (sysAdminProfileApi SysAdminProfileApi) ResetPassword(c *gin.Context) {
	var req req.SysResetPasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := sysAdminProfile.ResetPassword(req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("Password reset", c)
}

// JobRegistry
//
//	@Tags		System
//	@Summary	Admin views the platform's scheduled jobs (cron registry)
//	@Produce	application/json
//	@Success	200	{object}	response.Response
//	@Router		/api/v1/system/jobs [get]
func (sysAdminProfileApi SysAdminProfileApi) JobRegistry(c *gin.Context) {
	jobs := sysAdminProfile.SystemConfigService.JobRegistry()
	response.OkWithData(jobs, c)
}

// helper func
func (SysAdminProfileApi) TokenNext(c *gin.Context, headerName string, user system.SysAdminProfile) {
	result, err := middleware.IssueDomainToken(user, headerName)
	if err != nil {
		response.FailWithMessage("Failed to get token", c)
		return
	}
	c.Header(headerName, result.Token)
	middleware.SetDomainTokenCookie(c.Request.Host, headerName, result.Token, middleware.DomainTokenMaxAge(result.ExpiresAt), c.SetCookie)
	response.OkWithDetailed(res.SysLoginResponse{
		Admin:     user,
		Token:     result.Token,
		ExpiresAt: result.ExpiresAt,
	}, "Login success", c)
}

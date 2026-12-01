package dxapi

import (
	"errors"
	"fmt"
	"time"

	"github.com/mo7amed4522/tayara_api/constants"
	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/model/dxapi"
	dxapiReq "github.com/mo7amed4522/tayara_api/model/dxapi/request"
	dxapiResp "github.com/mo7amed4522/tayara_api/model/dxapi/response"
	"github.com/mo7amed4522/tayara_api/model/engage"
	systemService "github.com/mo7amed4522/tayara_api/service/system"
	"github.com/mo7amed4522/tayara_api/utils"
	"gorm.io/gorm"
)

type AgentServices struct{}

// agentLoginAdapter lets utils.LoginToken treat an agent as the system.Login interface
// (the agent model exposes GetAgentname/GetAgentId instead of the system method names).
type agentLoginAdapter struct{ agent *dxapi.DxAgentProfile }

func (a agentLoginAdapter) GetUsername() string { return a.agent.GetAgentname() }
func (a agentLoginAdapter) GetNickname() string { return a.agent.CompanyName }
func (a agentLoginAdapter) GetUserId() uint     { return a.agent.ID }
func (a agentLoginAdapter) GetUserInfo() any    { return a.agent }
func (a agentLoginAdapter) GetSessionEpoch() uint {
	return a.agent.SessionEpoch
}

// Register creates a pending-approval agent account (public).
func (s *AgentServices) Register(req dxapiReq.AgentRegisterReq) (*dxapi.DxAgentProfile, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	var exists dxapi.DxAgentProfile
	if err := global.GVA_DB.Where("business_email = ?", req.BusinessEmail).First(&exists).Error; err == nil {
		return nil, errors.New("business email already registered")
	}
	planID := req.PlanID
	agent := &dxapi.DxAgentProfile{
		CompanyName:      req.CompanyName,
		ResponsibleName:  req.ResponsibleName,
		BusinessEmail:    req.BusinessEmail,
		Password:         utils.BcryptHash(req.Password),
		PhoneCountryCode: req.PhoneCountryCode,
		Phone:            req.Phone,
		Country:          req.Country,
		CompanyAddress:   req.CompanyAddress,
		LicenseNumber:    req.LicenseNumber,
		PlanID:           planID,
		Status:           constants.AgentStatusPending,
	}
	if err := global.GVA_DB.Create(agent).Error; err != nil {
		return nil, err
	}
	return agent, nil
}

// Login authenticates an agent and issues the Manage (A-token) JWT.
func (s *AgentServices) Login(req dxapiReq.AgentLoginReq) (*dxapiResp.AgentLoginResponse, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	var agent dxapi.DxAgentProfile
	if err := global.GVA_DB.Where("business_email = ?", req.BusinessEmail).First(&agent).Error; err != nil {
		// PH1-11: the email is unknown (or the lookup failed). Burn one real bcrypt comparison
		// so the miss costs the same as an existing agent with a wrong password — otherwise
		// the response time is an email-enumeration oracle. Applies to every error, not just
		// not-found, so a db error cannot become the fast path.
		utils.BurnPasswordCheck(req.Password)
		return nil, errors.New("invalid email or password")
	}
	if !utils.BcryptCheck(req.Password, agent.Password) {
		return nil, errors.New("invalid email or password")
	}
	if agent.Status != constants.AgentStatusActive {
		return nil, errors.New("agent account is not active (pending approval / suspended / rejected)")
	}
	adapter := agentLoginAdapter{agent: &agent}
	token, claims, err := utils.LoginAgentToken(adapter)
	if err != nil {
		return nil, err
	}
	// persist the last-login timestamp
	now := time.Now()
	_ = global.GVA_DB.Model(&dxapi.DxAgentProfile{}).Where("id = ?", agent.ID).
		Update("last_login_at", &now).Error
	return &dxapiResp.AgentLoginResponse{
		Agent:     agent,
		Token:     token,
		ExpiresAt: claims.RegisteredClaims.ExpiresAt.Unix() * 1000,
	}, nil
}

// GetProfile returns an agent's own profile by id, projected for the vendor's own eyes: their
// commercial terms and contact data are theirs, the reviewer's identity and plan are not.
func (s *AgentServices) GetProfile(agentID uint) (*dxapiResp.AgentOwnProfile, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	var agent dxapi.DxAgentProfile
	if err := global.GVA_DB.First(&agent, agentID).Error; err != nil {
		return nil, errors.New("agent not found")
	}
	rating, count := s.publicRating(agentID)
	view := dxapiResp.AgentOwnProfileFrom(agent, rating, count)
	return &view, nil
}

// publicRating is the aggregate rating the public profile shows; an agent may see its own.
// A failed aggregate degrades to zero rather than failing the whole profile read.
func (s *AgentServices) publicRating(agentID uint) (float64, int) {
	var avg *float64
	var count int64
	if global.GVA_DB == nil {
		return 0, 0
	}
	if err := global.GVA_DB.Model(&engage.Review{}).
		Where("agent_id = ? AND review_status = ?", agentID, constants.ReviewStatusActive).
		Select("AVG(rating) as avg, COUNT(*) as cnt").
		Row().Scan(&avg, &count); err != nil || avg == nil {
		return 0, int(count)
	}
	return float64(int(*avg*100+0.5)) / 100, int(count)
}

// ChangePassword updates the agent's own password after verifying the old one.
//
// PH1-13: the write and the session revocation share one transaction, so an agent can never be
// left with a rotated password and a session minted before it. The old password is checked
// first, outside the transaction, so a failed attempt revokes nothing (no DoS primitive).
func (s *AgentServices) ChangePassword(agentID uint, req dxapiReq.ChangeAgentPasswordReq, requestIP, requestID string) error {
	recordFailure := func(reason string, id uint) {
		systemService.AccountAuditServiceApp.RecordPasswordChange(
			systemService.AccountAuditActionAgentPasswordChange, systemService.AccountAuditTargetAgent,
			id, systemService.AccountAuditOutcomeFailure, reason, requestIP, requestID)
	}
	if global.GVA_DB == nil {
		recordFailure(systemService.AccountAuditReasonDBError, agentID)
		return errors.New("db not init")
	}
	var agent dxapi.DxAgentProfile
	if err := global.GVA_DB.First(&agent, agentID).Error; err != nil {
		recordFailure(systemService.AccountAuditReasonDBError, agentID)
		return errors.New("agent not found")
	}
	if !utils.BcryptCheck(req.OldPassword, agent.Password) {
		recordFailure(systemService.AccountAuditReasonInvalidOldPassword, agent.ID)
		return errors.New("old password is incorrect")
	}
	revokeFailed := false
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&dxapi.DxAgentProfile{}).Where("id = ?", agent.ID).
			Update("password", utils.BcryptHash(req.NewPassword)).Error; err != nil {
			return err
		}
		if err := (&systemService.JwtService{}).RevokeSessions(tx, utils.PrincipalAgent, agent.ID); err != nil {
			revokeFailed = true
			return fmt.Errorf("password change could not revoke existing sessions: %w", err)
		}
		return nil
	})
	if err != nil {
		reason := systemService.AccountAuditReasonDBError
		if revokeFailed {
			reason = systemService.AccountAuditReasonRevokeFailed
		}
		recordFailure(reason, agent.ID)
		return err
	}
	systemService.AccountAuditServiceApp.RecordPasswordChange(
		systemService.AccountAuditActionAgentPasswordChange, systemService.AccountAuditTargetAgent,
		agent.ID, systemService.AccountAuditOutcomeSuccess, "", requestIP, requestID)
	return nil
}

// --- admin actions ---

// Approve approves a pending agent and sets commission % + SLA hours at approval.
func (s *AgentServices) Approve(adminID uint, req dxapiReq.AgentApproveReq) (*dxapi.DxAgentProfile, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	var agent dxapi.DxAgentProfile
	if err := global.GVA_DB.First(&agent, req.AgentID).Error; err != nil {
		return nil, errors.New("agent not found")
	}
	if agent.Status != constants.AgentStatusPending {
		return nil, errors.New("only pending agents can be approved")
	}
	now := time.Now()
	commission := req.CommissionPercent
	if commission == 0 {
		// default from the agent's plan
		if agent.PlanID != nil {
			var plan dxapi.AgentPlan
			if err := global.GVA_DB.First(&plan, *agent.PlanID).Error; err == nil {
				commission = plan.DefaultCommissionPercent
			}
		}
	}
	updates := map[string]interface{}{
		"status": constants.AgentStatusActive, "approved_by": adminID, "approved_at": &now,
	}
	if commission > 0 {
		updates["commission_percent"] = commission
	}
	if req.SLAHours > 0 {
		updates["sla_hours"] = req.SLAHours
	}
	if err := global.GVA_DB.Model(&dxapi.DxAgentProfile{}).Where("id = ?", agent.ID).Updates(updates).Error; err != nil {
		return nil, err
	}
	agent.Status = constants.AgentStatusActive
	return &agent, nil
}

// Reject marks a pending agent rejected with a reason.
func (s *AgentServices) Reject(adminID uint, req dxapiReq.AgentRejectReq) (*dxapi.DxAgentProfile, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	var agent dxapi.DxAgentProfile
	if err := global.GVA_DB.First(&agent, req.AgentID).Error; err != nil {
		return nil, errors.New("agent not found")
	}
	now := time.Now()
	if err := global.GVA_DB.Model(&dxapi.DxAgentProfile{}).Where("id = ?", agent.ID).Updates(map[string]interface{}{
		"status": constants.AgentStatusRejected, "rejected_reason": req.Reason,
		"approved_by": adminID, "approved_at": &now,
	}).Error; err != nil {
		return nil, err
	}
	agent.Status = constants.AgentStatusRejected
	return &agent, nil
}

// Suspend suspends (or reactivates) an active/suspended agent.
func (s *AgentServices) Suspend(adminID uint, req dxapiReq.AgentSuspendReq) (*dxapi.DxAgentProfile, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	var agent dxapi.DxAgentProfile
	if err := global.GVA_DB.First(&agent, req.AgentID).Error; err != nil {
		return nil, errors.New("agent not found")
	}
	target := constants.AgentStatusSuspended
	if agent.Status == constants.AgentStatusSuspended {
		target = constants.AgentStatusActive
	}
	if err := global.GVA_DB.Model(&dxapi.DxAgentProfile{}).Where("id = ?", agent.ID).Updates(map[string]interface{}{
		"status": target, "approved_by": adminID,
	}).Error; err != nil {
		return nil, err
	}
	agent.Status = target
	return &agent, nil
}

// AddNote appends an internal admin note to an agent.
func (s *AgentServices) AddNote(adminID uint, req dxapiReq.AgentNoteReq) (*dxapi.AgentNote, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	note := &dxapi.AgentNote{AgentID: req.AgentID, AdminID: adminID, NoteText: req.NoteText}
	if err := global.GVA_DB.Create(note).Error; err != nil {
		return nil, err
	}
	return note, nil
}

// List returns agents (admin: all; scoped by status filter).
func (s *AgentServices) List(req dxapiReq.AgentPageReq) ([]dxapi.DxAgentProfile, int64, int64, error) {
	if global.GVA_DB == nil {
		return nil, 0, 0, errors.New("db not init")
	}
	db := global.GVA_DB.Model(&dxapi.DxAgentProfile{})
	if req.Status != "" {
		db = db.Where("status = ?", req.Status)
	}
	var list []dxapi.DxAgentProfile
	pr, err := utils.PaginateWithCustomQuery(db, db.Order("created_at desc"), req.Page, req.PageSize, &list)
	if err != nil {
		return nil, 0, 0, err
	}
	return list, pr.Total, pr.TotalPage, nil
}

// GetAdminDetail returns an agent with its documents + notes (admin view).
func (s *AgentServices) GetAdminDetail(agentID uint) (*dxapiResp.AgentDetail, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	var agent dxapi.DxAgentProfile
	if err := global.GVA_DB.First(&agent, agentID).Error; err != nil {
		return nil, errors.New("agent not found")
	}
	var documents []dxapi.AgentDocument
	var notes []dxapi.AgentNote
	_ = global.GVA_DB.Where("agent_id = ?", agentID).Order("created_at desc").Find(&documents).Error
	_ = global.GVA_DB.Where("agent_id = ?", agentID).Order("created_at desc").Find(&notes).Error
	// Admin view: every column the reviewer needs, password never declared.
	return &dxapiResp.AgentDetail{AgentAdminView: dxapiResp.AgentAdminViewFrom(agent), Documents: documents, Notes: notes}, nil
}

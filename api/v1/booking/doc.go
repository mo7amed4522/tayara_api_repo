package booking

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mo7amed4522/tayara_api/constants"
	"github.com/mo7amed4522/tayara_api/global"
	bookingReq "github.com/mo7amed4522/tayara_api/model/booking/request"
	commonReq "github.com/mo7amed4522/tayara_api/model/common/request"
	"github.com/mo7amed4522/tayara_api/model/common/response"
	serviceBooking "github.com/mo7amed4522/tayara_api/service/booking"
	"github.com/mo7amed4522/tayara_api/utils"
	"github.com/mo7amed4522/tayara_api/utils/signedurl"
	"github.com/mo7amed4522/tayara_api/utils/upload"
)

type DocApi struct{}

// DocumentURLResp is a signed, expiring download link. The token is bound to the document, the
// requesting principal and the purpose, and it is short-lived (storage.signed-url-ttl-seconds).
type DocumentURLResp struct {
	URL        string `json:"url"`
	ExpiresAt  string `json:"expiresAt"`
	Purpose    string `json:"purpose"`
	Kind       string `json:"kind"`
	DocumentID uint   `json:"documentId"`
}

// SubmitDocuments
//
//	@Tags		Booking
//	@Summary	User submits (or resubmits) traveler documents
//	@Accept		multipart/form-data
//	@Produce	application/json
//	@Param		payload	formData	string	false	"JSON {bookingId, documents:[{travelerId, documentTypeId}]}"
//	@Param		files	formData	file	false	"one file per document entry, in the same order"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/booking/documents [post]
func (DocApi) SubmitDocuments(c *gin.Context) {
	userID, ok := utils.GetPrincipalID(c, utils.PrincipalCustomer)
	if !ok {
		response.FailWithError(response.WithCode(constants.CodeUnauthorized, "unauthorized user"), c)
		return
	}
	raw := c.PostForm("payload")
	if strings.TrimSpace(raw) == "" {
		response.FailWithError(response.ValidationErr("payload is required (multipart field \"payload\")"), c)
		return
	}
	var req bookingReq.SubmitDocumentsReq
	if err := json.Unmarshal([]byte(raw), &req); err != nil {
		response.FailWithError(response.ValidationErr("payload is not valid JSON"), c)
		return
	}
	if req.BookingID == 0 || len(req.Documents) == 0 {
		response.FailWithError(response.ValidationErr("bookingId and documents are required"), c)
		return
	}

	var files []*multipart.FileHeader
	if form, err := c.MultipartForm(); err == nil && form != nil {
		files = form.File["files"]
	}
	if len(files) != len(req.Documents) {
		response.FailWithError(response.ValidationErr("one uploaded file is required per document entry"), c)
		return
	}
	// The storage key always comes from the uploaded bytes, never from the request body.
	for i := range req.Documents {
		key, name, mime, err := storeBookingUpload(files[i])
		if err != nil {
			response.FailWithError(response.ValidationErr("document upload failed: "+err.Error()), c)
			return
		}
		req.Documents[i].FileURL = key
		req.Documents[i].OriginalName = name
		req.Documents[i].MIME = mime
	}

	if err := bookingService.DocServices.SubmitDocuments(context.Background(), userID, req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("documents submitted", c)
}

// GetUserDocuments
//
//	@Tags		Booking
//	@Summary	User lists their own traveler documents (audited)
//	@Produce	application/json
//	@Param		id	query		int	true	"booking id"
//	@Success	200	{object}	response.Response
//	@Router		/api/v1/booking/documents [get]
func (DocApi) GetUserDocuments(c *gin.Context) {
	userID, ok := utils.GetPrincipalID(c, utils.PrincipalCustomer)
	if !ok {
		response.FailWithMessage("unauthorized user", c)
		return
	}
	var idReq commonReq.GetById
	if err := c.ShouldBindQuery(&idReq); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	list, err := bookingService.DocServices.GetUserDocuments(context.Background(), userID, idReq.Uint())
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(list, c)
}

// GetDocumentURL
//
//	@Tags		Booking
//	@Summary	Customer mints a signed, expiring, single-use URL for one of their documents
//	@Produce	application/json
//	@Param		kind		query		string	true	"booking|traveler"
//	@Param		documentId	query		int		true	"document id"
//	@Success	200			{object}	response.Response
//	@Router		/api/v1/booking/documents/url [get]
func (DocApi) GetDocumentURL(c *gin.Context) {
	issueDocumentURL(c, signedurl.PurposeCustomerFetch)
}

// GetAgentDocumentURL
//
//	@Tags		Booking
//	@Summary	Agent mints a signed, expiring, single-use URL for a document of their booking
//	@Produce	application/json
//	@Param		kind		query		string	true	"booking|traveler"
//	@Param		documentId	query		int		true	"document id"
//	@Success	200			{object}	response.Response
//	@Router		/api/v1/booking/manage/documents/url [get]
func (DocApi) GetAgentDocumentURL(c *gin.Context) {
	issueDocumentURL(c, signedurl.PurposeAgentFetch)
}

// GetAdminDocumentURL
//
//	@Tags		Booking
//	@Summary	Admin mints a signed, expiring URL for any document (re-downloadable for review)
//	@Produce	application/json
//	@Param		kind		query		string	true	"booking|traveler"
//	@Param		documentId	query		int		true	"document id"
//	@Success	200			{object}	response.Response
//	@Router		/api/v1/booking/admin/documents/url [get]
func (DocApi) GetAdminDocumentURL(c *gin.Context) {
	issueDocumentURL(c, signedurl.PurposeAdminFetch)
}

// issueDocumentURL authorizes the read through the document service (which applies the ownership
// predicate and writes the audit row) before any token is minted.
func issueDocumentURL(c *gin.Context, purpose string) {
	scope, ok := utils.ScopeFromContext(c)
	if !ok {
		response.FailWithError(response.WithCode(constants.CodeUnauthorized, "unauthorized"), c)
		return
	}
	// ScopeForPrincipal maps an admin to its own rows; a document route an admin reached is
	// decided by Casbin (PH1-4), and admins review every booking, so the admin path is ScopeAll.
	// The admin id still rides along so the audit row names the actor.
	if purpose == signedurl.PurposeAdminFetch && (scope.Kind == utils.ScopeSelf || scope.Kind == utils.ScopeAll) {
		scope = utils.Scope{Kind: utils.ScopeAll, ID: scope.ID}
	}

	kind := c.DefaultQuery("kind", serviceBooking.DocumentKindBooking)
	docID, err := strconv.ParseUint(c.Query("documentId"), 10, 64)
	if err != nil || docID == 0 {
		response.FailWithError(response.ValidationErr("documentId is required"), c)
		return
	}

	ref, err := bookingService.DocServices.GetDocumentForFetch(scope, kind, uint(docID), purpose)
	if err != nil {
		failDocumentFetch(c, err)
		return
	}

	token, expiresAt, err := signedurl.Sign(signedurl.Payload{
		Kind:        ref.Kind,
		DocumentID:  ref.ID,
		PrincipalID: scope.ID,
		Purpose:     purpose,
	})
	if err != nil {
		response.FailWithError(response.InternalErr("could not sign document link"), c)
		return
	}
	response.OkWithData(DocumentURLResp{
		URL:        documentFetchURL(c, token),
		ExpiresAt:  expiresAt.UTC().Format(time.RFC3339),
		Purpose:    purpose,
		Kind:       ref.Kind,
		DocumentID: ref.ID,
	}, c)
}

// FetchDocument is the only unauthenticated document route: the signed token is the credential.
// It re-runs the ownership check against current database state (a signature proves we minted the
// token, not that access is still granted) and only writes response headers after that check.
func (DocApi) FetchDocument(c *gin.Context) {
	payload, err := signedurl.Verify(c.Query("token"))
	if err != nil {
		// Expired, forged and malformed all answer the same 401 so the route leaks nothing.
		response.FailWithError(response.WithCode(constants.CodeUnauthorized, "invalid or expired document link"), c)
		return
	}

	scope := scopeForDocumentPurpose(payload)
	if scope.IsZero() {
		response.FailWithError(response.WithCode(constants.CodeUnauthorized, "invalid or expired document link"), c)
		return
	}

	// Single-use for customer/agent links: the first fetch after minting wins. Admins
	// legitimately re-download a document during review, so admin links only expire.
	if payload.Purpose != signedurl.PurposeAdminFetch {
		fresh, cerr := signedurl.Consume(payload.TokenID, signedurl.TTL())
		if cerr != nil {
			response.FailWithError(response.InternalErr("document link could not be consumed"), c)
			return
		}
		if !fresh {
			bookingService.DocServices.LogDocumentFetchFailure(payload.Kind, payload.DocumentID, scope, payload.Purpose, "token_reused")
			response.FailWithError(response.WithCode(constants.CodeUnauthorized, "invalid or expired document link"), c)
			return
		}
	}

	ref, err := bookingService.DocServices.GetDocumentForFetch(scope, payload.Kind, payload.DocumentID, payload.Purpose)
	if err != nil {
		failDocumentFetch(c, err)
		return
	}

	// Nothing has been written to the response yet: the authorization decisions are complete.
	if localPath, ok := serviceBooking.LocalDocumentPath(ref.StorageKey); ok {
		c.Header("Content-Type", ref.MimeType)
		c.Header("Content-Disposition", "attachment; filename=\""+utils.SanitizeFilename(ref.OriginalName)+"\"")
		c.Header("Cache-Control", "no-store")
		c.File(localPath)
		return
	}
	// Remote backends cannot be streamed through the OSS interface: hand back the stored key.
	c.Header("Cache-Control", "no-store")
	c.Redirect(http.StatusFound, ref.StorageKey)
}

// scopeForDocumentPurpose rebuilds the scope from the token payload, because the fetch route has
// no authenticated session behind it.
func scopeForDocumentPurpose(p signedurl.Payload) utils.Scope {
	switch p.Purpose {
	case signedurl.PurposeCustomerFetch:
		return utils.ScopeForCustomer(p.PrincipalID)
	case signedurl.PurposeAgentFetch:
		return utils.ScopeForAgent(p.PrincipalID)
	case signedurl.PurposeAdminFetch:
		return utils.Scope{Kind: utils.ScopeAll, ID: p.PrincipalID}
	default:
		return utils.Scope{}
	}
}

// failDocumentFetch translates service errors to the wire. Unscoped -> 403, missing-or-not-yours
// -> 404 (never 403: 403 would confirm the document exists), anything else -> 500.
func failDocumentFetch(c *gin.Context, err error) {
	switch {
	case errors.Is(err, utils.ErrUnscopedRead):
		response.FailWithError(response.ForbiddenErr("document read refused"), c)
	case errors.Is(err, serviceBooking.ErrDocumentNotFound):
		response.FailWithError(response.NotFoundErr("document not found"), c)
	default:
		response.FailWithError(response.InternalErr("document read failed"), c)
	}
}

// documentFetchURL builds the absolute URL of the fetch-by-token route.
func documentFetchURL(c *gin.Context, token string) string {
	base := strings.TrimRight(os.Getenv("PUBLIC_BASE_URL"), "/")
	if base == "" {
		scheme := "http"
		if c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https") {
			scheme = "https"
		}
		base = scheme + "://" + c.Request.Host
	}
	prefix := strings.TrimRight(global.GVA_CONFIG.System.RouterPrefix, "/")
	return base + prefix + "/api/v1/booking/documents/fetch?token=" + url.QueryEscape(token)
}

// storeBookingUpload stores the uploaded bytes through the OSS interface and returns the storage
// key plus the server-derived name and MIME type. The client never supplies any of these.
func storeBookingUpload(file *multipart.FileHeader) (key, name, mime string, err error) {
	if file == nil || file.Size <= 0 {
		return "", "", "", errors.New("file is required")
	}
	publicURL, _, uerr := upload.NewOss().UploadFileWithPath(file, "booking-docs")
	if uerr != nil {
		return "", "", "", uerr
	}
	return publicURL, utils.SanitizeFilename(file.Filename), sniffUploadMime(file), nil
}

func sniffUploadMime(file *multipart.FileHeader) string {
	fallback := mimeForUploadExt(file.Filename)
	f, err := file.Open()
	if err != nil {
		return fallback
	}
	defer func() { _ = f.Close() }()
	head := make([]byte, 512)
	n, _ := io.ReadFull(f, head)
	if n == 0 {
		return fallback
	}
	sniffed := http.DetectContentType(head[:n])
	if sniffed == "application/octet-stream" {
		return fallback
	}
	return sniffed
}

func mimeForUploadExt(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".pdf":
		return "application/pdf"
	case ".doc":
		return "application/msword"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	default:
		return "application/octet-stream"
	}
}

// ApproveDocument
//
//	@Tags		Booking
//	@Summary	Agent approves a traveler document or requests a correction
//	@Produce	application/json
//	@Param		data	body		bookingReq.ApproveDocumentReq	true	"review payload"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/booking/manage/documents/review [post]
func (DocApi) ApproveDocument(c *gin.Context) {
	agentID, ok := utils.GetPrincipalID(c, utils.PrincipalAgent)
	if !ok {
		response.FailWithMessage("unauthorized agent", c)
		return
	}
	var req bookingReq.ApproveDocumentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := bookingService.DocServices.ApproveDocument(context.Background(), agentID, req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("document reviewed", c)
}

// AgentDocuments
//
//	@Tags		Booking
//	@Summary	Agent lists traveler + booking documents for one of their bookings (audited)
//	@Produce	application/json
//	@Param		id	query		int	true	"booking id"
//	@Success	200	{object}	response.Response
//	@Router		/api/v1/booking/manage/documents [get]
func (DocApi) AgentDocuments(c *gin.Context) {
	agentID, ok := utils.GetPrincipalID(c, utils.PrincipalAgent)
	if !ok {
		response.FailWithMessage("unauthorized agent", c)
		return
	}
	var idReq commonReq.GetById
	if err := c.ShouldBindQuery(&idReq); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	travelerDocs, err := bookingService.DocServices.GetAgentTravelerDocuments(context.Background(), agentID, idReq.Uint())
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	bookingDocs, _ := bookingService.DocServices.GetAgentBookingDocuments(context.Background(), agentID, idReq.Uint())
	response.OkWithData(gin.H{"travelerDocuments": travelerDocs, "bookingDocuments": bookingDocs}, c)
}

// UploadBookingDocument
//
//	@Tags		Booking
//	@Summary	Agent uploads a booking-level document (confirmation / issued ticket)
//	@Accept		multipart/form-data
//	@Produce	application/json
//	@Param		bookingId	formData	int		true	"booking id"
//	@Param		docRole		formData	string	true	"agent_confirmation|issued_ticket|kyc_file"
//	@Param		file		formData	file	true	"document file"
//	@Success	200			{object}	response.Response
//	@Router		/api/v1/booking/manage/documents/upload [post]
func (DocApi) UploadBookingDocument(c *gin.Context) {
	agentID, ok := utils.GetPrincipalID(c, utils.PrincipalAgent)
	if !ok {
		response.FailWithMessage("unauthorized agent", c)
		return
	}
	bookingID, err := strconv.ParseUint(c.PostForm("bookingId"), 10, 64)
	if err != nil || bookingID == 0 {
		response.FailWithError(response.ValidationErr("bookingId is required"), c)
		return
	}
	docRole := strings.TrimSpace(c.PostForm("docRole"))
	if docRole == "" {
		response.FailWithError(response.ValidationErr("docRole is required"), c)
		return
	}
	file, err := c.FormFile("file")
	if err != nil {
		response.FailWithError(response.ValidationErr("file is required"), c)
		return
	}
	// The storage key comes from the stored bytes; the request body cannot set it.
	key, name, _, err := storeBookingUpload(file)
	if err != nil {
		response.FailWithError(response.ValidationErr("document upload failed: "+err.Error()), c)
		return
	}
	req := bookingReq.BookingDocumentReq{
		BookingID: uint(bookingID), DocRole: docRole, FileURL: key, OriginalName: name,
	}
	if err := bookingService.DocServices.UploadBookingDocument(context.Background(), "agent", agentID, req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("document uploaded", c)
}

// MarkProcessing
//
//	@Tags		Booking
//	@Summary	Agent marks a booking processing (docs OK + KYC approved)
//	@Produce	application/json
//	@Param		id	query		int	true	"booking id"
//	@Success	200	{object}	response.Response
//	@Router		/api/v1/booking/manage/process [post]
func (DocApi) MarkProcessing(c *gin.Context) {
	agentID, ok := utils.GetPrincipalID(c, utils.PrincipalAgent)
	if !ok {
		response.FailWithMessage("unauthorized agent", c)
		return
	}
	var idReq commonReq.GetById
	if err := c.ShouldBindQuery(&idReq); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := bookingService.DocServices.MarkProcessing(context.Background(), agentID, idReq.Uint()); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("booking processing", c)
}

// IssueBooking
//
//	@Tags		Booking
//	@Summary	Agent issues tickets / confirmation (issued_ready)
//	@Produce	application/json
//	@Param		id	query		int	true	"booking id"
//	@Success	200	{object}	response.Response
//	@Router		/api/v1/booking/manage/issue [post]
func (DocApi) IssueBooking(c *gin.Context) {
	agentID, ok := utils.GetPrincipalID(c, utils.PrincipalAgent)
	if !ok {
		response.FailWithMessage("unauthorized agent", c)
		return
	}
	var idReq commonReq.GetById
	if err := c.ShouldBindQuery(&idReq); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := bookingService.DocServices.IssueBooking(context.Background(), agentID, idReq.Uint()); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("booking issued", c)
}

// CompleteBooking
//
//	@Tags		Booking
//	@Summary	Agent completes a booking (booking_confirmed -> completed)
//	@Produce	application/json
//	@Param		id	query		int	true	"booking id"
//	@Success	200	{object}	response.Response
//	@Router		/api/v1/booking/manage/complete [post]
func (DocApi) CompleteBooking(c *gin.Context) {
	agentID, ok := utils.GetPrincipalID(c, utils.PrincipalAgent)
	if !ok {
		response.FailWithMessage("unauthorized agent", c)
		return
	}
	var idReq commonReq.GetById
	if err := c.ShouldBindQuery(&idReq); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := bookingService.DocServices.CompleteBooking(context.Background(), agentID, idReq.Uint()); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("booking completed", c)
}

// AdminReviewKYC
//
//	@Tags		Booking
//	@Summary	Admin approves or rejects user KYC
//	@Produce	application/json
//	@Param		data	body		bookingReq.KYCReviewReq	true	"kyc review payload"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/booking/admin/kyc [post]
func (DocApi) AdminReviewKYC(c *gin.Context) {
	adminID, ok := utils.GetPrincipalID(c, utils.PrincipalSystemAdmin)
	if !ok {
		response.FailWithMessage("unauthorized admin", c)
		return
	}
	var req bookingReq.KYCReviewReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := bookingService.DocServices.AdminReviewKYC(context.Background(), adminID, req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("KYC reviewed", c)
}

// DocumentAudit
//
//	@Tags		Booking
//	@Summary	Admin views the document-access audit trail
//	@Produce	application/json
//	@Param		data	query		bookingReq.DocumentAuditReq	true	"audit filter"
//	@Success	200		{object}	response.Response
//	@Router		/api/v1/booking/admin/documents/audit [get]
func (DocApi) DocumentAudit(c *gin.Context) {
	var req bookingReq.DocumentAuditReq
	_ = c.ShouldBindQuery(&req)
	list, total, totalPage, err := bookingService.DocServices.DocumentAudit(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{List: list, Total: total, TotalPage: totalPage, Page: req.Page, PageSize: req.PageSize}, "ok", c)
}

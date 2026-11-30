package booking

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/mo7amed4522/tayara_api/constants"
	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/model/booking"
	"github.com/mo7amed4522/tayara_api/model/booking/request"
	"github.com/mo7amed4522/tayara_api/utils"
	"github.com/mo7amed4522/tayara_api/utils/signedurl"
	"gorm.io/gorm"
)

// DocServices owns the Docs / KYC workflow: per-traveler document submission and agent review,
// processing/issuance to COMPLETED, and admin KYC review. Every lifecycle change routes through
// the guarded booking.transition (same red lock as the rest of the booking module).
type DocServices struct{}

// SubmitDocuments records the user's uploaded traveler documents and advances the booking into the
// docs flow. Safe to resubmit after a correction.
func (d DocServices) SubmitDocuments(ctx context.Context, userID uint, req request.SubmitDocumentsReq) error {
	if global.GVA_DB == nil {
		return errors.New("db not init")
	}
	var bk booking.Booking
	if err := global.GVA_DB.Where("id = ? AND user_id = ?", req.BookingID, userID).First(&bk).Error; err != nil {
		return errors.New("booking not found")
	}
	if !(bk.BookingStatus == constants.BookingStatusPaidConfirmed ||
		bk.BookingStatus == constants.BookingStatusDocsPending ||
		bk.BookingStatus == constants.BookingStatusDocsSubmitted ||
		bk.BookingStatus == constants.BookingStatusDocsPendingCorrection) {
		return errors.New("documents can only be submitted during the docs phase")
	}

	for _, doc := range req.Documents {
		if err := d.upsertTravelerDocument(ctx, bk.ID, doc); err != nil {
			return err
		}
	}

	// move the lifecycle forward through the legal edges
	switch bk.BookingStatus {
	case constants.BookingStatusPaidConfirmed:
		_ = d.transition(ctx, bk.ID, constants.BookingStatusDocsPending, constants.TimelineActorUser, userID, "documents phase started")
		fallthrough
	case constants.BookingStatusDocsPending, constants.BookingStatusDocsPendingCorrection:
		if err := d.transition(ctx, bk.ID, constants.BookingStatusDocsSubmitted, constants.TimelineActorUser, userID, "traveler documents submitted"); err != nil {
			return err
		}
	}
	return nil
}

// ApproveDocument approves a traveler document, or requests a correction (which drops the booking
// back to docs_pending_correction so the user can fix it). Agent scoping enforced.
func (d DocServices) ApproveDocument(ctx context.Context, agentID uint, req request.ApproveDocumentReq) error {
	if global.GVA_DB == nil {
		return errors.New("db not init")
	}
	var doc booking.TravelerDocument
	if err := global.GVA_DB.First(&doc, req.DocumentID).Error; err != nil {
		return errors.New("document not found")
	}
	// resolve the owning booking through the traveler and enforce agent scoping
	var tr booking.BookingTraveler
	if err := global.GVA_DB.First(&tr, doc.BookingTravelerID).Error; err != nil {
		return errors.New("traveler not found")
	}
	var bk booking.Booking
	if err := global.GVA_DB.Where("id = ? AND agent_id = ?", tr.BookingID, agentID).First(&bk).Error; err != nil {
		return errors.New("agent does not own this booking")
	}

	status := constants.DocumentStatusApproved
	if !req.Approve {
		status = constants.DocumentStatusPendingCorrection
	}
	if err := global.GVA_DB.Model(&booking.TravelerDocument{}).Where("id = ?", doc.ID).
		Updates(map[string]interface{}{"doc_status": status, "review_note": req.Note}).Error; err != nil {
		return err
	}
	if !req.Approve {
		return d.transition(ctx, bk.ID, constants.BookingStatusDocsPendingCorrection, constants.TimelineActorAgent, agentID, "correction requested")
	}
	return nil
}

// MarkProcessing advances the booking to processing once docs are OK and KYC is approved.
func (d DocServices) MarkProcessing(ctx context.Context, agentID uint, bookingID uint) error {
	if global.GVA_DB == nil {
		return errors.New("db not init")
	}
	var bk booking.Booking
	if err := global.GVA_DB.Where("id = ? AND agent_id = ?", bookingID, agentID).First(&bk).Error; err != nil {
		return errors.New("booking not found")
	}
	if bk.KYCStatus != constants.KYCStatusApproved {
		return errors.New("KYC must be approved before processing")
	}
	if bk.BookingStatus != constants.BookingStatusDocsSubmitted && bk.BookingStatus != constants.BookingStatusKycApproved {
		return errors.New("booking is not ready to process")
	}
	return d.transition(ctx, bookingID, constants.BookingStatusProcessing, constants.TimelineActorAgent, agentID, "documents approved, processing")
}

// IssueBooking advances a processing booking to issued_ready (tickets/confirmation issued).
func (d DocServices) IssueBooking(ctx context.Context, agentID uint, bookingID uint) error {
	return d.transition(ctx, bookingID, constants.BookingStatusIssuedReady, constants.TimelineActorAgent, agentID, "tickets issued")
}

// CompleteBooking advances the booking to completed. Two legal routes exist per the state
// machine: processing -> booking_confirmed -> completed, or issued_ready -> completed directly.
// This picks the route that matches the booking's current state.
func (d DocServices) CompleteBooking(ctx context.Context, agentID uint, bookingID uint) error {
	if global.GVA_DB == nil {
		return errors.New("db not init")
	}
	var bk booking.Booking
	if err := global.GVA_DB.First(&bk, bookingID).Error; err != nil {
		return errors.New("booking not found")
	}
	switch bk.BookingStatus {
	case constants.BookingStatusIssuedReady:
		// direct legal edge issued_ready -> completed
		return d.transition(ctx, bookingID, constants.BookingStatusCompleted, constants.TimelineActorAgent, agentID, "booking completed")
	case constants.BookingStatusProcessing:
		if err := d.transition(ctx, bookingID, constants.BookingStatusBookingConfirmed, constants.TimelineActorAgent, agentID, "booking confirmed"); err != nil {
			return err
		}
		return d.transition(ctx, bookingID, constants.BookingStatusCompleted, constants.TimelineActorAgent, agentID, "booking completed")
	default:
		return errors.New("booking is not in a completable state")
	}
}

// AdminReviewKYC sets the KYC identity axis; approval is required before processing.
func (d DocServices) AdminReviewKYC(ctx context.Context, adminID uint, req request.KYCReviewReq) error {
	if global.GVA_DB == nil {
		return errors.New("db not init")
	}
	status := constants.KYCStatusApproved
	if !req.Approve {
		status = constants.KYCStatusRejected
	}
	if err := global.GVA_DB.Model(&booking.Booking{}).
		Where("id = ?", req.BookingID).
		Updates(map[string]interface{}{"kyc_status": status}).Error; err != nil {
		return err
	}
	utils.LogAccess(global.GVA_DB, req.BookingID, nil, constants.TimelineActorAdmin, adminID, "kyc_review",
		fmt.Sprintf("KYC %s: %s", status, req.Note))
	return nil
}

// UploadBookingDocument attaches a booking-level document (agent confirmation / issued ticket / KYC file).
// The agent must own the booking: the actor cannot attach files to another agent's booking.
func (d DocServices) UploadBookingDocument(ctx context.Context, actorType string, actorID uint, req request.BookingDocumentReq) error {
	if global.GVA_DB == nil {
		return errors.New("db not init")
	}
	var bk booking.Booking
	if err := global.GVA_DB.Where("id = ? AND agent_id = ?", req.BookingID, actorID).First(&bk).Error; err != nil {
		return errors.New("booking not found")
	}
	if req.FileURL == "" {
		return errors.New("document storage key is empty")
	}
	doc := &booking.BookingDocument{
		BookingID: req.BookingID, DocRole: req.DocRole, FileURL: req.FileURL,
		OriginalName: req.OriginalName, UploaderRole: actorType, UploadedBy: actorID, Status: "uploaded",
	}
	return global.GVA_DB.Create(doc).Error
}

// GetAgentBookingDocuments lists booking-level documents the agent owns; access is audited.
func (d DocServices) GetAgentBookingDocuments(ctx context.Context, agentID, bookingID uint) ([]booking.BookingDocument, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	var bk booking.Booking
	if err := global.GVA_DB.Where("id = ? AND agent_id = ?", bookingID, agentID).First(&bk).Error; err != nil {
		return nil, errors.New("booking not found")
	}
	var list []booking.BookingDocument
	if err := global.GVA_DB.Where("booking_id = ?", bookingID).Order("created_at desc").Find(&list).Error; err != nil {
		return nil, err
	}
	for _, row := range list {
		id := row.ID
		utils.LogAccess(global.GVA_DB, bookingID, &id, constants.TimelineActorAgent, agentID, "view", "agent viewed booking document")
	}
	return list, nil
}

// GetAgentTravelerDocuments lists traveler documents for the agent's booking; access is audited.
func (d DocServices) GetAgentTravelerDocuments(ctx context.Context, agentID, bookingID uint) ([]booking.TravelerDocument, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	var bk booking.Booking
	if err := global.GVA_DB.Where("id = ? AND agent_id = ?", bookingID, agentID).First(&bk).Error; err != nil {
		return nil, errors.New("booking not found")
	}
	var travelers []booking.BookingTraveler
	if err := global.GVA_DB.Where("booking_id = ?", bookingID).Find(&travelers).Error; err != nil {
		return nil, err
	}
	var ids []uint
	for _, t := range travelers {
		ids = append(ids, t.ID)
	}
	var list []booking.TravelerDocument
	if len(ids) > 0 {
		if err := global.GVA_DB.Where("booking_traveler_id IN ?", ids).Order("created_at asc").Find(&list).Error; err != nil {
			return nil, err
		}
	}
	for _, row := range list {
		id := row.ID
		utils.LogAccess(global.GVA_DB, bookingID, &id, constants.TimelineActorAgent, agentID, "view", "agent viewed traveler document")
	}
	return list, nil
}

// GetUserDocuments lists a user's own traveler + booking documents; access is audited.
func (d DocServices) GetUserDocuments(ctx context.Context, userID, bookingID uint) ([]booking.TravelerDocument, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	var bk booking.Booking
	if err := global.GVA_DB.Where("id = ? AND user_id = ?", bookingID, userID).First(&bk).Error; err != nil {
		return nil, errors.New("booking not found")
	}
	var travelers []booking.BookingTraveler
	if err := global.GVA_DB.Where("booking_id = ?", bookingID).Find(&travelers).Error; err != nil {
		return nil, err
	}
	var ids []uint
	for _, t := range travelers {
		ids = append(ids, t.ID)
	}
	var list []booking.TravelerDocument
	if len(ids) > 0 {
		if err := global.GVA_DB.Where("booking_traveler_id IN ?", ids).Order("created_at asc").Find(&list).Error; err != nil {
			return nil, err
		}
	}
	for _, row := range list {
		id := row.ID
		utils.LogAccess(global.GVA_DB, bookingID, &id, constants.TimelineActorUser, userID, "view", "user viewed traveler document")
	}
	return list, nil
}

// upsertTravelerDocument inserts or updates a traveler's document (one per type).
func (d DocServices) upsertTravelerDocument(ctx context.Context, bookingID uint, doc request.TravelerDocReq) error {
	var tr booking.BookingTraveler
	if err := global.GVA_DB.First(&tr, doc.TravelerID).Error; err != nil || tr.BookingID != bookingID {
		return errors.New("traveler does not belong to this booking")
	}
	var existing booking.TravelerDocument
	err := global.GVA_DB.Where("booking_traveler_id = ? AND document_type_id = ?", doc.TravelerID, doc.DocumentTypeID).First(&existing).Error
	if err == nil {
		return global.GVA_DB.Model(&booking.TravelerDocument{}).Where("id = ?", existing.ID).
			Updates(map[string]interface{}{"file_url": doc.FileURL, "original_name": doc.OriginalName,
				"mime": doc.MIME, "doc_status": constants.DocumentStatusPending}).Error
	}
	return global.GVA_DB.Create(&booking.TravelerDocument{
		BookingTravelerID: doc.TravelerID, DocumentTypeID: doc.DocumentTypeID,
		FileURL: doc.FileURL, OriginalName: doc.OriginalName, MIME: doc.MIME,
		DocStatus: constants.DocumentStatusPending,
	}).Error
}

// transition is a thin wrapper so DocServices can drive the guarded booking state machine.
func (d DocServices) transition(ctx context.Context, bookingID uint, toStatus, actorType string, actorID uint, notes string) error {
	return (&BookingServices{}).transition(ctx, bookingID, actorID, toStatus, actorType, notes)
}

// DocumentAudit returns the document-access audit trail (admin). Filterable by booking/actor.
func (d DocServices) DocumentAudit(req request.DocumentAuditReq) ([]booking.DocumentAccessLog, int64, int64, error) {
	if global.GVA_DB == nil {
		return nil, 0, 0, errors.New("db not init")
	}
	db := global.GVA_DB.Model(&booking.DocumentAccessLog{})
	if req.BookingID > 0 {
		db = db.Where("booking_id = ?", req.BookingID)
	}
	if req.ActorType != "" {
		db = db.Where("actor_type = ?", req.ActorType)
	}
	if req.ActorID > 0 {
		db = db.Where("actor_id = ?", req.ActorID)
	}
	var list []booking.DocumentAccessLog
	pr, err := utils.PaginateWithCustomQuery(db, db.Order("created_at desc"), req.Page, req.PageSize, &list)
	if err != nil {
		return nil, 0, 0, err
	}
	return list, pr.Total, pr.TotalPage, nil
}

// Document kinds a fetch token can address. They are separate tables with independent id
// sequences, so a kind must travel with the id: the signed token carries both.
const (
	DocumentKindBooking  = "booking"
	DocumentKindTraveler = "traveler"
)

// ErrDocumentNotFound means the document does not exist *within the caller's scope*. It is
// deliberately the same error whether the row is missing or belongs to another tenant, so a
// handler can answer 404 without revealing that the document exists.
var ErrDocumentNotFound = errors.New("document not found")

// DocumentRef is the minimal, server-resolved description of a document that a fetch needs.
// StorageKey is an opaque storage key (never a URL the server follows).
type DocumentRef struct {
	Kind         string
	ID           uint
	BookingID    uint
	StorageKey   string
	MimeType     string
	OriginalName string
}

// GetDocumentForFetch is the single authorization gate for every booking-document fetch.
//
// It re-checks ownership against current database state on every call (a valid token is never
// proof of authorization), and it writes exactly one audit row per attempt, success or failure.
// ScopeAll sees every document; ScopeCustomer/ScopeAgent see only documents whose booking is
// owned by that id; anything else fails closed with utils.ErrUnscopedRead.
func (d DocServices) GetDocumentForFetch(scope utils.Scope, kind string, documentID uint, purpose string) (DocumentRef, error) {
	if err := scope.Check("booking.GetDocumentForFetch"); err != nil {
		auditDocumentFetch(kind, documentID, 0, scope, purpose, false, "unscoped")
		return DocumentRef{}, err
	}
	if !purposeMatchesScope(purpose, scope) {
		auditDocumentFetch(kind, documentID, 0, scope, purpose, false, "purpose_mismatch")
		return DocumentRef{}, utils.ErrUnscopedRead
	}
	ref, err := d.lookupDocumentForFetch(scope, kind, documentID)
	if err != nil {
		reason := "not_found"
		if errors.Is(err, utils.ErrUnscopedRead) {
			reason = "unscoped"
		} else if !errors.Is(err, ErrDocumentNotFound) {
			reason = "internal_error"
		}
		auditDocumentFetch(kind, documentID, 0, scope, purpose, false, reason)
		return DocumentRef{}, err
	}
	auditDocumentFetch(kind, documentID, ref.BookingID, scope, purpose, true, "")
	return ref, nil
}

// lookupDocumentForFetch applies the ownership predicate for the scope's kind.
func (d DocServices) lookupDocumentForFetch(scope utils.Scope, kind string, documentID uint) (DocumentRef, error) {
	if global.GVA_DB == nil {
		return DocumentRef{}, errors.New("db not init")
	}
	if documentID == 0 {
		return DocumentRef{}, ErrDocumentNotFound
	}
	switch kind {
	case DocumentKindBooking:
		var doc booking.BookingDocument
		q := global.GVA_DB.Model(&booking.BookingDocument{})
		switch scope.Kind {
		case utils.ScopeAll:
			// admin path: no join, the route role decides visibility
		case utils.ScopeCustomer:
			q = q.Joins("JOIN bookings ON bookings.id = booking_documents.booking_id").
				Where("bookings.user_id = ?", scope.ID)
		case utils.ScopeAgent:
			q = q.Joins("JOIN bookings ON bookings.id = booking_documents.booking_id").
				Where("bookings.agent_id = ?", scope.ID)
		default:
			return DocumentRef{}, utils.ErrUnscopedRead
		}
		if err := q.Where("booking_documents.id = ?", documentID).First(&doc).Error; err != nil {
			return DocumentRef{}, ErrDocumentNotFound
		}
		return DocumentRef{
			Kind: DocumentKindBooking, ID: doc.ID, BookingID: doc.BookingID,
			StorageKey: doc.FileURL, MimeType: mimeForDocument(doc.OriginalName, ""),
			OriginalName: doc.OriginalName,
		}, nil

	case DocumentKindTraveler:
		var doc booking.TravelerDocument
		q := global.GVA_DB.Model(&booking.TravelerDocument{}).
			Joins("JOIN booking_travelers ON booking_travelers.id = traveler_documents.booking_traveler_id").
			Joins("JOIN bookings ON bookings.id = booking_travelers.booking_id")
		switch scope.Kind {
		case utils.ScopeAll:
		case utils.ScopeCustomer:
			q = q.Where("bookings.user_id = ?", scope.ID)
		case utils.ScopeAgent:
			q = q.Where("bookings.agent_id = ?", scope.ID)
		default:
			return DocumentRef{}, utils.ErrUnscopedRead
		}
		if err := q.Where("traveler_documents.id = ?", documentID).First(&doc).Error; err != nil {
			return DocumentRef{}, ErrDocumentNotFound
		}
		var tr booking.BookingTraveler
		if err := global.GVA_DB.First(&tr, doc.BookingTravelerID).Error; err != nil {
			return DocumentRef{}, ErrDocumentNotFound
		}
		return DocumentRef{
			Kind: DocumentKindTraveler, ID: doc.ID, BookingID: tr.BookingID,
			StorageKey: doc.FileURL, MimeType: mimeForDocument(doc.OriginalName, doc.MIME),
			OriginalName: doc.OriginalName,
		}, nil
	default:
		return DocumentRef{}, ErrDocumentNotFound
	}
}

// purposeMatchesScope refuses a purpose that does not belong to the scope it was passed with,
// so a token minted on a customer route can never be replayed as an admin fetch.
func purposeMatchesScope(purpose string, scope utils.Scope) bool {
	switch purpose {
	case signedurl.PurposeCustomerFetch:
		return scope.Kind == utils.ScopeCustomer
	case signedurl.PurposeAgentFetch:
		return scope.Kind == utils.ScopeAgent
	case signedurl.PurposeAdminFetch:
		return scope.Kind == utils.ScopeAll
	default:
		return false
	}
}

// LogDocumentFetchFailure records a refused fetch that never reached the ownership gate (for
// example a replayed single-use token), so every attempt still leaves an audit trail.
func (d DocServices) LogDocumentFetchFailure(kind string, documentID uint, scope utils.Scope, purpose, reason string) {
	auditDocumentFetch(kind, documentID, 0, scope, purpose, false, reason)
}

// auditDocumentFetch writes the one audit row per fetch attempt. It never records the token or
// any document content: only who asked, what for, and whether it was allowed.
func auditDocumentFetch(kind string, documentID, bookingID uint, scope utils.Scope, purpose string, success bool, reason string) {
	if global.GVA_DB == nil {
		return
	}
	var docID *uint
	if documentID > 0 {
		id := documentID
		docID = &id
	}
	_ = global.GVA_DB.Create(&booking.DocumentAccessLog{
		BookingID:     bookingID,
		DocumentID:    docID,
		DocumentKind:  kind,
		ActorType:     actorTypeForScope(scope),
		ActorID:       scope.ID,
		Action:        "fetch",
		Purpose:       purpose,
		Success:       success,
		FailureReason: reason,
	}).Error
}

func actorTypeForScope(scope utils.Scope) string {
	switch scope.Kind {
	case utils.ScopeAll, utils.ScopeSelf:
		return constants.TimelineActorAdmin
	case utils.ScopeAgent:
		return constants.TimelineActorAgent
	case utils.ScopeCustomer:
		return constants.TimelineActorUser
	default:
		return constants.TimelineActorSystem
	}
}

// mimeForDocument returns the stored MIME when present, else derives it from the file name.
func mimeForDocument(name, stored string) string {
	if stored != "" {
		return stored
	}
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

// LocalDocumentPath resolves a stored document key to an on-disk file path for local storage.
// The key is treated as an opaque storage key: no HTTP request is made and no URL is followed,
// and any key that escapes the storage root is refused.
func LocalDocumentPath(storageKey string) (string, bool) {
	if strings.ToLower(global.GVA_CONFIG.System.OssType) != "local" || storageKey == "" {
		return "", false
	}
	key := storageKey
	if i := strings.Index(key, "://"); i >= 0 {
		scheme := strings.ToLower(key[:i])
		if scheme != "http" && scheme != "https" {
			return "", false
		}
		rest := key[i+3:]
		j := strings.Index(rest, "/")
		if j < 0 {
			return "", false
		}
		key = rest[j+1:]
	}
	key = strings.TrimPrefix(key, "/")
	if prefix := strings.Trim(global.GVA_CONFIG.Local.Path, "/"); prefix != "" {
		if key == prefix {
			return "", false
		}
		key = strings.TrimPrefix(key, prefix+"/")
	}
	key = path.Clean("/" + key)
	if key == "/" || strings.HasPrefix(key, "/../") || key == "/.." {
		return "", false
	}
	root := global.GVA_CONFIG.Local.StorePath
	if root == "" {
		return "", false
	}
	full := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(key, "/")))
	absRoot, err1 := filepath.Abs(root)
	absFull, err2 := filepath.Abs(full)
	if err1 != nil || err2 != nil {
		return "", false
	}
	if absFull != absRoot && !strings.HasPrefix(absFull, absRoot+string(os.PathSeparator)) {
		return "", false
	}
	st, err := os.Stat(absFull)
	if err != nil || st.IsDir() {
		return "", false
	}
	return absFull, true
}

var _ = gorm.ErrRecordNotFound // keep gorm import available for future scoping helpers

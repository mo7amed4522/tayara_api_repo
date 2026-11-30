package request

import (
	commonReq "github.com/mo7amed4522/tayara_api/model/common/request"
)

// TravelerDocReq one document entry submitted for a traveler.
//
// FileURL / OriginalName / MIME are server-managed: the handler fills them from the multipart
// upload. They are deliberately not bindable from JSON (json:"-") so a client can never point a
// document row at an arbitrary URL it controls.
type TravelerDocReq struct {
	TravelerID     uint   `json:"travelerId"`
	DocumentTypeID uint   `json:"documentTypeId"`
	FileURL        string `json:"-"`
	OriginalName   string `json:"-"`
	MIME           string `json:"-"`
}

// SubmitDocumentsReq user submits (or resubmits after correction) traveler documents.
type SubmitDocumentsReq struct {
	BookingID uint             `json:"bookingId" binding:"required"`
	Documents []TravelerDocReq `json:"documents" binding:"required"`
}

// ApproveDocumentReq agent approves a traveler document or requests a correction.
type ApproveDocumentReq struct {
	DocumentID uint   `json:"documentId" binding:"required"`
	Approve    bool   `json:"approve"` // true = approve, false = request correction
	Note       string `json:"note"`
}

// BookingDocumentReq upload a booking-level document (agent confirmation, issued ticket, KYC file).
//
// The file itself arrives as multipart form data; FileURL and OriginalName are set by the server
// from that upload and are not bindable from the client (json:"-").
type BookingDocumentReq struct {
	BookingID    uint   `json:"bookingId" binding:"required"`
	DocRole      string `json:"docRole" binding:"required"` // agent_confirmation|issued_ticket|kyc_file
	FileURL      string `json:"-"`                           // storage key, set by the server
	OriginalName string `json:"-"`                           // sanitized name, set by the server
}

// KYCReviewReq admin approves or rejects the user KYC for a booking.
type KYCReviewReq struct {
	BookingID uint   `json:"bookingId" binding:"required"`
	Approve   bool   `json:"approve"` // true = approved, false = rejected
	Note      string `json:"note"`
}

// DocumentAuditReq paginated document-access audit filter (admin).
type DocumentAuditReq struct {
	commonReq.PageInfo
	BookingID uint   `json:"bookingId" form:"bookingId"`
	ActorID   uint   `json:"actorId" form:"actorId"`
	ActorType string `json:"actorType" form:"actorType"`
}

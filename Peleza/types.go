// Package peleza provides the request and response types for the Peleza API.
package peleza

import "encoding/json"

// ===== Authentication =====

// TokenResponse is the OAuth 2.0 client-credentials token response from
// POST /api/v1/oauth/token.
type TokenResponse struct {
	AccessToken string `json:"access_token"` // Bearer access token
	TokenType   string `json:"token_type"`   // Always "Bearer"
	ExpiresIn   int    `json:"expires_in"`   // Lifetime in seconds (~360)
}

// TokenValidation is the response from GET /api/v1/oauth/validate.
type TokenValidation struct {
	Valid     bool   `json:"valid"`      // Whether the token is currently valid
	ExpiresAt string `json:"expires_at"` // Expiry timestamp
}

// ===== Common response envelope =====

// BaseResponse is the common envelope returned by most Peleza endpoints. It is
// embedded by the typed responses below.
type BaseResponse struct {
	Success      bool   `json:"success"`                 // Whether the operation succeeded
	ResponseCode int    `json:"response_code,omitempty"` // Peleza response code (mirrors HTTP status)
	Message      string `json:"message,omitempty"`       // Human-readable message
	ErrorMessage string `json:"error_message,omitempty"` // Error detail when success is false
	RequestID    string `json:"request_id,omitempty"`    // Unique request identifier (UUID)
}

// GetError returns a non-empty error description when the response was not
// successful.
func (b BaseResponse) GetError() string {
	if b.Success {
		return ""
	}
	if b.ErrorMessage != "" {
		return b.ErrorMessage
	}
	return b.Message
}

// ===== Government ID verification =====

// GovernmentIDRequest is the body for POST /api/v1/id/{country}. Not all fields
// apply to every country; see the per-country notes in the Peleza docs.
type GovernmentIDRequest struct {
	IDNumber  string `json:"id_number,omitempty"`  // National ID / document number
	Consent   bool   `json:"consent"`              // Must be true
	Scope     string `json:"scope,omitempty"`      // "basic" or "full"
	IDType    string `json:"id_type,omitempty"`    // e.g. nin, voter, nin_advance
	FirstName string `json:"first_name,omitempty"` // Required for some lookups (e.g. UG voter)
	LastName  string `json:"last_name,omitempty"`  // Required for some lookups (e.g. UG voter)
}

// GovernmentIDResponse is the response from a government ID verification. The
// per-country data payload varies, so Data is left as raw JSON for the caller
// to unmarshal into a country-specific shape.
type GovernmentIDResponse struct {
	BaseResponse
	Country string          `json:"country,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// ===== Business (KYB) verification =====

// BusinessRequest is the body for POST /api/v1/business/{country}.
type BusinessRequest struct {
	RegistrationNumber string `json:"registration_number"`       // Registration number (format depends on search_type)
	SearchType         string `json:"search_type"`               // pvt | bn | llp | bo
	Consent            bool   `json:"consent"`                   // Must be true
	CustomerNumber     string `json:"customer_number,omitempty"` // Optional client reference (max 255)
}

// BusinessShare represents a shareholding line.
type BusinessShare struct {
	Name       string `json:"name"`
	ShareCount int    `json:"shareCount"`
}

// BusinessPartner represents a director, partner or beneficial owner.
type BusinessPartner struct {
	Type          string          `json:"type"`
	Name          string          `json:"name"`
	IDType        string          `json:"id_type"`
	IDNumber      string          `json:"id_number"`
	Gender        string          `json:"gender"`
	Shares        []BusinessShare `json:"shares,omitempty"`
	Email         string          `json:"email,omitempty"`
	PhoneNumber   string          `json:"phone_number,omitempty"`
	PostalCode    string          `json:"postal_code,omitempty"`
	PostalAddress string          `json:"postal_address,omitempty"`
}

// BusinessEncumbrance represents a registered charge (pvt and llp only).
type BusinessEncumbrance struct {
	Date        string          `json:"date"`
	Description string          `json:"description"`
	People      json.RawMessage `json:"people,omitempty"`
	Amount      json.RawMessage `json:"amount,omitempty"`
}

// BusinessCapitalShare is a top-level share class line (pvt/llp). Note this
// differs from a partner's BusinessShare, which uses {name, shareCount}.
type BusinessCapitalShare struct {
	Name   string `json:"name"`
	Value  int    `json:"value"`
	Shares int    `json:"shares"`
}

// BusinessData is the verified business record.
type BusinessData struct {
	RegistrationNumber string                 `json:"registration_number"`
	BusinessName       string                 `json:"business_name"`
	Status             string                 `json:"status"`
	RegistrationDate   string                 `json:"registration_date"`
	PostalAddress      string                 `json:"postal_address"`
	PhysicalAddress    string                 `json:"physical_address"`
	PhoneNumber        string                 `json:"phone_number"`
	Branch             string                 `json:"branch"`
	Email              string                 `json:"email"`
	KRAPin             string                 `json:"kra_pin"`
	Verified           FlexBool               `json:"verified"`
	Partners           []BusinessPartner      `json:"partners,omitempty"`
	Shares             []BusinessCapitalShare `json:"shares,omitempty"`       // pvt and llp only
	Encumbrances       []BusinessEncumbrance  `json:"encumbrances,omitempty"` // pvt and llp only
}

// BusinessResponse is the response from a business verification.
type BusinessResponse struct {
	BaseResponse
	Country string        `json:"country,omitempty"`
	Data    *BusinessData `json:"data,omitempty"`
}

// ===== AML / PEP screening =====

// AMLScreenRequest is the body for POST /api/v1/check/screen.
type AMLScreenRequest struct {
	SubjectType    string   `json:"subject_type"`              // individual | organisation
	Scopes         []string `json:"scopes"`                    // pep, sanctions, adverse_media
	Consent        bool     `json:"consent"`                   // Must be true
	Country        string   `json:"country,omitempty"`         // ISO-2, e.g. KE
	IDNumber       string   `json:"id_number,omitempty"`       // National ID search
	FirstName      string   `json:"first_name,omitempty"`      // Required with last_name when id_number omitted
	LastName       string   `json:"last_name,omitempty"`       // Required with first_name when id_number omitted
	OtherNames     string   `json:"other_names,omitempty"`     //
	DateOfBirth    string   `json:"date_of_birth,omitempty"`   // YYYY-MM-DD
	Gender         string   `json:"gender,omitempty"`          // M | F
	EntityName     string   `json:"entity_name,omitempty"`     // Required when subject_type is organisation
	CustomerNumber string   `json:"customer_number,omitempty"` // Optional (max 255)
}

// AMLScreenData is the data returned when a screen is accepted.
type AMLScreenData struct {
	ScreeningID string   `json:"screening_id"` // UUID used to poll for results
	Status      string   `json:"status"`       // "processing"
	Scopes      []string `json:"scopes"`
	SubjectType string   `json:"subject_type"`
	Message     string   `json:"message"`
	RequestID   string   `json:"request_id"`
}

// AMLScreenResponse is the acknowledgement returned by ScreenAML.
type AMLScreenResponse struct {
	BaseResponse
	Data *AMLScreenData `json:"data,omitempty"`
}

// AMLSubject describes the screened subject echoed back in a result.
type AMLSubject struct {
	Type       string `json:"type"`
	Name       string `json:"name"`
	SearchMode string `json:"search_mode"`
	FirstName  string `json:"first_name,omitempty"`
	LastName   string `json:"last_name,omitempty"`
	OtherNames string `json:"other_names,omitempty"`
	IDNumber   string `json:"id_number,omitempty"`
	Country    string `json:"country,omitempty"`
}

// AMLSummary is the overall risk summary of a completed screen.
type AMLSummary struct {
	RiskLevel        string  `json:"risk_level"`
	OverallRiskScore float64 `json:"overall_risk_score"`
	Disposition      string  `json:"disposition"`
	PEPFlag          bool    `json:"pep_flag,omitempty"`
	SanctionsFlag    bool    `json:"sanctions_flag,omitempty"`
	AdverseMediaFlag bool    `json:"adverse_media_flag,omitempty"`
}

// AMLScopeResult holds per-scope findings. It is present only for the scopes
// that were requested.
type AMLScopeResult struct {
	Status       string            `json:"status"`
	MatchCount   int               `json:"match_count"`
	Matches      []json.RawMessage `json:"matches,omitempty"`
	Sources      []json.RawMessage `json:"sources,omitempty"`
	Details      json.RawMessage   `json:"details,omitempty"`
	PrimaryMatch json.RawMessage   `json:"primary_match,omitempty"` // pep only
}

// AMLScreenResult is the full result of a completed/failed screen.
type AMLScreenResult struct {
	Status          string          `json:"status"` // completed | failed | processing
	Subject         *AMLSubject     `json:"subject,omitempty"`
	Scopes          []string        `json:"scopes,omitempty"`
	Summary         *AMLSummary     `json:"summary,omitempty"`
	PEP             *AMLScopeResult `json:"pep,omitempty"`
	Sanctions       *AMLScopeResult `json:"sanctions,omitempty"`
	AdverseMedia    *AMLScopeResult `json:"adverse_media,omitempty"`
	CompletedAt     string          `json:"completed_at,omitempty"`
	ProcessingNotes json.RawMessage `json:"processing_notes,omitempty"`
}

// AMLScreenResultResponse is returned by GetAMLScreenResult.
type AMLScreenResultResponse struct {
	BaseResponse
	Data *AMLScreenResult `json:"data,omitempty"`
}

// ===== Background checks (BGC) =====

// BGCRequiredField describes one input a check requires.
type BGCRequiredField struct {
	FieldName string `json:"field_name"`
	FieldType string `json:"field_type"` // e.g. file, text
	Required  bool   `json:"required"`
}

// BGCCheck describes a single check within a package.
type BGCCheck struct {
	ID             int                `json:"id,omitempty"`
	Name           string             `json:"name,omitempty"`
	Code           string             `json:"code,omitempty"`
	Icon           string             `json:"icon,omitempty"`
	Price          float64            `json:"price,omitempty"`
	TurnaroundDays int                `json:"turnaround_days,omitempty"`
	RequiredFields []BGCRequiredField `json:"required_fields,omitempty"`
}

// BGCPackage describes a background-check package.
type BGCPackage struct {
	ID             int        `json:"id"`
	Name           string     `json:"name"`
	Slug           string     `json:"slug,omitempty"`
	Description    string     `json:"description,omitempty"`
	Type           string     `json:"type"`
	Price          float64    `json:"price"`
	Currency       string     `json:"currency"`
	TurnaroundDays int        `json:"turnaround_days,omitempty"`
	IsFeatured     bool       `json:"is_featured,omitempty"`
	IsPrimary      bool       `json:"is_primary,omitempty"`
	IsSensitive    bool       `json:"is_sensitive,omitempty"`
	Checks         []BGCCheck `json:"checks,omitempty"`
}

// BGCPackagesData wraps the package list returned under "data".
type BGCPackagesData struct {
	Packages []BGCPackage `json:"packages"`
}

// BGCPackagesResponse is returned by ListBGCPackages.
type BGCPackagesResponse struct {
	BaseResponse
	Data *BGCPackagesData `json:"data,omitempty"`
}

// Packages is a convenience accessor for the package list.
func (r *BGCPackagesResponse) Packages() []BGCPackage {
	if r.Data == nil {
		return nil
	}
	return r.Data.Packages
}

// BGCConsent captures the three consent flags required to submit a request.
type BGCConsent struct {
	LegalCompliance       bool `json:"legal_compliance"`
	CandidateNotification bool `json:"candidate_notification"`
	ExpressConsent        bool `json:"express_consent"`
}

// BGCCandidate is a single individual-entry candidate (multipart submission).
type BGCCandidate struct {
	FullName       string `json:"full_name"`
	ProviderType   string `json:"provider_type,omitempty"` // client | candidate
	Email          string `json:"email,omitempty"`
	Phone          string `json:"phone,omitempty"`
	Country        string `json:"country,omitempty"`
	IDNumber       string `json:"id_number,omitempty"`
	EmployeeNumber string `json:"employee_number,omitempty"`
}

// BGCBulkCandidate is a single candidate in a bulk (JSON) submission.
type BGCBulkCandidate struct {
	Name           string `json:"name"`
	Email          string `json:"email"`
	Phone          string `json:"phone,omitempty"`
	EmployeeNumber string `json:"employee_number,omitempty"`
}

// BGCFileUpload represents a file (or a JSON-valued document) attached to an
// individual background-check request. Provide either Content (a file) or JSON
// (a document whose required field accepts a JSON value).
type BGCFileUpload struct {
	FileName string      // File name, e.g. "consent.pdf"
	Content  []byte      // Raw file bytes (for file uploads)
	JSON     interface{} // JSON value, used instead of a file when the field accepts one
}

// BGCRequest is the body for POST /api/v1/bgc/requests. For EntryType "bulk"
// the request is sent as JSON using BulkCandidates. For "individual" the
// request is sent as multipart/form-data using Candidate, SignedConsentForm and
// Documents (the fields marked json:"-" are not JSON serialized).
type BGCRequest struct {
	PackageType string     `json:"package_type"` // system | custom
	PackageID   int        `json:"package_id"`
	EntryType   string     `json:"entry_type"` // individual | bulk
	Consent     BGCConsent `json:"consent"`
	ClientNotes string     `json:"client_notes,omitempty"` // Optional (max 5000)

	// Bulk (JSON) submission.
	BulkCandidates []BGCBulkCandidate `json:"bulk_candidates,omitempty"`

	// Individual (multipart) submission.
	Candidate         *BGCCandidate            `json:"-"`
	SignedConsentForm *BGCFileUpload           `json:"-"`
	Documents         map[string]BGCFileUpload `json:"-"` // keyed by required field name, e.g. "id_document"
}

// BGCCandidateResult is a per-candidate line in a submission response.
type BGCCandidateResult struct {
	ReportID string `json:"report_id"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Status   string `json:"status"`
}

// BGCSubmitData is the data of a successful submission.
type BGCSubmitData struct {
	ReferenceNumber  string               `json:"reference_number"` // e.g. REF-20261120-0001
	Status           string               `json:"status"`           // "pending"
	EntryType        string               `json:"entry_type"`
	PackageID        int                  `json:"package_id"`
	TotalCandidates  int                  `json:"total_candidates"`
	TotalAmount      float64              `json:"total_amount"`
	Currency         string               `json:"currency"`
	BilledByProforma bool                 `json:"billed_by_proforma"`
	Candidates       []BGCCandidateResult `json:"candidates,omitempty"`
}

// BGCSubmitResponse is returned by SubmitBGCRequest.
type BGCSubmitResponse struct {
	BaseResponse
	Data *BGCSubmitData `json:"data,omitempty"`
}

// BGCStatusCounts summarizes candidate outcomes within a request.
type BGCStatusCounts struct {
	Clear   int             `json:"clear"`
	Warning int             `json:"warning"`
	Alert   int             `json:"alert"`
	Pending int             `json:"pending"`
	Overall json.RawMessage `json:"overall,omitempty"`
}

// BGCStatusData is the status of a submitted request.
type BGCStatusData struct {
	ReferenceNumber string            `json:"reference_number"`
	Status          string            `json:"status"`
	StatusCounts    *BGCStatusCounts  `json:"status_counts,omitempty"`
	Candidates      []json.RawMessage `json:"candidates,omitempty"`
}

// BGCStatusResponse is returned by GetBGCRequest.
type BGCStatusResponse struct {
	BaseResponse
	Data *BGCStatusData `json:"data,omitempty"`
}

// BGCPDFData describes the availability of a report PDF.
type BGCPDFData struct {
	ReportID        string `json:"report_id"`
	CandidateStatus string `json:"candidate_status"`
	PDFReady        bool   `json:"pdf_ready"`
	DownloadURL     string `json:"download_url"`
}

// BGCPDFResponse is returned by GetBGCReportPDF.
type BGCPDFResponse struct {
	BaseResponse
	Data *BGCPDFData `json:"data,omitempty"`
}

// ===== Biometric verification =====

// BiometricInviteRequest is the body for POST /api/v1/biometric/invite (hosted
// flow). FirstName, LastName, RedirectURL (absolute HTTPS) and Consent are
// required.
type BiometricInviteRequest struct {
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	RedirectURL string `json:"redirect_url"`
	Consent     bool   `json:"consent"`
	Email       string `json:"email,omitempty"`
	Message     string `json:"message,omitempty"`
}

// BiometricInviteResponse is returned by CreateBiometricInvite. The data shape
// is left raw for the caller to unmarshal (typically a hosted verification URL
// and a reference).
type BiometricInviteResponse struct {
	BaseResponse
	Data json.RawMessage `json:"data,omitempty"`
}

// BiometricEmbeddedRequest is the body for POST
// /api/v1/biometric/embedded/sessions (embedded WebSDK flow). FirstName,
// LastName, RedirectURL (HTTPS) and Consent are required.
type BiometricEmbeddedRequest struct {
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	RedirectURL string `json:"redirect_url"`
	Consent     bool   `json:"consent"`
	Email       string `json:"email,omitempty"`
	Message     string `json:"message,omitempty"`
}

// BiometricEmbeddedResponse is returned by CreateBiometricEmbeddedSession,
// typically carrying a Peleza-minted WebSDK access token.
type BiometricEmbeddedResponse struct {
	BaseResponse
	Data json.RawMessage `json:"data,omitempty"`
}

// BiometricResultResponse is returned by GetBiometricResult.
type BiometricResultResponse struct {
	BaseResponse
	Data json.RawMessage `json:"data,omitempty"`
}

// ===== Wallet =====

// WalletBalanceResponse is returned by WalletBalance.
type WalletBalanceResponse struct {
	BaseResponse
	Data json.RawMessage `json:"data,omitempty"`
}

package peleza

import "encoding/json"

// Credit request and response types: credit reports (Kenya CIR) and credit-risk
// assessment from bank / M-PESA statements.

// ===== Credit reports (CIR) =====

// CreditReportIndividualRequest is the body for
// POST /api/v1/credit-info/individual/ke.
type CreditReportIndividualRequest struct {
	IDNumber       string `json:"id_number"`
	Provider       string `json:"provider,omitempty"` // creditinfo (default) | metropol
	Consent        bool   `json:"consent"`
	CustomerNumber string `json:"customer_number,omitempty"`
}

// CreditReportBusinessRequest is the body for
// POST /api/v1/credit-info/business/ke.
type CreditReportBusinessRequest struct {
	RegistrationNumber string `json:"registration_number"`
	Provider           string `json:"provider,omitempty"` // creditinfo (default) | metropol
	Consent            bool   `json:"consent"`
}

// CreditReportResponse is returned by the credit-report calls. The report is
// large and provider-shaped (general, scoring, contracts, payment_calendar,
// dashboard, inquiries, disputes, credit_applications, extract, parameters),
// so the full record is exposed as raw JSON under Data.
type CreditReportResponse struct {
	BaseResponse
	Country string          `json:"country,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// ===== Credit risk assessment =====

// CreditRiskBank is a {code,label} bank pair for statement assessment.
type CreditRiskBank struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

// CreditRiskBanksData lists supported banks.
type CreditRiskBanksData struct {
	Banks []CreditRiskBank `json:"banks"`
	Count int              `json:"count"`
}

// CreditRiskBanksResponse is returned by ListCreditRiskBanks.
type CreditRiskBanksResponse struct {
	BaseResponse
	Data *CreditRiskBanksData `json:"data,omitempty"`
}

// CreditRiskAssessRequest describes a statement assessment submission
// (multipart/form-data). File holds the raw statement bytes.
type CreditRiskAssessRequest struct {
	DocumentType     string // "MPESA" | "BANK"
	FileName         string // statement file name
	File             []byte // PDF/CSV/XLSX/XLS, max 10 MB
	BankCode         string // required for BANK (from ListCreditRiskBanks)
	AccountNumber    string // required for BANK, min 3 chars
	RemoteIdentifier string // optional alias; defaults to AccountNumber for BANK
	Decrypter        string // optional password for an encrypted PDF
	Consent          bool   // required, must be true
}

// CreditRiskAssessData is the acknowledgement of an assessment submission.
type CreditRiskAssessData struct {
	UniqueID     string `json:"unique_id"`
	DocumentType string `json:"document_type"`
	StateName    string `json:"state_name"` // UPLOADED | DUPLICATE | COMPLETED | ...
}

// CreditRiskAssessResponse is returned by AssessCreditRisk.
type CreditRiskAssessResponse struct {
	BaseResponse
	Data *CreditRiskAssessData `json:"data,omitempty"`
}

// CreditRiskStatusData is the polling status of an assessment.
type CreditRiskStatusData struct {
	UniqueID     string   `json:"unique_id"`
	DocumentType string   `json:"document_type"`
	StateName    string   `json:"state_name"`
	Completed    FlexBool `json:"completed"`
	Failed       FlexBool `json:"failed"`
}

// CreditRiskStatusResponse is returned by GetCreditRiskStatus.
type CreditRiskStatusResponse struct {
	BaseResponse
	Data *CreditRiskStatusData `json:"data,omitempty"`
}

// CreditRiskScores holds the computed risk scores.
type CreditRiskScores struct {
	Score              float64 `json:"score"`
	RiskLevel          string  `json:"risk_level"`
	Affordability      float64 `json:"affordability"`
	HighestSafLoan     float64 `json:"highest_saf_loan"`
	HighestOtherLoan   float64 `json:"highest_other_loan"`
	ScoreReasonSummary string  `json:"score_reason_summary"`
}

// CreditRiskResultsData is the full assessment result. The deep analysis_data
// block is left as raw JSON.
type CreditRiskResultsData struct {
	UniqueID        string            `json:"unique_id"`
	DocumentType    string            `json:"document_type"`
	StateName       string            `json:"state_name"`
	AccountNumber   string            `json:"account_number"`
	BankName        string            `json:"bank_name"`
	Phone           string            `json:"phone"`
	Scores          *CreditRiskScores `json:"scores,omitempty"`
	Classifications []json.RawMessage `json:"classifications,omitempty"`
	AnalysisData    json.RawMessage   `json:"analysis_data,omitempty"`
	ProcessedAt     string            `json:"processed_at,omitempty"`
}

// CreditRiskResultsResponse is returned by GetCreditRiskResults.
type CreditRiskResultsResponse struct {
	BaseResponse
	Data *CreditRiskResultsData `json:"data,omitempty"`
}

package peleza

import (
	"fmt"
	"net/http"
	"net/url"
)

// Credit operations: credit reports (Kenya CIR) and credit-risk assessment.

func (c *client) CreditReportIndividual(req *CreditReportIndividualRequest) (*CreditReportResponse, error) {
	if req == nil || req.IDNumber == "" {
		return nil, newInternalError("CreditReportIndividual", ErrCreditReportIndividual+2, fmt.Errorf("id_number is required"))
	}
	if err := requireConsent(req.Consent); err != nil {
		return nil, newInternalError("CreditReportIndividual", ErrCreditReportIndividual+2, err)
	}
	var resp CreditReportResponse
	if err := c.makeAPICall(http.MethodPost, PathCreditInfoIndividual+CountryKenya, req, &resp, ErrCreditReportIndividual); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) CreditReportBusiness(req *CreditReportBusinessRequest) (*CreditReportResponse, error) {
	if req == nil || req.RegistrationNumber == "" {
		return nil, newInternalError("CreditReportBusiness", ErrCreditReportBusiness+2, fmt.Errorf("registration_number is required"))
	}
	if err := requireConsent(req.Consent); err != nil {
		return nil, newInternalError("CreditReportBusiness", ErrCreditReportBusiness+2, err)
	}
	var resp CreditReportResponse
	if err := c.makeAPICall(http.MethodPost, PathCreditInfoBusiness+CountryKenya, req, &resp, ErrCreditReportBusiness); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) ListCreditRiskBanks() (*CreditRiskBanksResponse, error) {
	var resp CreditRiskBanksResponse
	if err := c.makeAPICall(http.MethodGet, PathCreditRiskBanks, nil, &resp, ErrCreditRiskBanks); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) AssessCreditRisk(req *CreditRiskAssessRequest) (*CreditRiskAssessResponse, error) {
	if req == nil {
		return nil, newInternalError("AssessCreditRisk", ErrCreditRiskAssess+2, fmt.Errorf("request is nil"))
	}
	if req.DocumentType != DocumentTypeMPESA && req.DocumentType != DocumentTypeBank {
		return nil, newInternalError("AssessCreditRisk", ErrCreditRiskAssess+2, fmt.Errorf("document_type must be %q or %q", DocumentTypeMPESA, DocumentTypeBank))
	}
	if len(req.File) == 0 {
		return nil, newInternalError("AssessCreditRisk", ErrCreditRiskAssess+2, fmt.Errorf("file is required"))
	}
	if req.DocumentType == DocumentTypeBank && (req.BankCode == "" || req.AccountNumber == "") {
		return nil, newInternalError("AssessCreditRisk", ErrCreditRiskAssess+2, fmt.Errorf("bank_code and account_number are required for BANK statements"))
	}
	if err := requireConsent(req.Consent); err != nil {
		return nil, newInternalError("AssessCreditRisk", ErrCreditRiskAssess+2, err)
	}

	fields := []multipartField{
		{"document_type", req.DocumentType},
		{"consent", "true"},
	}
	if req.BankCode != "" {
		fields = append(fields, multipartField{"bank_code", req.BankCode})
	}
	if req.AccountNumber != "" {
		fields = append(fields, multipartField{"account_number", req.AccountNumber})
	}
	if req.RemoteIdentifier != "" {
		fields = append(fields, multipartField{"remote_identifier", req.RemoteIdentifier})
	}
	if req.Decrypter != "" {
		fields = append(fields, multipartField{"decrypter", req.Decrypter})
	}
	files := []multipartFile{{field: "file", filename: req.FileName, content: req.File}}

	contentType, body, err := buildMultipart(fields, files)
	if err != nil {
		return nil, newInternalError("AssessCreditRisk", ErrBuildMultipart, err)
	}
	var resp CreditRiskAssessResponse
	if err := c.doRequest(http.MethodPost, PathCreditRiskAssess, contentType, body, &resp, ErrCreditRiskAssess); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) GetCreditRiskStatus(uniqueID string) (*CreditRiskStatusResponse, error) {
	if uniqueID == "" {
		return nil, newInternalError("GetCreditRiskStatus", ErrCreditRiskStatus+2, fmt.Errorf("uniqueID is required"))
	}
	var resp CreditRiskStatusResponse
	if err := c.makeAPICall(http.MethodGet, PathCreditRiskStatus+url.PathEscape(uniqueID), nil, &resp, ErrCreditRiskStatus); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) GetCreditRiskResults(uniqueID string) (*CreditRiskResultsResponse, error) {
	if uniqueID == "" {
		return nil, newInternalError("GetCreditRiskResults", ErrCreditRiskResults+2, fmt.Errorf("uniqueID is required"))
	}
	var resp CreditRiskResultsResponse
	if err := c.makeAPICall(http.MethodGet, PathCreditRiskResults+url.PathEscape(uniqueID), nil, &resp, ErrCreditRiskResults); err != nil {
		return nil, err
	}
	return &resp, nil
}

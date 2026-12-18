package peleza

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// Digital credentials (academic) operations.

func (c *client) ListCredentialCountries() (*CredentialCountriesResponse, error) {
	var resp CredentialCountriesResponse
	if err := c.makeAPICall(http.MethodGet, PathCredentialCountries, nil, &resp, ErrCredentialCountries); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) ListCredentialInstitutions() (*CredentialInstitutionsResponse, error) {
	var resp CredentialInstitutionsResponse
	if err := c.makeAPICall(http.MethodGet, PathCredentialInstitutions, nil, &resp, ErrCredentialInstitutions); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) SearchCredentials(req *CredentialSearchRequest) (*CredentialSearchResponse, error) {
	if req == nil || req.FullName == "" || req.Country == "" || req.Type == "" {
		return nil, newInternalError("SearchCredentials", ErrCredentialSearch+2, fmt.Errorf("full_name, country and type are required"))
	}
	switch req.Type {
	case CredentialTypeTranscript, CredentialTypeCertificate, CredentialTypeBoth:
	default:
		return nil, newInternalError("SearchCredentials", ErrCredentialSearch+2, fmt.Errorf("type must be Transcript, Certificate or Both"))
	}
	if req.Document == nil || len(req.Document.Content) == 0 {
		return nil, newInternalError("SearchCredentials", ErrCredentialSearch+2, fmt.Errorf("document file is required"))
	}
	if req.ConsentDocument == nil || len(req.ConsentDocument.Content) == 0 {
		return nil, newInternalError("SearchCredentials", ErrCredentialSearch+2, fmt.Errorf("consent_document file is required"))
	}
	if req.Type == CredentialTypeBoth && (req.Certificate == nil || len(req.Certificate.Content) == 0) {
		return nil, newInternalError("SearchCredentials", ErrCredentialSearch+2, fmt.Errorf("certificate file is required when type is Both"))
	}
	if !req.Consent && req.StudentEmail == "" {
		return nil, newInternalError("SearchCredentials", ErrCredentialSearch+2, fmt.Errorf("student_email is required unless consent is true"))
	}

	fields := []multipartField{
		{"full_name", req.FullName},
		{"country", req.Country},
		{"type", req.Type},
		{"consent", strconv.FormatBool(req.Consent)},
	}
	if req.StudentEmail != "" {
		fields = append(fields, multipartField{"student_email", req.StudentEmail})
	}
	if req.Institution != "" {
		fields = append(fields, multipartField{"institution", req.Institution})
	}
	if req.RegistrationNumber != "" {
		fields = append(fields, multipartField{"registration_number", req.RegistrationNumber})
	}
	if req.Course != "" {
		fields = append(fields, multipartField{"course", req.Course})
	}
	if req.GraduationYear != 0 {
		fields = append(fields, multipartField{"graduation_year", strconv.Itoa(req.GraduationYear)})
	}
	if req.StudentPaysConsent {
		fields = append(fields, multipartField{"student_pays_consent", "true"})
	}
	if req.CustomerNumber != "" {
		fields = append(fields, multipartField{"customer_number", req.CustomerNumber})
	}

	files := []multipartFile{
		{field: "document", filename: req.Document.FileName, content: req.Document.Content},
		{field: "consent_document", filename: req.ConsentDocument.FileName, content: req.ConsentDocument.Content},
	}
	if req.Certificate != nil && len(req.Certificate.Content) > 0 {
		files = append(files, multipartFile{field: "certificate", filename: req.Certificate.FileName, content: req.Certificate.Content})
	}

	contentType, body, err := buildMultipart(fields, files)
	if err != nil {
		return nil, newInternalError("SearchCredentials", ErrBuildMultipart, err)
	}
	var resp CredentialSearchResponse
	if err := c.doRequest(http.MethodPost, PathCredentialSearch, contentType, body, &resp, ErrCredentialSearch); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) GetCredentialSearchStatus(searchID string) (*CredentialSearchStatusResponse, error) {
	if searchID == "" {
		return nil, newInternalError("GetCredentialSearchStatus", ErrCredentialStatus+2, fmt.Errorf("searchID is required"))
	}
	var resp CredentialSearchStatusResponse
	if err := c.makeAPICall(http.MethodGet, PathCredentialStatus+url.PathEscape(searchID), nil, &resp, ErrCredentialStatus); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) GetCredentialSearchResults(searchID string) (*CredentialResultsResponse, error) {
	if searchID == "" {
		return nil, newInternalError("GetCredentialSearchResults", ErrCredentialResults+2, fmt.Errorf("searchID is required"))
	}
	var resp CredentialResultsResponse
	if err := c.makeAPICall(http.MethodGet, PathCredentialResults+url.PathEscape(searchID), nil, &resp, ErrCredentialResults); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) GetCredentialHistory(query *CredentialHistoryQuery) (*CredentialHistoryResponse, error) {
	endpoint := PathCredentialHistory
	if query != nil {
		q := url.Values{}
		if query.Page > 0 {
			q.Set("page", strconv.Itoa(query.Page))
		}
		if query.PerPage > 0 {
			q.Set("per_page", strconv.Itoa(query.PerPage))
		}
		if query.Status != "" {
			q.Set("status", query.Status)
		}
		if query.CountryID > 0 {
			q.Set("country_id", strconv.Itoa(query.CountryID))
		}
		if query.Q != "" {
			q.Set("q", query.Q)
		}
		if enc := q.Encode(); enc != "" {
			endpoint += "?" + enc
		}
	}
	var resp CredentialHistoryResponse
	if err := c.makeAPICall(http.MethodGet, endpoint, nil, &resp, ErrCredentialHistory); err != nil {
		return nil, err
	}
	return &resp, nil
}

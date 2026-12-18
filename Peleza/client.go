package peleza

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Client defines the interface for Peleza operations. It covers authentication,
// the Identity Hub (government ID, business/KYB, biometric) and the Anti-Fraud
// Hub (AML/PEP screening, background checks), plus wallet balance.
type Client interface {
	// Login obtains an OAuth 2.0 access token via the client-credentials grant
	// and caches it. It is called automatically by other methods when needed.
	Login() error

	// GetToken returns the currently cached access token, or "" if none.
	GetToken() string

	// IsTokenValid reports whether a non-expired token is cached.
	IsTokenValid() bool

	// ValidateToken calls the Peleza token-validation endpoint.
	ValidateToken() (*TokenValidation, error)

	// WalletBalance returns the account wallet balance.
	WalletBalance() (*WalletBalanceResponse, error)

	// VerifyGovernmentID verifies a government-issued ID for the given country
	// (e.g. "ke", "ug", "ng"). The response data payload is country specific.
	VerifyGovernmentID(country string, req *GovernmentIDRequest) (*GovernmentIDResponse, error)

	// VerifyBusiness verifies a business/company (KYB) for the given country
	// (currently "ke").
	VerifyBusiness(country string, req *BusinessRequest) (*BusinessResponse, error)

	// ScreenAML submits an AML/PEP/adverse-media screening request. The result
	// is retrieved asynchronously with GetAMLScreenResult.
	ScreenAML(req *AMLScreenRequest) (*AMLScreenResponse, error)

	// GetAMLScreenResult polls for the result of a screening by its screening id.
	GetAMLScreenResult(screeningID string) (*AMLScreenResultResponse, error)

	// ListBGCPackages lists the available background-check packages.
	ListBGCPackages() (*BGCPackagesResponse, error)

	// SubmitBGCRequest submits a background-check request (individual multipart
	// or bulk JSON depending on req.EntryType).
	SubmitBGCRequest(req *BGCRequest) (*BGCSubmitResponse, error)

	// GetBGCRequest polls the status of a background-check request by reference.
	GetBGCRequest(referenceNumber string) (*BGCStatusResponse, error)

	// GetBGCReportPDF retrieves the PDF availability/download info for a report.
	GetBGCReportPDF(referenceNumber, reportID string) (*BGCPDFResponse, error)

	// CreateBiometricInvite starts a hosted biometric verification session.
	CreateBiometricInvite(req *BiometricInviteRequest) (*BiometricInviteResponse, error)

	// CreateBiometricEmbeddedSession starts an embedded (WebSDK) biometric session.
	CreateBiometricEmbeddedSession(req *BiometricEmbeddedRequest) (*BiometricEmbeddedResponse, error)

	// GetBiometricResult polls for the result of a biometric session by reference.
	GetBiometricResult(reference string) (*BiometricResultResponse, error)

	// MintBiometricSDKToken mints a short-lived embedded-WebSDK access token for
	// an embedded biometric session (backend only).
	MintBiometricSDKToken(reference string) (*BiometricSDKTokenResponse, error)

	// ===== Additional Identity Hub / KYC endpoints =====

	// VerifyMaishaNumber verifies a Kenya Maisha number.
	VerifyMaishaNumber(req *SimpleIDRequest) (*MaishaNumberResponse, error)
	// VerifyAlienID verifies a Kenya alien ID.
	VerifyAlienID(req *SimpleIDRequest) (*AlienIDResponse, error)
	// VerifyPassport verifies a Kenya passport (by passport number and/or ID).
	VerifyPassport(req *PassportRequest) (*PassportResponse, error)
	// VerifyPhoneNumber verifies a phone number for the given country.
	VerifyPhoneNumber(country string, req *PhoneNumberRequest) (*PhoneNumberResponse, error)
	// VerifyPhoneID matches a Kenya phone number against a national ID.
	VerifyPhoneID(req *PhoneIDRequest) (*PhoneIDResponse, error)
	// VerifyBankAccount verifies a Kenya bank account.
	VerifyBankAccount(req *BankAccountRequest) (*BankAccountResponse, error)
	// ListBanks lists the banks supported for bank-account verification.
	ListBanks(country string) (*BanksResponse, error)
	// VerifyDrivingLicense verifies a Kenya driving license.
	VerifyDrivingLicense(req *SimpleIDRequest) (*DrivingLicenseResponse, error)
	// VerifyVehiclePlate retrieves Kenya motor-vehicle records by plate.
	VerifyVehiclePlate(req *VehiclePlateRequest) (*VehiclePlateResponse, error)
	// KRAPinByID resolves a KRA PIN from a national ID.
	KRAPinByID(req *KRAPinByIDRequest) (*KRAPinResponse, error)
	// KRAPinByPin resolves taxpayer details from a KRA PIN.
	KRAPinByPin(req *KRAPinByPinRequest) (*KRAPinResponse, error)
	// VerifySelfiePhotoID performs a face match between a selfie and an ID photo.
	VerifySelfiePhotoID(req *SelfiePhotoIDRequest) (*SelfiePhotoIDResponse, error)
	// ReverseGeocode resolves an address from latitude/longitude.
	ReverseGeocode(latitude, longitude string) (*ReverseGeocodeResponse, error)
	// ListManualKYCCountries lists countries supported by manual KYC.
	ListManualKYCCountries(query string) (*KYCCountriesResponse, error)
	// SubmitManualKYC submits a manual (field) KYC verification batch.
	SubmitManualKYC(req *ManualKYCRequest) (*ManualKYCSubmitResponse, error)
	// GetManualKYC polls a manual KYC batch by its batch token.
	GetManualKYC(token string) (*ManualKYCStatusResponse, error)
	// ListKYCServices lists the active service/billing catalogue.
	ListKYCServices(category, country, query string) (*KYCServicesResponse, error)

	// ===== Credit =====

	// CreditReportIndividual retrieves a Kenya individual credit report.
	CreditReportIndividual(req *CreditReportIndividualRequest) (*CreditReportResponse, error)
	// CreditReportBusiness retrieves a Kenya business credit report.
	CreditReportBusiness(req *CreditReportBusinessRequest) (*CreditReportResponse, error)
	// ListCreditRiskBanks lists banks supported for statement assessment.
	ListCreditRiskBanks() (*CreditRiskBanksResponse, error)
	// AssessCreditRisk submits a bank/M-PESA statement for risk assessment.
	AssessCreditRisk(req *CreditRiskAssessRequest) (*CreditRiskAssessResponse, error)
	// GetCreditRiskStatus polls an assessment by its unique id.
	GetCreditRiskStatus(uniqueID string) (*CreditRiskStatusResponse, error)
	// GetCreditRiskResults retrieves a completed assessment's results.
	GetCreditRiskResults(uniqueID string) (*CreditRiskResultsResponse, error)

	// ===== Digital credentials (academic) =====

	// ListCredentialCountries lists countries supported by credential search.
	ListCredentialCountries() (*CredentialCountriesResponse, error)
	// ListCredentialInstitutions lists supported issuing institutions.
	ListCredentialInstitutions() (*CredentialInstitutionsResponse, error)
	// SearchCredentials submits an academic credential verification search.
	SearchCredentials(req *CredentialSearchRequest) (*CredentialSearchResponse, error)
	// GetCredentialSearchStatus polls a credential search by id.
	GetCredentialSearchStatus(searchID string) (*CredentialSearchStatusResponse, error)
	// GetCredentialSearchResults retrieves a credential search's results.
	GetCredentialSearchResults(searchID string) (*CredentialResultsResponse, error)
	// GetCredentialHistory lists past credential searches (paged).
	GetCredentialHistory(query *CredentialHistoryQuery) (*CredentialHistoryResponse, error)
}

// client implements the Client interface for Peleza API operations.
type client struct {
	config     *Config                   // Configuration settings
	httpClient *http.Client              // Shared HTTP client
	endpoint   string                    // Base API URL
	tknStorage *TTLCache[string, string] // Access-token cache with TTL
}

// NewClient creates a new Peleza client with the provided configuration. It
// validates the configuration and sets up the HTTP client. Returns a Client
// implementation or an error if the configuration is invalid.
func NewClient(config *Config) (Client, error) {
	if err := config.Validate(); err != nil {
		return nil, &ClientError{
			Type:      InternalError,
			Code:      ErrInvalidConfig,
			Message:   err.Error(),
			Operation: "NewClient",
		}
	}
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: config.InsecureSkipVerify,
		},
	}
	httpClient := &http.Client{
		Timeout:   config.Timeout,
		Transport: transport,
	}
	return &client{
		config:     config,
		httpClient: httpClient,
		endpoint:   config.GetEndpoint(),
		tknStorage: NewTTL[string, string](config.TokenTTL),
	}, nil
}

// debugLog outputs debug information if debug mode is enabled.
func (c *client) debugLog(format string, args ...interface{}) {
	if c.config.Debug {
		log.Printf("[PELEZA DEBUG] "+format, args...)
	}
}

// ===== Authentication =====

// Login obtains and caches an OAuth 2.0 access token using the client
// credentials grant (POST /api/v1/oauth/token, form-encoded).
func (c *client) Login() error {
	c.debugLog("Requesting OAuth token...")

	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", c.config.Credentials.ClientID)
	form.Set("client_secret", c.config.Credentials.ClientSecret)

	tokenURL := c.endpoint + PathOAuthToken
	req, err := http.NewRequestWithContext(c.config.Context, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return newInternalError("Login", ErrCreateRequest, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return newExternalError("Login", ErrOAuthToken+3, err.Error())
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return newInternalError("Login", ErrReadResponse, err)
	}
	c.debugLog("Token response status: %d", resp.StatusCode)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		clientErr := newExternalError("Login", ErrOAuthToken+1, fmt.Sprintf("HTTP %d: %s", resp.StatusCode, parsePelezaMessage(body)))
		clientErr.HTTPStatus = resp.StatusCode
		return clientErr
	}

	// The token is returned inside the common envelope, under "data".
	var env struct {
		BaseResponse
		Data TokenResponse `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return newInternalError("Login", ErrUnmarshalResponse, err)
	}
	tr := env.Data
	if tr.AccessToken == "" {
		msg := env.GetError()
		if msg == "" {
			msg = "empty access_token in token response"
		}
		return newExternalError("Login", ErrOAuthToken+4, msg)
	}

	ttl := time.Duration(tr.ExpiresIn) * time.Second
	if ttl <= 0 {
		ttl = c.config.TokenTTL
	}
	// Refresh slightly early to avoid using a token that expires mid-request.
	if ttl > 30*time.Second {
		ttl -= 15 * time.Second
	}
	c.tknStorage.Set(tokenKey, tr.AccessToken, ttl)
	c.debugLog("Token cached, expires in ~%v", ttl)
	return nil
}

// GetToken returns the cached access token, or "" if none is cached.
func (c *client) GetToken() string {
	tkn, found := c.tknStorage.Get(tokenKey)
	if !found {
		return ""
	}
	return tkn
}

// IsTokenValid reports whether a non-expired token is cached.
func (c *client) IsTokenValid() bool {
	_, found := c.tknStorage.Get(tokenKey)
	return found
}

// ValidateToken calls GET /api/v1/oauth/validate.
func (c *client) ValidateToken() (*TokenValidation, error) {
	// The validation fields are returned inside the common envelope, under
	// "data" (the struct also absorbs top-level fields if a deployment returns
	// them flat).
	var env struct {
		BaseResponse
		TokenValidation
		Data *TokenValidation `json:"data"`
	}
	if err := c.doRequest(http.MethodGet, PathOAuthValidate, "", nil, &env, ErrValidateToken); err != nil {
		return nil, err
	}
	if env.Data != nil {
		return env.Data, nil
	}
	return &env.TokenValidation, nil
}

// ===== Core request plumbing =====

// makeAPICall marshals request to JSON (when non-nil) and performs the call,
// unmarshaling the response into response.
func (c *client) makeAPICall(method, endpoint string, request, response interface{}, errorCode int) error {
	var body []byte
	if request != nil {
		b, err := json.Marshal(request)
		if err != nil {
			return newInternalError(endpoint, errorCode+2, err)
		}
		body = b
		c.debugLog("%s %s request: %s", method, endpoint, string(b))
	}
	return c.doRequest(method, endpoint, "application/json", body, response, errorCode)
}

// doRequest performs an authenticated HTTP request with one automatic token
// refresh on a 401. body may be nil. contentType may be "" (no body).
func (c *client) doRequest(method, endpoint, contentType string, body []byte, response interface{}, errorCode int) error {
	fullURL := c.endpoint + endpoint

	for attempts := 0; attempts < 2; attempts++ {
		token, found := c.tknStorage.Get(tokenKey)
		if !found {
			c.debugLog("No cached token, logging in...")
			if err := c.Login(); err != nil {
				return err
			}
			token, _ = c.tknStorage.Get(tokenKey)
		}

		var reader io.Reader
		if body != nil {
			reader = bytes.NewReader(body)
		}
		req, err := http.NewRequestWithContext(c.config.Context, method, fullURL, reader)
		if err != nil {
			return newInternalError(endpoint, ErrCreateRequest, err)
		}
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		c.debugLog("%s %s", method, fullURL)
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return newExternalError(endpoint, errorCode+3, err.Error())
		}
		respBody, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return newInternalError(endpoint, ErrReadResponse, readErr)
		}
		c.debugLog("Response status: %d, body: %s", resp.StatusCode, string(respBody))

		// On 401, refresh the token once and retry.
		if resp.StatusCode == http.StatusUnauthorized && attempts == 0 {
			c.debugLog("401 received, refreshing token and retrying...")
			c.tknStorage.Remove(tokenKey)
			if err := c.Login(); err != nil {
				return err
			}
			continue
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			clientErr := newExternalError(endpoint, errorCode+1, fmt.Sprintf("HTTP %d: %s", resp.StatusCode, parsePelezaMessage(respBody)))
			clientErr.HTTPStatus = resp.StatusCode
			clientErr.PelezaCode = parsePelezaCode(respBody)
			return clientErr
		}

		if response != nil {
			if err := json.Unmarshal(respBody, response); err != nil {
				return newInternalError(endpoint, ErrUnmarshalResponse, err)
			}
		}
		return nil
	}

	return newExternalError(endpoint, errorCode+5, "max retry attempts reached")
}

// parsePelezaMessage extracts a human-readable message from an error body.
func parsePelezaMessage(body []byte) string {
	var env struct {
		Message      string `json:"message"`
		ErrorMessage string `json:"error_message"`
		Error        string `json:"error"`
	}
	if json.Unmarshal(body, &env) == nil {
		switch {
		case env.ErrorMessage != "":
			return env.ErrorMessage
		case env.Message != "":
			return env.Message
		case env.Error != "":
			return env.Error
		}
	}
	return strings.TrimSpace(string(body))
}

// parsePelezaCode extracts the response_code from an error body, if present.
func parsePelezaCode(body []byte) int {
	var env struct {
		ResponseCode int `json:"response_code"`
	}
	if json.Unmarshal(body, &env) == nil {
		return env.ResponseCode
	}
	return 0
}

// ===== Identity Hub =====

// VerifyGovernmentID verifies a government ID for the given country.
func (c *client) VerifyGovernmentID(country string, req *GovernmentIDRequest) (*GovernmentIDResponse, error) {
	if err := ValidateGovernmentIDRequest(country, req); err != nil {
		return nil, newInternalError("VerifyGovernmentID", ErrGovernmentID+2, err)
	}
	var resp GovernmentIDResponse
	endpoint := PathGovernmentID + url.PathEscape(strings.ToLower(country))
	if err := c.makeAPICall(http.MethodPost, endpoint, req, &resp, ErrGovernmentID); err != nil {
		return nil, err
	}
	return &resp, nil
}

// VerifyBusiness verifies a business/company for the given country.
func (c *client) VerifyBusiness(country string, req *BusinessRequest) (*BusinessResponse, error) {
	if err := ValidateBusinessRequest(country, req); err != nil {
		return nil, newInternalError("VerifyBusiness", ErrBusiness+2, err)
	}
	var resp BusinessResponse
	endpoint := PathBusiness + url.PathEscape(strings.ToLower(country))
	if err := c.makeAPICall(http.MethodPost, endpoint, req, &resp, ErrBusiness); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ===== Anti-Fraud Hub: AML / PEP screening =====

// ScreenAML submits an AML/PEP screening request.
func (c *client) ScreenAML(req *AMLScreenRequest) (*AMLScreenResponse, error) {
	if err := ValidateAMLScreenRequest(req); err != nil {
		return nil, newInternalError("ScreenAML", ErrAMLScreen+2, err)
	}
	var resp AMLScreenResponse
	if err := c.makeAPICall(http.MethodPost, PathAMLScreen, req, &resp, ErrAMLScreen); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetAMLScreenResult polls for a screening result by screening id.
func (c *client) GetAMLScreenResult(screeningID string) (*AMLScreenResultResponse, error) {
	if screeningID == "" {
		return nil, newInternalError("GetAMLScreenResult", ErrAMLResult+2, fmt.Errorf("screeningID is required"))
	}
	var resp AMLScreenResultResponse
	endpoint := PathAMLScreen + "/" + url.PathEscape(screeningID)
	if err := c.makeAPICall(http.MethodGet, endpoint, nil, &resp, ErrAMLResult); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ===== Anti-Fraud Hub: background checks =====

// ListBGCPackages lists available background-check packages.
func (c *client) ListBGCPackages() (*BGCPackagesResponse, error) {
	var resp BGCPackagesResponse
	if err := c.makeAPICall(http.MethodGet, PathBGCPackages, nil, &resp, ErrBGCPackages); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SubmitBGCRequest submits a background-check request. For EntryType "bulk" the
// request is JSON; for "individual" it is multipart/form-data.
func (c *client) SubmitBGCRequest(req *BGCRequest) (*BGCSubmitResponse, error) {
	if err := ValidateBGCRequest(req); err != nil {
		return nil, newInternalError("SubmitBGCRequest", ErrBGCSubmit+2, err)
	}

	var resp BGCSubmitResponse
	if req.EntryType == BGCEntryIndividual {
		contentType, body, err := buildBGCMultipart(req)
		if err != nil {
			return nil, newInternalError("SubmitBGCRequest", ErrBuildMultipart, err)
		}
		if err := c.doRequest(http.MethodPost, PathBGCRequests, contentType, body, &resp, ErrBGCSubmit); err != nil {
			return nil, err
		}
		return &resp, nil
	}

	if err := c.makeAPICall(http.MethodPost, PathBGCRequests, req, &resp, ErrBGCSubmit); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetBGCRequest polls the status of a background-check request by reference.
func (c *client) GetBGCRequest(referenceNumber string) (*BGCStatusResponse, error) {
	if referenceNumber == "" {
		return nil, newInternalError("GetBGCRequest", ErrBGCStatus+2, fmt.Errorf("referenceNumber is required"))
	}
	var resp BGCStatusResponse
	endpoint := PathBGCRequests + "/" + url.PathEscape(referenceNumber)
	if err := c.makeAPICall(http.MethodGet, endpoint, nil, &resp, ErrBGCStatus); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetBGCReportPDF retrieves the report PDF availability/download info.
func (c *client) GetBGCReportPDF(referenceNumber, reportID string) (*BGCPDFResponse, error) {
	if referenceNumber == "" {
		return nil, newInternalError("GetBGCReportPDF", ErrBGCPDF+2, fmt.Errorf("referenceNumber is required"))
	}
	endpoint := PathBGCRequests + "/" + url.PathEscape(referenceNumber) + "/pdf"
	if reportID != "" {
		endpoint += "?" + url.Values{"report_id": {reportID}}.Encode()
	}
	var resp BGCPDFResponse
	if err := c.makeAPICall(http.MethodGet, endpoint, nil, &resp, ErrBGCPDF); err != nil {
		return nil, err
	}
	return &resp, nil
}

// buildBGCMultipart builds the multipart/form-data body for an individual
// background-check submission.
func buildBGCMultipart(req *BGCRequest) (string, []byte, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	if err := w.WriteField("package_type", req.PackageType); err != nil {
		return "", nil, err
	}
	if err := w.WriteField("package_id", strconv.Itoa(req.PackageID)); err != nil {
		return "", nil, err
	}
	if err := w.WriteField("entry_type", req.EntryType); err != nil {
		return "", nil, err
	}
	consentJSON, err := json.Marshal(req.Consent)
	if err != nil {
		return "", nil, err
	}
	if err := w.WriteField("consent", string(consentJSON)); err != nil {
		return "", nil, err
	}
	if req.ClientNotes != "" {
		if err := w.WriteField("client_notes", req.ClientNotes); err != nil {
			return "", nil, err
		}
	}
	if req.Candidate != nil {
		candJSON, err := json.Marshal(req.Candidate)
		if err != nil {
			return "", nil, err
		}
		if err := w.WriteField("candidate", string(candJSON)); err != nil {
			return "", nil, err
		}
	}
	if req.SignedConsentForm != nil {
		if err := writeMultipartFile(w, "signed_consent_form", req.SignedConsentForm); err != nil {
			return "", nil, err
		}
	}
	for field, up := range req.Documents {
		name := fmt.Sprintf("documents[%s]", field)
		up := up
		if up.JSON != nil {
			j, err := json.Marshal(up.JSON)
			if err != nil {
				return "", nil, err
			}
			if err := w.WriteField(name, string(j)); err != nil {
				return "", nil, err
			}
			continue
		}
		if err := writeMultipartFile(w, name, &up); err != nil {
			return "", nil, err
		}
	}

	if err := w.Close(); err != nil {
		return "", nil, err
	}
	return w.FormDataContentType(), buf.Bytes(), nil
}

// writeMultipartFile writes a single file part.
func writeMultipartFile(w *multipart.Writer, field string, up *BGCFileUpload) error {
	name := up.FileName
	if name == "" {
		name = field
	}
	fw, err := w.CreateFormFile(field, name)
	if err != nil {
		return err
	}
	_, err = fw.Write(up.Content)
	return err
}

// ===== Identity Hub: biometric =====

// CreateBiometricInvite starts a hosted biometric verification session.
func (c *client) CreateBiometricInvite(req *BiometricInviteRequest) (*BiometricInviteResponse, error) {
	if err := ValidateBiometricInviteRequest(req); err != nil {
		return nil, newInternalError("CreateBiometricInvite", ErrBiometricInvite+2, err)
	}
	var resp BiometricInviteResponse
	if err := c.makeAPICall(http.MethodPost, PathBiometricInvite, req, &resp, ErrBiometricInvite); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateBiometricEmbeddedSession starts an embedded (WebSDK) biometric session.
func (c *client) CreateBiometricEmbeddedSession(req *BiometricEmbeddedRequest) (*BiometricEmbeddedResponse, error) {
	if err := ValidateBiometricEmbeddedRequest(req); err != nil {
		return nil, newInternalError("CreateBiometricEmbeddedSession", ErrBiometricEmbedded+2, err)
	}
	var resp BiometricEmbeddedResponse
	if err := c.makeAPICall(http.MethodPost, PathBiometricEmbed, req, &resp, ErrBiometricEmbedded); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetBiometricResult polls for a biometric session result by reference.
func (c *client) GetBiometricResult(reference string) (*BiometricResultResponse, error) {
	if reference == "" {
		return nil, newInternalError("GetBiometricResult", ErrBiometricResult+2, fmt.Errorf("reference is required"))
	}
	var resp BiometricResultResponse
	endpoint := PathBiometric + url.PathEscape(reference)
	if err := c.makeAPICall(http.MethodGet, endpoint, nil, &resp, ErrBiometricResult); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ===== Wallet =====

// WalletBalance returns the account wallet balance.
func (c *client) WalletBalance() (*WalletBalanceResponse, error) {
	var resp WalletBalanceResponse
	if err := c.makeAPICall(http.MethodGet, PathWalletBalance, nil, &resp, ErrWalletBalance); err != nil {
		return nil, err
	}
	return &resp, nil
}

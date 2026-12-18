package peleza

import "fmt"

// Package peleza provides error types, error codes and error helpers for the
// Peleza client operations, mirroring the DMVIC client's error model.

// ErrorType categorizes the different kinds of errors that can occur.
type ErrorType string

const (
	// InternalError represents client-side errors such as configuration issues
	// or JSON marshaling problems.
	InternalError ErrorType = "InternalError"
	// ExternalError represents server-side or network errors from the Peleza API.
	ExternalError ErrorType = "ExternalError"
)

// Predefined error codes, organized by category. Operation base codes leave
// room for per-operation offsets (+1 external HTTP error, +2 marshal error,
// +3 transport error, +5 retry exhausted).
const (
	// Configuration / transport errors (1000-1099).
	ErrInvalidConfig     = 1001 // Invalid client configuration
	ErrMarshalRequest    = 1002 // Failed to marshal request to JSON
	ErrCreateRequest     = 1003 // Failed to create HTTP request
	ErrHTTPRequest       = 1004 // HTTP request execution failed
	ErrReadResponse      = 1005 // Failed to read HTTP response body
	ErrUnmarshalResponse = 1006 // Failed to unmarshal JSON response
	ErrBuildMultipart    = 1007 // Failed to build multipart request body

	// Authentication errors (2000-2099).
	ErrOAuthToken    = 2000 // OAuth token request failed
	ErrValidateToken = 2100 // Token validation failed

	// Identity Hub operation errors (3000-3999).
	ErrGovernmentID   = 3000 // Government ID verification failed
	ErrMaishaNumber   = 3100 // Maisha number verification failed
	ErrAlienID        = 3150 // Alien ID verification failed
	ErrPassport       = 3200 // Passport verification failed
	ErrPhoneNumber    = 3250 // Phone-number verification failed
	ErrPhoneID        = 3300 // Phone-ID verification failed
	ErrBankAccount    = 3350 // Bank-account verification failed
	ErrListBanks      = 3400 // Bank list retrieval failed
	ErrSelfieID       = 3450 // Selfie photo-ID verification failed
	ErrReverseGeocode = 3480 // Reverse geocode failed
	ErrBusiness       = 3500 // Business (KYB) verification failed
	ErrKYCCountries   = 3550 // KYC country list retrieval failed
	ErrManualSubmit   = 3600 // Manual KYC submission failed
	ErrManualStatus   = 3650 // Manual KYC status retrieval failed
	ErrKYCServices    = 3700 // KYC service catalogue retrieval failed
	ErrDrivingLicense = 3750 // Driving-license verification failed
	ErrVehiclePlate   = 3800 // Motor-vehicle record verification failed
	ErrKRAByID        = 3850 // KRA PIN by ID lookup failed
	ErrKRAByPin       = 3900 // KRA PIN by PIN lookup failed

	// Anti-Fraud Hub operation errors (4000-5999).
	ErrAMLScreen = 4000 // AML/PEP screening submission failed
	ErrAMLResult = 4100 // AML/PEP screening result retrieval failed

	ErrBGCPackages = 5000 // Background-check package listing failed
	ErrBGCSubmit   = 5100 // Background-check request submission failed
	ErrBGCStatus   = 5200 // Background-check status retrieval failed
	ErrBGCPDF      = 5300 // Background-check report PDF retrieval failed

	// Biometric operation errors (6000-6999).
	ErrBiometricInvite   = 6000 // Biometric invite creation failed
	ErrBiometricEmbedded = 6100 // Biometric embedded session creation failed
	ErrBiometricResult   = 6200 // Biometric result retrieval failed
	ErrBiometricSDKToken = 6300 // Biometric embedded SDK token mint failed

	// Wallet (7000-7099).
	ErrWalletBalance = 7000 // Wallet balance retrieval failed

	// Credit operation errors (8000-8999).
	ErrCreditReportIndividual = 8000 // Individual credit report retrieval failed
	ErrCreditReportBusiness   = 8100 // Business credit report retrieval failed
	ErrCreditRiskBanks        = 8200 // Credit-risk bank list retrieval failed
	ErrCreditRiskAssess       = 8300 // Credit-risk assessment submission failed
	ErrCreditRiskStatus       = 8400 // Credit-risk status retrieval failed
	ErrCreditRiskResults      = 8500 // Credit-risk results retrieval failed

	// Digital credential operation errors (9000-9999).
	ErrCredentialCountries    = 9000 // Credential country list retrieval failed
	ErrCredentialInstitutions = 9100 // Credential institution list retrieval failed
	ErrCredentialSearch       = 9200 // Credential search submission failed
	ErrCredentialStatus       = 9300 // Credential search status retrieval failed
	ErrCredentialResults      = 9400 // Credential search results retrieval failed
	ErrCredentialHistory      = 9500 // Credential search history retrieval failed
)

// ClientError represents an error that occurred during a Peleza operation.
// It provides detailed context including the error type, numeric code, the
// operation that failed, the Peleza response code (if any) and the HTTP status.
type ClientError struct {
	Type       ErrorType `json:"type"`                  // Internal or External
	Code       int       `json:"code"`                  // Numeric client error code
	Message    string    `json:"message"`               // Human-readable error message
	Operation  string    `json:"operation,omitempty"`   // Operation that caused the error
	PelezaCode int       `json:"peleza_code,omitempty"` // Peleza response_code if present
	HTTPStatus int       `json:"http_status,omitempty"` // HTTP status code if applicable
}

// Error implements the error interface.
func (e *ClientError) Error() string {
	if e.Operation != "" {
		if e.HTTPStatus != 0 {
			return fmt.Sprintf("peleza %s error %d (HTTP %d): %s", e.Operation, e.Code, e.HTTPStatus, e.Message)
		}
		return fmt.Sprintf("peleza %s error %d: %s", e.Operation, e.Code, e.Message)
	}
	return fmt.Sprintf("peleza error %d: %s", e.Code, e.Message)
}

// IsUnauthorized reports whether the error was an authentication/authorization
// failure (HTTP 401/403).
func (e *ClientError) IsUnauthorized() bool {
	return e.HTTPStatus == ResponseCodeUnauthorized || e.HTTPStatus == ResponseCodeForbidden
}

// IsInsufficientBalance reports whether the error was due to insufficient wallet
// balance or credit (HTTP 402).
func (e *ClientError) IsInsufficientBalance() bool {
	return e.HTTPStatus == ResponseCodeInsufficientBalance
}

// IsNotFound reports whether the subject was not found (HTTP 404).
func (e *ClientError) IsNotFound() bool {
	return e.HTTPStatus == ResponseCodeNotFound
}

// IsValidationError reports whether the request failed server-side validation
// (HTTP 422).
func (e *ClientError) IsValidationError() bool {
	return e.HTTPStatus == ResponseCodeValidation
}

// IsRateLimited reports whether the request was rate limited (HTTP 429).
func (e *ClientError) IsRateLimited() bool {
	return e.HTTPStatus == ResponseCodeRateLimited
}

// newInternalError creates a ClientError for internal/client-side failures.
func newInternalError(op string, code int, err error) *ClientError {
	return &ClientError{
		Type:      InternalError,
		Code:      code,
		Message:   err.Error(),
		Operation: op,
	}
}

// newExternalError creates a ClientError for external/server-side failures.
func newExternalError(op string, code int, message string) *ClientError {
	return &ClientError{
		Type:      ExternalError,
		Code:      code,
		Message:   message,
		Operation: op,
	}
}

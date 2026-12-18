package peleza

import "fmt"

// Utility functions for human-readable descriptions of Peleza codes and
// enumerations.

// GetCountryName returns the human-readable name for a supported country code.
func GetCountryName(code string) string {
	switch code {
	case CountryKenya:
		return "Kenya"
	case CountryAngola:
		return "Angola"
	case CountryUganda:
		return "Uganda"
	case CountrySouthAfrica:
		return "South Africa"
	case CountryZambia:
		return "Zambia"
	case CountryZimbabwe:
		return "Zimbabwe"
	case CountryGhana:
		return "Ghana"
	case CountryNigeria:
		return "Nigeria"
	default:
		return fmt.Sprintf("Unknown country code: %s", code)
	}
}

// GetSearchTypeDescription returns a description for a business search type.
func GetSearchTypeDescription(searchType string) string {
	switch searchType {
	case SearchTypePrivate:
		return "Private company (PVT)"
	case SearchTypeBusinessName:
		return "Business name (BN)"
	case SearchTypeLLP:
		return "Limited liability partnership (LLP)"
	case SearchTypeBeneficialOwner:
		return "Beneficial owner (BO)"
	default:
		return fmt.Sprintf("Unknown search type: %s", searchType)
	}
}

// GetScreenScopeDescription returns a description for an AML screening scope.
func GetScreenScopeDescription(scope string) string {
	switch scope {
	case ScreenScopePEP:
		return "Politically Exposed Persons (PEP)"
	case ScreenScopeSanctions:
		return "Sanctions lists"
	case ScreenScopeAdverseMedia:
		return "Adverse media"
	default:
		return fmt.Sprintf("Unknown screening scope: %s", scope)
	}
}

// GetDispositionDescription returns a description for an AML disposition.
func GetDispositionDescription(disposition string) string {
	switch disposition {
	case DispositionAutoClear:
		return "Automatically cleared (no action required)"
	case DispositionPendingReview:
		return "Pending manual review"
	default:
		return fmt.Sprintf("Unknown disposition: %s", disposition)
	}
}

// GetStatusDescription returns a description for an async status value.
func GetStatusDescription(status string) string {
	switch status {
	case StatusProcessing:
		return "Processing"
	case StatusPending:
		return "Pending"
	case StatusInterim:
		return "Interim result available"
	case StatusCompleted:
		return "Completed"
	case StatusFailed:
		return "Failed"
	case StatusStopped:
		return "Stopped"
	case StatusClear:
		return "Clear"
	case StatusWarning:
		return "Warning"
	case StatusAlert:
		return "Alert"
	default:
		return fmt.Sprintf("Unknown status: %s", status)
	}
}

// GetResponseCodeDescription returns a description for a Peleza/HTTP response code.
func GetResponseCodeDescription(code int) string {
	switch code {
	case ResponseCodeOK:
		return "OK"
	case ResponseCodeCreated:
		return "Created"
	case ResponseCodeBadRequest:
		return "Bad request"
	case ResponseCodeUnauthorized:
		return "Unauthorized (invalid or expired token)"
	case ResponseCodeInsufficientBalance:
		return "Insufficient wallet balance or credit"
	case ResponseCodeForbidden:
		return "Forbidden"
	case ResponseCodeNotFound:
		return "Not found"
	case ResponseCodeValidation:
		return "Validation error"
	case ResponseCodeRateLimited:
		return "Rate limited"
	case ResponseCodeServerError:
		return "Server error"
	case ResponseCodeServiceUnavailable:
		return "Service unavailable"
	default:
		return fmt.Sprintf("Unknown response code: %d", code)
	}
}

package peleza

import "encoding/json"

// Additional Identity Hub / KYC request and response types (Maisha number,
// alien ID, passport, phone, bank, driving license, motor-vehicle records, KRA
// PIN, selfie photo-ID, reverse geocoding and manual KYC).

// ===== Maisha number / Alien ID / Passport (Kenya) =====

// SimpleIDRequest is the body for id_number-only Kenya lookups (Maisha number,
// Alien ID).
type SimpleIDRequest struct {
	IDNumber       string `json:"id_number"`
	Consent        bool   `json:"consent"`
	CustomerNumber string `json:"customer_number,omitempty"`
}

// MaishaNumberResponse is returned by VerifyMaishaNumber.
type MaishaNumberResponse struct {
	BaseResponse
	Country string          `json:"country,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// AlienIDResponse is returned by VerifyAlienID.
type AlienIDResponse struct {
	BaseResponse
	Country string          `json:"country,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// PassportRequest is the body for POST /api/v1/passport/ke. At least one of
// PassportNumber or IDNumber must be supplied.
type PassportRequest struct {
	PassportNumber string `json:"passport_number,omitempty"`
	IDNumber       string `json:"id_number,omitempty"`
	Consent        bool   `json:"consent"`
	CustomerNumber string `json:"customer_number,omitempty"`
}

// PassportResponse is returned by VerifyPassport.
type PassportResponse struct {
	BaseResponse
	Country string          `json:"country,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// ===== Phone number / Phone-ID =====

// PhoneNumberRequest is the body for POST /api/v1/phone-number/{country}.
// NetworkCode is required for gh, zm, tz, et, sn, cm, bj, tg and unused for
// ke, ng, ug.
type PhoneNumberRequest struct {
	PhoneNumber    string `json:"phone_number"`
	NetworkCode    string `json:"network_code,omitempty"`
	Consent        bool   `json:"consent"`
	CustomerNumber string `json:"customer_number,omitempty"`
}

// PhoneNumberData is the verified phone-number record.
type PhoneNumberData struct {
	Name               string   `json:"name"`
	Account            string   `json:"account"`
	IsActive           FlexBool `json:"is_active"`
	Institution        string   `json:"institution"`
	PhoneNumber        string   `json:"phone_number"`
	NetworkCode        string   `json:"network_code"`
	VerificationStatus string   `json:"verification_status"`
	IsValid            FlexBool `json:"is_valid"`
}

// PhoneNumberResponse is returned by VerifyPhoneNumber.
type PhoneNumberResponse struct {
	BaseResponse
	Data *PhoneNumberData `json:"data,omitempty"`
}

// PhoneIDRequest is the body for POST /api/v1/phone-id/ke. Note the id field is
// national_id (not id_number).
type PhoneIDRequest struct {
	PhoneNumber    string `json:"phone_number"`
	NationalID     string `json:"national_id"`
	Consent        bool   `json:"consent"`
	CustomerNumber string `json:"customer_number,omitempty"`
}

// PhoneIDResponse is returned by VerifyPhoneID. The data payload nests a phone
// and a national_id object, so it is exposed as raw JSON.
type PhoneIDResponse struct {
	BaseResponse
	Data json.RawMessage `json:"data,omitempty"`
}

// ===== Bank account / Banks =====

// BankAccountRequest is the body for POST /api/v1/bank-account/ke.
type BankAccountRequest struct {
	AccountNumber  string `json:"account_number"`
	BankID         int    `json:"bank_id"`
	Consent        bool   `json:"consent"`
	CustomerNumber string `json:"customer_number,omitempty"`
}

// BankRef is a bank reference.
type BankRef struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// BankAccountData is the verified bank-account record.
type BankAccountData struct {
	AccountNumber string  `json:"account_number"`
	Bank          BankRef `json:"bank"`
	AccountHolder struct {
		Name string `json:"name"`
	} `json:"account_holder"`
	Status string `json:"status"` // "valid" | "invalid"
}

// BankAccountResponse is returned by VerifyBankAccount.
type BankAccountResponse struct {
	BaseResponse
	Data *BankAccountData `json:"data,omitempty"`
}

// BanksData lists supported banks.
type BanksData struct {
	Banks []BankRef `json:"banks"`
	Count int       `json:"count"`
}

// BanksResponse is returned by ListBanks.
type BanksResponse struct {
	BaseResponse
	Data *BanksData `json:"data,omitempty"`
}

// ===== Driving license (Kenya) =====

// DrivingLicenseResponse is returned by VerifyDrivingLicense.
type DrivingLicenseResponse struct {
	BaseResponse
	Country string          `json:"country,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// ===== Motor-vehicle records (Kenya) =====

// VehiclePlateRequest is the body for POST /api/v1/mvr/ke.
type VehiclePlateRequest struct {
	PlateNumber    string `json:"plate_number"`
	Consent        bool   `json:"consent"`
	CustomerNumber string `json:"customer_number,omitempty"`
}

// VehiclePlateResponse is returned by VerifyVehiclePlate. The record is deeply
// nested (vehicle, owner, inspection, charges), so it is exposed as raw JSON.
type VehiclePlateResponse struct {
	BaseResponse
	Country string          `json:"country,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// ===== KRA PIN =====

// KRAPinByIDRequest is the body for POST /api/v1/kra-pin-by-id.
type KRAPinByIDRequest struct {
	TaxpayerID     string `json:"taxpayer_id"`
	TaxpayerType   string `json:"taxpayer_type,omitempty"` // KE (default), NKE, NKENR, COMP
	Consent        bool   `json:"consent"`
	CustomerNumber string `json:"customer_number,omitempty"`
}

// KRAPinByPinRequest is the body for POST /api/v1/kra-pin-by-pin.
type KRAPinByPinRequest struct {
	KRAPin         string `json:"kra_pin"`
	Consent        bool   `json:"consent"`
	CustomerNumber string `json:"customer_number,omitempty"`
}

// KRAPinData is the KRA taxpayer record.
type KRAPinData struct {
	TaxpayerID   string `json:"taxpayer_id,omitempty"`
	TaxpayerPin  string `json:"taxpayer_pin"`
	TaxpayerName string `json:"taxpayer_name"`
	TaxpayerType string `json:"taxpayer_type"`
	Status       string `json:"status"` // Active | Suspended | Cancelled | Stopped
}

// KRAPinResponse is returned by KRAPinByID and KRAPinByPin.
type KRAPinResponse struct {
	BaseResponse
	Data *KRAPinData `json:"data,omitempty"`
}

// ===== Selfie photo-ID (face match) =====

// SelfiePhotoIDRequest is the body for POST /api/v1/kyc/photoid/verify. The
// images may be base64 strings or URLs.
type SelfiePhotoIDRequest struct {
	SelfieImage  string `json:"selfie_image"`
	PhotoIDImage string `json:"photoid_image"`
}

// SelfiePhotoIDEntity holds the face-match result.
type SelfiePhotoIDEntity struct {
	Status          string   `json:"status"`
	Match           FlexBool `json:"match"`
	ConfidenceValue float64  `json:"confidence_value"` // 0-100
}

// SelfiePhotoIDResponse is returned by VerifySelfiePhotoID. This endpoint is
// NOT wrapped in the common envelope; the result is under "entity".
type SelfiePhotoIDResponse struct {
	Entity SelfiePhotoIDEntity `json:"entity"`
}

// ===== Reverse geocoding =====

// ReverseGeocodeEntity holds a resolved address.
type ReverseGeocodeEntity struct {
	AddressComponents json.RawMessage `json:"address_components"`
	FormattedAddress  string          `json:"formatted_address"`
}

// ReverseGeocodeResponse is returned by ReverseGeocode. NOT enveloped; the
// result is under "entity".
type ReverseGeocodeResponse struct {
	Entity ReverseGeocodeEntity `json:"entity"`
}

// ===== Country catalogues / service catalogue =====

// CountryRef is a {code,name} country pair.
type CountryRef struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// KYCCountriesData lists countries supported by manual KYC.
type KYCCountriesData struct {
	Countries []CountryRef `json:"countries"`
}

// KYCCountriesResponse is returned by ListManualKYCCountries.
type KYCCountriesResponse struct {
	BaseResponse
	Data *KYCCountriesData `json:"data,omitempty"`
}

// KYCService describes an active billing service in the catalogue.
type KYCService struct {
	Title        string   `json:"title"`
	Endpoint     string   `json:"endpoint"` // billing slug
	Category     string   `json:"category"`
	CountryCodes []string `json:"country_codes"`
	Status       string   `json:"status"`
	API          struct {
		Method string `json:"method"`
		Path   string `json:"path"`
		Notes  string `json:"notes,omitempty"`
	} `json:"api"`
}

// KYCServicesData lists the active services.
type KYCServicesData struct {
	Services []KYCService `json:"services"`
}

// KYCServicesResponse is returned by ListKYCServices.
type KYCServicesResponse struct {
	BaseResponse
	Data *KYCServicesData `json:"data,omitempty"`
}

// ===== Manual (field) KYC =====

// ManualKYCFile is an uploaded supporting document for manual KYC.
type ManualKYCFile struct {
	Filename string `json:"filename"`
	MimeType string `json:"mime_type"`
	Content  string `json:"content"` // raw base64 or a data URI
}

// ManualKYCRequest is the body for POST /api/v1/kyc/manual.
type ManualKYCRequest struct {
	Country     string          `json:"country"` // ISO alpha-2, e.g. RW, TZ
	Type        string          `json:"type"`    // "national_id"
	ID          string          `json:"id"`
	FirstName   string          `json:"first_name,omitempty"`
	MiddleName  string          `json:"middle_name,omitempty"`
	LastName    string          `json:"last_name,omitempty"`
	DateOfBirth string          `json:"date_of_birth,omitempty"` // YYYY-MM-DD, must be past
	Gender      string          `json:"gender,omitempty"`        // Male|Female|M|F
	Files       []ManualKYCFile `json:"files,omitempty"`         // max 10 files, 10 MB each
}

// ManualKYCSubmitData is the acknowledgement of a manual KYC submission.
type ManualKYCSubmitData struct {
	BatchToken  string `json:"batch_token"`
	Type        string `json:"type"`
	Status      string `json:"status"` // "in_progress"
	SubmittedAt string `json:"submitted_at"`
	Note        string `json:"note,omitempty"`
	WaitingTime int    `json:"waiting_time"` // days
}

// ManualKYCSubmitResponse is returned by SubmitManualKYC.
type ManualKYCSubmitResponse struct {
	BaseResponse
	Data *ManualKYCSubmitData `json:"data,omitempty"`
}

// ManualKYCStatusData is the status/result of a manual KYC batch.
type ManualKYCStatusData struct {
	BatchToken         string          `json:"batch_token"`
	Type               string          `json:"type"`
	Status             string          `json:"status"` // in_progress|complete|unable_to_verify
	SubmittedAt        string          `json:"submitted_at"`
	WaitingTime        int             `json:"waiting_time,omitempty"`
	VerificationResult json.RawMessage `json:"verification_result,omitempty"` // only when complete
}

// ManualKYCStatusResponse is returned by GetManualKYC.
type ManualKYCStatusResponse struct {
	BaseResponse
	Data *ManualKYCStatusData `json:"data,omitempty"`
}

// ===== Biometric embedded SDK token =====

// BiometricSDKTokenResponse is returned by MintBiometricSDKToken. The payload
// is a short-lived WebSDK access token; its exact shape is undocumented, so it
// is exposed as raw JSON.
type BiometricSDKTokenResponse struct {
	BaseResponse
	Data json.RawMessage `json:"data,omitempty"`
}

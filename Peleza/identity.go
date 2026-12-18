package peleza

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
)

// Additional Identity Hub / KYC operations and a shared multipart builder.

// multipartField is a plain form field.
type multipartField struct {
	name  string
	value string
}

// multipartFile is a form file part.
type multipartFile struct {
	field    string
	filename string
	content  []byte
}

// buildMultipart builds a multipart/form-data body from fields and files and
// returns its content type and raw bytes.
func buildMultipart(fields []multipartField, files []multipartFile) (string, []byte, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, f := range fields {
		if err := w.WriteField(f.name, f.value); err != nil {
			return "", nil, err
		}
	}
	for _, f := range files {
		name := f.filename
		if name == "" {
			name = f.field
		}
		fw, err := w.CreateFormFile(f.field, name)
		if err != nil {
			return "", nil, err
		}
		if _, err := fw.Write(f.content); err != nil {
			return "", nil, err
		}
	}
	if err := w.Close(); err != nil {
		return "", nil, err
	}
	return w.FormDataContentType(), buf.Bytes(), nil
}

// requireConsent is a small shared validator.
func requireConsent(consent bool) error {
	if !consent {
		return fmt.Errorf("consent must be true")
	}
	return nil
}

// ===== Simple Kenya ID lookups =====

func (c *client) VerifyMaishaNumber(req *SimpleIDRequest) (*MaishaNumberResponse, error) {
	if req == nil || req.IDNumber == "" {
		return nil, newInternalError("VerifyMaishaNumber", ErrMaishaNumber+2, fmt.Errorf("id_number is required"))
	}
	if err := requireConsent(req.Consent); err != nil {
		return nil, newInternalError("VerifyMaishaNumber", ErrMaishaNumber+2, err)
	}
	var resp MaishaNumberResponse
	if err := c.makeAPICall(http.MethodPost, PathMaishaNumber, req, &resp, ErrMaishaNumber); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) VerifyAlienID(req *SimpleIDRequest) (*AlienIDResponse, error) {
	if req == nil || req.IDNumber == "" {
		return nil, newInternalError("VerifyAlienID", ErrAlienID+2, fmt.Errorf("id_number is required"))
	}
	if err := requireConsent(req.Consent); err != nil {
		return nil, newInternalError("VerifyAlienID", ErrAlienID+2, err)
	}
	var resp AlienIDResponse
	if err := c.makeAPICall(http.MethodPost, PathAlienID, req, &resp, ErrAlienID); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) VerifyPassport(req *PassportRequest) (*PassportResponse, error) {
	if req == nil || (req.PassportNumber == "" && req.IDNumber == "") {
		return nil, newInternalError("VerifyPassport", ErrPassport+2, fmt.Errorf("passport_number or id_number is required"))
	}
	if err := requireConsent(req.Consent); err != nil {
		return nil, newInternalError("VerifyPassport", ErrPassport+2, err)
	}
	var resp PassportResponse
	if err := c.makeAPICall(http.MethodPost, PathPassport+CountryKenya, req, &resp, ErrPassport); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) VerifyDrivingLicense(req *SimpleIDRequest) (*DrivingLicenseResponse, error) {
	if req == nil || req.IDNumber == "" {
		return nil, newInternalError("VerifyDrivingLicense", ErrDrivingLicense+2, fmt.Errorf("id_number is required"))
	}
	if err := requireConsent(req.Consent); err != nil {
		return nil, newInternalError("VerifyDrivingLicense", ErrDrivingLicense+2, err)
	}
	var resp DrivingLicenseResponse
	if err := c.makeAPICall(http.MethodPost, PathDrivingLicense+CountryKenya, req, &resp, ErrDrivingLicense); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) VerifyVehiclePlate(req *VehiclePlateRequest) (*VehiclePlateResponse, error) {
	if req == nil || req.PlateNumber == "" {
		return nil, newInternalError("VerifyVehiclePlate", ErrVehiclePlate+2, fmt.Errorf("plate_number is required"))
	}
	if err := requireConsent(req.Consent); err != nil {
		return nil, newInternalError("VerifyVehiclePlate", ErrVehiclePlate+2, err)
	}
	var resp VehiclePlateResponse
	if err := c.makeAPICall(http.MethodPost, PathVehiclePlate+CountryKenya, req, &resp, ErrVehiclePlate); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ===== KRA PIN =====

func (c *client) KRAPinByID(req *KRAPinByIDRequest) (*KRAPinResponse, error) {
	if req == nil || req.TaxpayerID == "" {
		return nil, newInternalError("KRAPinByID", ErrKRAByID+2, fmt.Errorf("taxpayer_id is required"))
	}
	if err := requireConsent(req.Consent); err != nil {
		return nil, newInternalError("KRAPinByID", ErrKRAByID+2, err)
	}
	var resp KRAPinResponse
	if err := c.makeAPICall(http.MethodPost, PathKRAPinByID, req, &resp, ErrKRAByID); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) KRAPinByPin(req *KRAPinByPinRequest) (*KRAPinResponse, error) {
	if req == nil || req.KRAPin == "" {
		return nil, newInternalError("KRAPinByPin", ErrKRAByPin+2, fmt.Errorf("kra_pin is required"))
	}
	if err := requireConsent(req.Consent); err != nil {
		return nil, newInternalError("KRAPinByPin", ErrKRAByPin+2, err)
	}
	var resp KRAPinResponse
	if err := c.makeAPICall(http.MethodPost, PathKRAPinByPin, req, &resp, ErrKRAByPin); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ===== Phone / phone-ID =====

func (c *client) VerifyPhoneNumber(country string, req *PhoneNumberRequest) (*PhoneNumberResponse, error) {
	country = strings.ToLower(strings.TrimSpace(country))
	if country == "" {
		return nil, newInternalError("VerifyPhoneNumber", ErrPhoneNumber+2, fmt.Errorf("country is required"))
	}
	if req == nil || req.PhoneNumber == "" {
		return nil, newInternalError("VerifyPhoneNumber", ErrPhoneNumber+2, fmt.Errorf("phone_number is required"))
	}
	if err := requireConsent(req.Consent); err != nil {
		return nil, newInternalError("VerifyPhoneNumber", ErrPhoneNumber+2, err)
	}
	var resp PhoneNumberResponse
	if err := c.makeAPICall(http.MethodPost, PathPhoneNumber+url.PathEscape(country), req, &resp, ErrPhoneNumber); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) VerifyPhoneID(req *PhoneIDRequest) (*PhoneIDResponse, error) {
	if req == nil || req.PhoneNumber == "" || req.NationalID == "" {
		return nil, newInternalError("VerifyPhoneID", ErrPhoneID+2, fmt.Errorf("phone_number and national_id are required"))
	}
	if err := requireConsent(req.Consent); err != nil {
		return nil, newInternalError("VerifyPhoneID", ErrPhoneID+2, err)
	}
	var resp PhoneIDResponse
	if err := c.makeAPICall(http.MethodPost, PathPhoneID+CountryKenya, req, &resp, ErrPhoneID); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ===== Bank account / banks =====

func (c *client) VerifyBankAccount(req *BankAccountRequest) (*BankAccountResponse, error) {
	if req == nil || req.AccountNumber == "" || req.BankID <= 0 {
		return nil, newInternalError("VerifyBankAccount", ErrBankAccount+2, fmt.Errorf("account_number and bank_id are required"))
	}
	if err := requireConsent(req.Consent); err != nil {
		return nil, newInternalError("VerifyBankAccount", ErrBankAccount+2, err)
	}
	var resp BankAccountResponse
	if err := c.makeAPICall(http.MethodPost, PathBankAccount+CountryKenya, req, &resp, ErrBankAccount); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) ListBanks(country string) (*BanksResponse, error) {
	country = strings.ToLower(strings.TrimSpace(country))
	if country == "" {
		country = CountryKenya
	}
	var resp BanksResponse
	if err := c.makeAPICall(http.MethodGet, PathBanks+url.PathEscape(country), nil, &resp, ErrListBanks); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ===== Selfie photo-ID / reverse geocode (non-enveloped) =====

func (c *client) VerifySelfiePhotoID(req *SelfiePhotoIDRequest) (*SelfiePhotoIDResponse, error) {
	if req == nil || req.SelfieImage == "" || req.PhotoIDImage == "" {
		return nil, newInternalError("VerifySelfiePhotoID", ErrSelfieID+2, fmt.Errorf("selfie_image and photoid_image are required"))
	}
	var resp SelfiePhotoIDResponse
	if err := c.makeAPICall(http.MethodPost, PathSelfiePhotoID, req, &resp, ErrSelfieID); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) ReverseGeocode(latitude, longitude string) (*ReverseGeocodeResponse, error) {
	if latitude == "" || longitude == "" {
		return nil, newInternalError("ReverseGeocode", ErrReverseGeocode+2, fmt.Errorf("latitude and longitude are required"))
	}
	endpoint := PathReverseGeocode + "?" + url.Values{
		"latitude":  {latitude},
		"longitude": {longitude},
	}.Encode()
	var resp ReverseGeocodeResponse
	if err := c.makeAPICall(http.MethodGet, endpoint, nil, &resp, ErrReverseGeocode); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ===== KYC catalogues / manual KYC =====

func (c *client) ListManualKYCCountries(query string) (*KYCCountriesResponse, error) {
	endpoint := PathKYCCountries
	if query != "" {
		endpoint += "?" + url.Values{"q": {query}}.Encode()
	}
	var resp KYCCountriesResponse
	if err := c.makeAPICall(http.MethodGet, endpoint, nil, &resp, ErrKYCCountries); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) ListKYCServices(category, country, query string) (*KYCServicesResponse, error) {
	q := url.Values{}
	if category != "" {
		q.Set("category", category)
	}
	if country != "" {
		q.Set("country", country)
	}
	if query != "" {
		q.Set("q", query)
	}
	endpoint := PathKYCServices
	if enc := q.Encode(); enc != "" {
		endpoint += "?" + enc
	}
	var resp KYCServicesResponse
	if err := c.makeAPICall(http.MethodGet, endpoint, nil, &resp, ErrKYCServices); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) SubmitManualKYC(req *ManualKYCRequest) (*ManualKYCSubmitResponse, error) {
	if req == nil || req.Country == "" || req.Type == "" || req.ID == "" {
		return nil, newInternalError("SubmitManualKYC", ErrManualSubmit+2, fmt.Errorf("country, type and id are required"))
	}
	if len(req.Files) > 10 {
		return nil, newInternalError("SubmitManualKYC", ErrManualSubmit+2, fmt.Errorf("at most 10 files are allowed"))
	}
	var resp ManualKYCSubmitResponse
	if err := c.makeAPICall(http.MethodPost, PathManualKYC, req, &resp, ErrManualSubmit); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *client) GetManualKYC(token string) (*ManualKYCStatusResponse, error) {
	if token == "" {
		return nil, newInternalError("GetManualKYC", ErrManualStatus+2, fmt.Errorf("batch token is required"))
	}
	var resp ManualKYCStatusResponse
	endpoint := PathManualKYC + "/" + url.PathEscape(token)
	if err := c.makeAPICall(http.MethodGet, endpoint, nil, &resp, ErrManualStatus); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ===== Biometric embedded SDK token =====

func (c *client) MintBiometricSDKToken(reference string) (*BiometricSDKTokenResponse, error) {
	if reference == "" {
		return nil, newInternalError("MintBiometricSDKToken", ErrBiometricSDKToken+2, fmt.Errorf("reference is required"))
	}
	var resp BiometricSDKTokenResponse
	endpoint := PathBiometricSDKToken + url.PathEscape(reference) + "/sdk-token"
	if err := c.makeAPICall(http.MethodPost, endpoint, nil, &resp, ErrBiometricSDKToken); err != nil {
		return nil, err
	}
	return &resp, nil
}

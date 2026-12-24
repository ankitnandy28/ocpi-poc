package emsp

import (
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"example.com/ocpi-poc/internal/models"
	"example.com/ocpi-poc/internal/ocpi"

	"github.com/labstack/echo/v5"
)

const (
	ocpiSuccessCode            = 1000
	ocpiGenericClientError     = 2000
	ocpiInvalidParameters      = 2001
	ocpiNotEnoughInfo          = 2002
	ocpiUnknownLocation        = 2003
	ocpiUnknownToken           = 2004
	ocpiGenericServerError     = 3000
	ocpiLocationsReceiverRoute = models.OCPIProtocolVersionPath + "/locations"
	maxOCPIRequestBody         = 1024 * 1024
)

// implementing emsp side of ocpi Locations module
// It authenticates incoming requests and delegates storage to LocationStore.
type LocationReceiver struct {
	store                *LocationStore
	receiverToken        string
	additionalAuthorizer func(string) bool
}

// creating authenticated Locations receiver. Optional authorizers allow the post-registration peer token to replace the bootstrap token.
func NewLocationReceiver(
	store *LocationStore,
	receiverToken string,
	additionalAuthorizers ...func(string) bool,
) *LocationReceiver {
	if store == nil {
		store = NewLocationStore()
	}
	receiver := &LocationReceiver{
		store:         store,
		receiverToken: receiverToken,
	}
	if len(additionalAuthorizers) > 0 {
		receiver.additionalAuthorizer = additionalAuthorizers[0]
	}
	return receiver
}

// mounting location, evse, and Connector GET/PUT/PATCH routes
func (r *LocationReceiver) RegisterRoutes(e *echo.Echo) {
	group := e.Group(
		ocpiLocationsReceiverRoute,
		r.middleware,
	)
	group.GET(
		"/:country_code/:party_id/:location_id",
		r.GetLocation,
	)
	group.PUT(
		"/:country_code/:party_id/:location_id",
		r.PutLocation,
	)
	group.PATCH(
		"/:country_code/:party_id/:location_id",
		r.PatchLocation,
	)
	group.GET(
		"/:country_code/:party_id/:location_id/:evse_uid",
		r.GetEVSE,
	)
	group.PUT(
		"/:country_code/:party_id/:location_id/:evse_uid",
		r.PutEVSE,
	)
	group.PATCH(
		"/:country_code/:party_id/:location_id/:evse_uid",
		r.PatchEVSE,
	)
	group.GET(
		"/:country_code/:party_id/:location_id/:evse_uid/:connector_id",
		r.GetConnector,
	)
	group.PUT(
		"/:country_code/:party_id/:location_id/:evse_uid/:connector_id",
		r.PutConnector,
	)
	group.PATCH(
		"/:country_code/:party_id/:location_id/:evse_uid/:connector_id",
		r.PatchConnector,
	)
}

// exposes receiver's ocpi authentication and message-id
// checks for other emsp ocpi endpoints, including Versions discovery
func (r *LocationReceiver) RequestMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return r.middleware(next)
}

// vadidating required ocpi message ids and the active receiver token
func (r *LocationReceiver) middleware(
	next echo.HandlerFunc,
) echo.HandlerFunc {
	return func(c *echo.Context) error {
		requestID := strings.TrimSpace(
			c.Request().Header.Get(ocpi.RequestIDHeader),
		)
		correlationID := strings.TrimSpace(
			c.Request().Header.Get(ocpi.CorrelationIDHeader),
		)
		if requestID == "" || correlationID == "" {
			return r.writeResponse(
				c,
				http.StatusBadRequest,
				ocpiNotEnoughInfo,
				"X-Request-ID and X-Correlation-ID are required",
				nil,
			)
		}
		if !r.authorized(c.Request().Header.Get("Authorization")) {
			// configuratio nmodule 401 responses omit message routing headers. Locations datamodule errors echo the ids when they were supplied.
			if !isEMSPConfigurationModulePath(c.Path()) {
				c.Response().Header().Set(ocpi.RequestIDHeader, requestID)
				c.Response().Header().Set(ocpi.CorrelationIDHeader, correlationID)
			}
			return r.writeResponse(
				c,
				http.StatusUnauthorized,
				ocpiUnknownToken,
				"Invalid or missing OCPI credentials token",
				nil,
			)
		}
		// Successful requests is echoing both message ids as required by ocpi
		c.Response().Header().Set(ocpi.RequestIDHeader, requestID)
		c.Response().Header().Set(ocpi.CorrelationIDHeader, correlationID)
		return next(c)
	}
}

func isEMSPConfigurationModulePath(path string) bool {
	return path == models.OCPIProtocolVersionsPath || path == models.OCPIProtocolVersionPath
}

// authorized validates ocpi authorization header. The Token scheme carries raw token as standard Base64, so decode it before comparing the secret
func (r *LocationReceiver) authorized(header string) bool {
	if r.additionalAuthorizer != nil {
		return r.additionalAuthorizer(header)
	}
	if strings.TrimSpace(r.receiverToken) == "" {
		return false
	}
	parts := strings.Fields(header)

	if len(parts) != 2 ||
		!strings.EqualFold(parts[0], "Token") {
		return false
	}
	decodedToken, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	expectedToken := []byte(r.receiverToken)
	if len(decodedToken) != len(expectedToken) {
		return false
	}
	return subtle.ConstantTimeCompare(
		decodedToken,
		expectedToken,
	) == 1
}

// writeResponse wraps data or ocpi error in standard response envelope
func (r *LocationReceiver) writeResponse(
	c *echo.Context,
	httpStatus int,
	ocpiStatus int,
	message string,
	data any,
) error {
	response := models.OCPIResponse{
		StatusCode:    ocpiStatus,
		StatusMessage: message,
		Timestamp: time.Now().UTC().Format(
			time.RFC3339Nano,
		),
		Data: data,
	}
	return c.JSON(httpStatus, response)
}

// returning Location identified by country, party, and Location id
func (r *LocationReceiver) GetLocation(c *echo.Context) error {
	location, exists := r.store.GetLocation(
		c.Param("country_code"),
		c.Param("party_id"),
		c.Param("location_id"),
	)
	if !exists {
		return r.writeResponse(
			c,
			http.StatusNotFound,
			ocpiUnknownLocation,
			"Location not found",
			nil,
		)
	}
	return r.writeResponse(
		c,
		http.StatusOK,
		ocpiSuccessCode,
		"",
		location,
	)
}

// crating new Location or replacing complete existing object
// The identity in json body must match the 3 identity path parameters
func (r *LocationReceiver) PutLocation(c *echo.Context) error {
	var location models.OCPILocation
	decoder := json.NewDecoder(
		io.LimitReader(
			c.Request().Body,
			maxOCPIRequestBody,
		),
	)
	if err := decoder.Decode(&location); err != nil {
		return r.writeResponse(
			c,
			http.StatusBadRequest,
			ocpiInvalidParameters,
			"Invalid Location JSON body",
			nil,
		)
	}

	// normalize case and whitespace before comparing the body identity with the url
	location.CountryCode = strings.ToUpper(
		strings.TrimSpace(location.CountryCode),
	)
	location.PartyID = strings.ToUpper(
		strings.TrimSpace(location.PartyID),
	)
	location.ID = strings.TrimSpace(location.ID)
	// the url is authoritative for routing, reject a body that names another object
	if location.CountryCode != strings.ToUpper(c.Param("country_code")) ||
		location.PartyID != strings.ToUpper(c.Param("party_id")) ||
		location.ID != c.Param("location_id") {
		return r.writeResponse(
			c,
			http.StatusBadRequest,
			ocpiInvalidParameters,
			"Location identity does not match URL parameters",
			nil,
		)
	}

	// ocpi uses http 201 for a new object and http 200 for a replacement
	_, existed := r.store.GetLocation(
		location.CountryCode,
		location.PartyID,
		location.ID,
	)
	if err := r.store.PutLocation(location); err != nil {
		if errors.Is(err, ErrInvalidLocation) {
			return r.writeResponse(
				c,
				http.StatusBadRequest,
				ocpiInvalidParameters,
				err.Error(),
				nil,
			)
		}
		return r.writeResponse(
			c,
			http.StatusInternalServerError,
			ocpiGenericServerError,
			"Could not store Location",
			nil,
		)
	}
	httpStatus := http.StatusCreated
	if existed {
		httpStatus = http.StatusOK
	}
	return r.writeResponse(
		c,
		httpStatus,
		ocpiSuccessCode,
		"",
		nil,
	)
}

// applying partial json update to an existing Location. Fields removved from request remain unchanged, the store enforcing last_updated
func (r *LocationReceiver) PatchLocation(c *echo.Context) error {
	patchJSON, err := io.ReadAll(
		io.LimitReader(
			c.Request().Body,
			maxOCPIRequestBody,
		),
	)
	if err != nil {
		return r.writeResponse(
			c,
			http.StatusBadRequest,
			ocpiInvalidParameters,
			"Could not read PATCH request body",
			nil,
		)
	}
	_, err = r.store.PatchLocation(
		c.Param("country_code"),
		c.Param("party_id"),
		c.Param("location_id"),
		patchJSON,
	)
	if err != nil {
		if errors.Is(err, ErrLocationNotFound) {
			return r.writeResponse(
				c,
				http.StatusNotFound,
				ocpiUnknownLocation,
				"Location not found",
				nil,
			)
		}
		if errors.Is(err, ErrInvalidLocation) {
			return r.writeResponse(
				c,
				http.StatusBadRequest,
				ocpiInvalidParameters,
				err.Error(),
				nil,
			)
		}
		return r.writeResponse(
			c,
			http.StatusInternalServerError,
			ocpiGenericServerError,
			"Could not update Location",
			nil,
		)
	}
	return r.writeResponse(
		c,
		http.StatusOK,
		ocpiSuccessCode,
		"",
		nil,
	)
}

// returning one evse from the specified parent Location.
func (r *LocationReceiver) GetEVSE(c *echo.Context) error {
	evse, exists := r.store.GetEVSE(
		c.Param("country_code"),
		c.Param("party_id"),
		c.Param("location_id"),
		c.Param("evse_uid"),
	)
	if !exists {
		return r.writeResponse(
			c,
			http.StatusNotFound,
			ocpiUnknownLocation,
			"EVSE or parent Location not found",
			nil,
		)
	}
	return r.writeResponse(
		c,
		http.StatusOK,
		ocpiSuccessCode,
		"",
		evse,
	)
}

// creating or replaces a evse inside an existing Location
func (r *LocationReceiver) PutEVSE(c *echo.Context) error {
	var evse models.OCPIEVSE
	decoder := json.NewDecoder(
		io.LimitReader(
			c.Request().Body,
			maxOCPIRequestBody,
		),
	)
	if err := decoder.Decode(&evse); err != nil {
		return r.writeResponse(
			c,
			http.StatusBadRequest,
			ocpiInvalidParameters,
			"Invalid EVSE JSON body",
			nil,
		)
	}
	evse.UID = strings.TrimSpace(evse.UID)
	// evse uid in the body must match the uid addressed by url
	if evse.UID == "" || evse.UID != c.Param("evse_uid") {
		return r.writeResponse(
			c,
			http.StatusBadRequest,
			ocpiInvalidParameters,
			"EVSE UID does not match URL parameter",
			nil,
		)
	}
	// return http 201 for a newly created evse and http 200 for a replacement
	created, err := r.store.PutEVSE(
		c.Param("country_code"),
		c.Param("party_id"),
		c.Param("location_id"),
		evse,
	)
	if err != nil {
		if errors.Is(err, ErrLocationNotFound) {
			return r.writeResponse(
				c,
				http.StatusNotFound,
				ocpiUnknownLocation,
				"Parent Location not found",
				nil,
			)
		}
		if errors.Is(err, ErrInvalidLocation) {
			return r.writeResponse(
				c,
				http.StatusBadRequest,
				ocpiInvalidParameters,
				err.Error(),
				nil,
			)
		}
		return r.writeResponse(
			c,
			http.StatusInternalServerError,
			ocpiGenericServerError,
			"Could not store EVSE",
			nil,
		)
	}
	httpStatus := http.StatusOK
	if created {
		httpStatus = http.StatusCreated
	}
	return r.writeResponse(
		c,
		httpStatus,
		ocpiSuccessCode,
		"",
		nil,
	)
}

// applying supplied fields to existing evse without replacing fields that peer omitted from partial update body
func (r *LocationReceiver) PatchEVSE(c *echo.Context) error {
	patchJSON, err := io.ReadAll(
		io.LimitReader(
			c.Request().Body,
			maxOCPIRequestBody,
		),
	)
	if err != nil {
		return r.writeResponse(
			c,
			http.StatusBadRequest,
			ocpiInvalidParameters,
			"Could not read EVSE PATCH request body",
			nil,
		)
	}
	_, err = r.store.PatchEVSE(
		c.Param("country_code"),
		c.Param("party_id"),
		c.Param("location_id"),
		c.Param("evse_uid"),
		patchJSON,
	)
	if err != nil {
		if errors.Is(err, ErrLocationNotFound) {
			return r.writeResponse(
				c,
				http.StatusNotFound,
				ocpiUnknownLocation,
				"EVSE or parent Location not found",
				nil,
			)
		}
		if errors.Is(err, ErrInvalidLocation) {
			return r.writeResponse(
				c,
				http.StatusBadRequest,
				ocpiInvalidParameters,
				err.Error(),
				nil,
			)
		}
		return r.writeResponse(
			c,
			http.StatusInternalServerError,
			ocpiGenericServerError,
			"Could not update EVSE",
			nil,
		)
	}
	return r.writeResponse(
		c,
		http.StatusOK,
		ocpiSuccessCode,
		"",
		nil,
	)
}

// returning one Connector using its full location/evse identity path.
func (r *LocationReceiver) GetConnector(c *echo.Context) error {
	connector, exists := r.store.GetConnector(
		c.Param("country_code"),
		c.Param("party_id"),
		c.Param("location_id"),
		c.Param("evse_uid"),
		c.Param("connector_id"),
	)
	if !exists {
		return r.writeResponse(
			c,
			http.StatusNotFound,
			ocpiUnknownLocation,
			"Connector, EVSE or parent Location not found",
			nil,
		)
	}
	return r.writeResponse(
		c,
		http.StatusOK,
		ocpiSuccessCode,
		"",
		connector,
	)
}

// create or replace a connector under an existing evse
func (r *LocationReceiver) PutConnector(c *echo.Context) error {
	var connector models.OCPIConnector
	decoder := json.NewDecoder(
		io.LimitReader(
			c.Request().Body,
			maxOCPIRequestBody,
		),
	)
	if err := decoder.Decode(&connector); err != nil {
		return r.writeResponse(
			c,
			http.StatusBadRequest,
			ocpiInvalidParameters,
			"Invalid Connector JSON body",
			nil,
		)
	}
	connector.ID = strings.TrimSpace(connector.ID)
	// connector id in body must match id addressed by the url
	if connector.ID == "" ||
		connector.ID != c.Param("connector_id") {
		return r.writeResponse(
			c,
			http.StatusBadRequest,
			ocpiInvalidParameters,
			"Connector ID does not match URL parameter",
			nil,
		)
	}
	created, err := r.store.PutConnector(
		c.Param("country_code"),
		c.Param("party_id"),
		c.Param("location_id"),
		c.Param("evse_uid"),
		connector,
	)
	if err != nil {
		if errors.Is(err, ErrLocationNotFound) ||
			errors.Is(err, ErrEVSENotFound) {
			return r.writeResponse(
				c,
				http.StatusNotFound,
				ocpiUnknownLocation,
				err.Error(),
				nil,
			)
		}
		if errors.Is(err, ErrInvalidLocation) {
			return r.writeResponse(
				c,
				http.StatusBadRequest,
				ocpiInvalidParameters,
				err.Error(),
				nil,
			)
		}
		return r.writeResponse(
			c,
			http.StatusInternalServerError,
			ocpiGenericServerError,
			"Could not store Connector",
			nil,
		)
	}
	httpStatus := http.StatusOK
	if created {
		httpStatus = http.StatusCreated
	}
	return r.writeResponse(
		c,
		httpStatus,
		ocpiSuccessCode,
		"",
		nil,
	)
}

// applying partial update to existing connector
func (r *LocationReceiver) PatchConnector(c *echo.Context) error {
	patchJSON, err := io.ReadAll(
		io.LimitReader(
			c.Request().Body,
			maxOCPIRequestBody,
		),
	)
	if err != nil {
		return r.writeResponse(
			c,
			http.StatusBadRequest,
			ocpiInvalidParameters,
			"Could not read Connector PATCH request body",
			nil,
		)
	}
	_, err = r.store.PatchConnector(
		c.Param("country_code"),
		c.Param("party_id"),
		c.Param("location_id"),
		c.Param("evse_uid"),
		c.Param("connector_id"),
		patchJSON,
	)
	if err != nil {
		if errors.Is(err, ErrLocationNotFound) ||
			errors.Is(err, ErrEVSENotFound) ||
			errors.Is(err, ErrConnectorNotFound) {
			return r.writeResponse(
				c,
				http.StatusNotFound,
				ocpiUnknownLocation,
				err.Error(),
				nil,
			)
		}
		if errors.Is(err, ErrInvalidLocation) {
			return r.writeResponse(
				c,
				http.StatusBadRequest,
				ocpiInvalidParameters,
				err.Error(),
				nil,
			)
		}
		return r.writeResponse(
			c,
			http.StatusInternalServerError,
			ocpiGenericServerError,
			"Could not update Connector",
			nil,
		)
	}
	return r.writeResponse(
		c,
		http.StatusOK,
		ocpiSuccessCode,
		"",
		nil,
	)
}

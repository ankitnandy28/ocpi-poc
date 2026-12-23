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

	"github.com/labstack/echo/v5"
)

const (
	ocpiSuccessCode            = 1000
	ocpiGenericClientError     = 2000
	ocpiInvalidParameters      = 2001
	ocpiUnknownLocation        = 2003
	ocpiGenericServerError     = 3000
	ocpiLocationsReceiverRoute = "/ocpi/2.3.0/locations"
	maxOCPIRequestBody         = 1024 * 1024
)

type LocationReceiver struct {
	store         *LocationStore
	receiverToken string
}

func NewLocationReceiver(
	store *LocationStore,
	receiverToken string,
) *LocationReceiver {
	if store == nil {
		store = NewLocationStore()
	}

	return &LocationReceiver{
		store:         store,
		receiverToken: receiverToken,
	}
}

// registering ocpi locations receiver routes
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

// middleware is validating ocpi request ids and credentials
func (r *LocationReceiver) middleware(
	next echo.HandlerFunc,
) echo.HandlerFunc {
	return func(c *echo.Context) error {
		requestID := strings.TrimSpace(
			c.Request().Header.Get("X-Request-ID"),
		)
		correlationID := strings.TrimSpace(
			c.Request().Header.Get("X-Correlation-ID"),
		)
		// ocpi responses must echo corresponding request ids.
		if requestID != "" {
			c.Response().Header().Set("X-Request-ID", requestID)
		}
		if correlationID != "" {
			c.Response().Header().Set("X-Correlation-ID", correlationID)
		}
		if requestID == "" || correlationID == "" {
			return r.writeResponse(
				c,
				http.StatusBadRequest,
				ocpiInvalidParameters,
				"X-Request-ID and X-Correlation-ID are required",
				nil,
			)
		}

		if !r.authorized(c.Request().Header.Get("Authorization")) {
			return r.writeResponse(
				c,
				http.StatusUnauthorized,
				ocpiGenericClientError,
				"Invalid or missing OCPI credentials token",
				nil,
			)
		}

		return next(c)
	}
}

// authorized validates ocpi authorization header.
// raw credentials token is base 64 encodingin http header.
func (r *LocationReceiver) authorized(header string) bool {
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

// creating standard ocpi response envelope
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

// getting lcation from emsp's receiver store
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

// below function is createing or replacing a complete location object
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

	// normalising identity values
	location.CountryCode = strings.ToUpper(
		strings.TrimSpace(location.CountryCode),
	)

	location.PartyID = strings.ToUpper(
		strings.TrimSpace(location.PartyID),
	)

	location.ID = strings.TrimSpace(location.ID)

	// identity in url should to match object body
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

	// finding if this is a new Location or a replacement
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

// appleing partial update to existing location.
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

// gettingevse from its parent location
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

// creating or replacing an evse inside a existing location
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

	// uid in the body should match url
	if evse.UID == "" || evse.UID != c.Param("evse_uid") {
		return r.writeResponse(
			c,
			http.StatusBadRequest,
			ocpiInvalidParameters,
			"EVSE UID does not match URL parameter",
			nil,
		)
	}

	// returning true when new evse was created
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

// adding some update to existing evse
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

// getting connector from its parent evse.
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

// creating or replacing connector inside existing evse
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

	// cojnected id in the body should match the url.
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

// halfway updating existing connector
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

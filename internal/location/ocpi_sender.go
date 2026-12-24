// location package adapts charging data to the locations sender contract
package location

import (
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"example.com/ocpi-poc/internal/config"
	"example.com/ocpi-poc/internal/models"
	"github.com/labstack/echo/v5"
)

const (
	defaultOCPIPageLimit = 10
	maxOCPIPageLimit     = 100
	ocpiInvalidParams    = 2001
)

// exposes the cpo's local locations through the ocpi Locations module.
// it reads same in memory source used by the local cpo api, it does not call cpo over http because this handler now runs inside the cpo server itself.
type OCPISender struct {
	locations   []models.Location
	countryCode string
	partyID     string
}
// adaptingthe cpo domain locations into ocpi response objects
func NewOCPISender(locations []models.Location) *OCPISender {
	return &OCPISender{
		locations:   append([]models.Location(nil), locations...),
		countryCode: config.CountryCode,
		partyID:     config.PartyID,
	}
}

// List returns one page of OCPI Locations.
//
// @Summary      list ocpi charging locations
// @Description  Returns the cpo's published locations with OCPI pagination and optional last_updated date filters.
// @Tags         locations
// @Produce      json
// @Security     TokenAuth
// @Param        X-Request-ID header string true "Unique OCPI request identifier"
// @Param        X-Correlation-ID header string true "OCPI correlation identifier"
// @Header       200 {string} X-Request-ID "Echoed request identifier"
// @Header       200 {string} X-Correlation-ID "Echoed correlation identifier"
// @Param        date_from query string false "Inclusive RFC3339 lower timestamp bound"
// @Param        date_to query string false "Exclusive RFC3339 upper timestamp bound"
// @Param        offset query int false "Number of items to skip" default(0) minimum(0)
// @Param        limit query int false "Page size" default(10) minimum(1) maximum(100)
// @Success      200 {object} models.OCPILocationsResponse
// @Header       200 {string} X-Total-Count "Number of matching locations before pagination"
// @Header       200 {string} X-Limit "Page size used"
// @Header       200 {string} Link "Pagination links"
// @Failure      400 {object} models.OCPIResponse "Invalid date filter or pagination parameters"
// @Failure      401 {object} models.OCPIResponse "Invalid token"
// @Router       /ocpi/2.2.1/locations [get]
func (h *OCPISender) List(c *echo.Context) error {
	from, to, valid := parseDateRange(c.QueryParam("date_from"), c.QueryParam("date_to"))
	if !valid {
		return c.JSON(http.StatusBadRequest, models.OCPIResponse{
			StatusCode:    ocpiInvalidParams,
			StatusMessage: "date_from and date_to must use RFC3339 format",
			Timestamp:     time.Now().UTC().Format(time.RFC3339),
		})
	}
	// applying last_updated filters before pagination so X-Total-Count describes complete filtered result set, not only the current page
	filtered := make([]models.Location, 0, len(h.locations))
	for _, item := range h.locations {
		if inDateRange(item.LastUpdated, from, to) {
			filtered = append(filtered, item)
		}
	}
	offset, valid := parseQueryInt(c.QueryParam("offset"), 0, false)
	if !valid {
		return writeInvalidQuery(c, "offset must be an integer greater than or equal to 0")
	}
	limit, valid := parseQueryInt(c.QueryParam("limit"), defaultOCPIPageLimit, true)
	if !valid {
		return writeInvalidQuery(c, "limit must be an integer greater than or equal to 1")
	}
	if limit > maxOCPIPageLimit {
		limit = maxOCPIPageLimit
	}
	total := len(filtered)
	start := min(offset, total)
	end := min(start+limit, total)

	// converting only selected page to ocpi dtosm the in memory source remains the application's internal model and is not exposed directly
	page := make([]models.OCPILocation, 0, end-start)
	for _, item := range filtered[start:end] {
		page = append(page, toOCPILocation(item, h.countryCode, h.partyID))
	}
	response := c.Response()
	response.Header().Set("X-Total-Count", strconv.Itoa(total))
	response.Header().Set("X-Limit", strconv.Itoa(limit))
	if link := buildPaginationLink(c.Request(), offset, limit, total); link != "" {
		response.Header().Set("Link", link)
	}
	return c.JSON(http.StatusOK, models.OCPIResponse{
		StatusCode: StatusSuccess,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Data:       page,
	})
}

// GetLocation returns a single ocpi location identified by location_id.
//
// @Summary      Get one ocpi Location
// @Description  Retrieves a specific published Location, including its EVSEs and Connectors.
// @Tags         locations
// @Produce      json
// @Security     TokenAuth
// @Param        location_id path string true "Location ID" maxlength(36)
// @Param        X-Request-ID header string true "Unique OCPI request identifier"
// @Param        X-Correlation-ID header string true "OCPI correlation identifier"
// @Success      200 {object} models.OCPILocationResponse
// @Failure      401 {object} models.OCPIResponse
// @Failure      404 {object} models.OCPIResponse "Location not found"
// @Router       /ocpi/2.2.1/locations/{location_id} [get]
func (h *OCPISender) GetLocation(c *echo.Context) error {
	location, ok := h.findLocation(c.Param("location_id"))
	if !ok {
		return h.writeObjectNotFound(c, ocpiUnknownLocation, "Location not found")
	}
	return h.writeObjectSuccess(c, toOCPILocation(*location, h.countryCode, h.partyID))
}

// GetEVSE returns one ocpi evse identified by location_id and evse_uid.
//
// @Summary      Get one ocpi evse
// @Description  Retrieves a specific EVSE from a published Location.
// @Tags         locations
// @Produce      json
// @Security     TokenAuth
// @Param        location_id path string true "Location ID" maxlength(36)
// @Param        evse_uid path string true "EVSE UID" maxlength(36)
// @Param        X-Request-ID header string true "Unique OCPI request identifier"
// @Param        X-Correlation-ID header string true "OCPI correlation identifier"
// @Success      200 {object} models.OCPIEVSEResponse
// @Failure      401 {object} models.OCPIResponse
// @Failure      404 {object} models.OCPIResponse "Location or EVSE not found"
// @Router       /ocpi/2.2.1/locations/{location_id}/{evse_uid} [get]
func (h *OCPISender) GetEVSE(c *echo.Context) error {
	location, ok := h.findLocation(c.Param("location_id"))
	if !ok {
		return h.writeObjectNotFound(c, ocpiUnknownLocation, "Location not found")
	}
	ocpiLocation := toOCPILocation(*location, h.countryCode, h.partyID)
	for _, evse := range ocpiLocation.EVSEs {
		if strings.EqualFold(evse.UID, c.Param("evse_uid")) {
			return h.writeObjectSuccess(c, evse)
		}
	}
	return h.writeObjectNotFound(c, ocpiGenericClientError, "EVSE not found")
}

// GetConnector returns one ocpi connector identified by the complete object path
//
// @Summary      get one ocpi connector
// @Description  Retrieves a specific connector from an EVSE in a published Location.
// @Tags         locations
// @Produce      json
// @Security     TokenAuth
// @Param        location_id path string true "Location ID" maxlength(36)
// @Param        evse_uid path string true "EVSE UID" maxlength(36)
// @Param        connector_id path string true "Connector ID" maxlength(36)
// @Param        X-Request-ID header string true "Unique OCPI request identifier"
// @Param        X-Correlation-ID header string true "OCPI correlation identifier"
// @Success      200 {object} models.OCPIConnectorResponse
// @Failure      401 {object} models.OCPIResponse
// @Failure      404 {object} models.OCPIResponse "Location, EVSE or Connector not found"
// @Router       /ocpi/2.2.1/locations/{location_id}/{evse_uid}/{connector_id} [get]
func (h *OCPISender) GetConnector(c *echo.Context) error {
	location, ok := h.findLocation(c.Param("location_id"))
	if !ok {
		return h.writeObjectNotFound(c, ocpiUnknownLocation, "Location not found")
	}
	ocpiLocation := toOCPILocation(*location, h.countryCode, h.partyID)
	for _, evse := range ocpiLocation.EVSEs {
		if !strings.EqualFold(evse.UID, c.Param("evse_uid")) {
			continue
		}
		for _, connector := range evse.Connectors {
			if strings.EqualFold(connector.ID, c.Param("connector_id")) {
				return h.writeObjectSuccess(c, connector)
			}
		}
		return h.writeObjectNotFound(c, ocpiGenericClientError, "Connector not found")
	}
	return h.writeObjectNotFound(c, ocpiGenericClientError, "EVSE not found")
}

func (h *OCPISender) findLocation(id string) (*models.Location, bool) {
	for i := range h.locations {
		if strings.EqualFold(h.locations[i].ID, id) {
			return &h.locations[i], true
		}
	}
	return nil, false
}

func (h *OCPISender) writeObjectSuccess(c *echo.Context, data any) error {
	return c.JSON(http.StatusOK, models.OCPIResponse{
		StatusCode: StatusSuccess,
		Timestamp:  time.Now().UTC().Format(time.RFC3339Nano),
		Data:       data,
	})
}
func (h *OCPISender) writeObjectNotFound(c *echo.Context, statusCode int, message string) error {
	return c.JSON(http.StatusNotFound, models.OCPIResponse{
		StatusCode:    statusCode,
		StatusMessage: message,
		Timestamp:     time.Now().UTC().Format(time.RFC3339Nano),
	})
}
const (
	ocpiGenericClientError = 2000
	ocpiUnknownLocation    = 2003
)

// this is ocpi success status_code used in response envelopes
const StatusSuccess = 1000

func toOCPILocation(item models.Location, countryCode, partyID string) models.OCPILocation {
	evses := make([]models.OCPIEVSE, 0, len(item.EVSEs))
	for _, evse := range item.EVSEs {
		connectors := make([]models.OCPIConnector, 0, len(evse.Connectors))
		for _, connector := range evse.Connectors {
			connectors = append(connectors, models.OCPIConnector{
				ID:               connector.ID,
				Standard:         connector.Standard,
				Format:           connector.Format,
				PowerType:        connector.PowerType,
				MaxVoltage:       connector.MaxVoltage,
				MaxAmperage:      connector.MaxAmperage,
				MaxElectricPower: int(math.Round(connector.MaxKW * 1000)),
				LastUpdated:      connector.LastUpdated,
			})
		}
		evses = append(evses, models.OCPIEVSE{
			UID:         evse.UID,
			Status:      evse.Status,
			Connectors:  connectors,
			LastUpdated: evse.LastUpdated,
		})
	}

	country := item.Country
	if len(country) == 3 {
		// The demo seed stores "IND" in Country. Keep that alpha-3 sample value
		// uppercase; CountryCode above separately identifies the CPO's country.
		country = strings.ToUpper(country)
	}

	return models.OCPILocation{
		CountryCode: countryCode,
		PartyID:     partyID,
		ID:          item.ID,
		Publish:     true,
		Name:        item.Name,
		Address:     item.Address,
		City:        item.City,
		Country:     country,
		Coordinates: models.OCPICoordinates{
			Latitude:  strconv.FormatFloat(item.Latitude, 'f', 6, 64),
			Longitude: strconv.FormatFloat(item.Longitude, 'f', 6, 64),
		},
		TimeZone:    "Asia/Kolkata",
		EVSEs:       evses,
		LastUpdated: item.LastUpdated,
	}
}

func parseDateRange(fromValue, toValue string) (time.Time, time.Time, bool) {
	var from, to time.Time
	var err error
	if fromValue != "" {
		from, err = time.Parse(time.RFC3339, fromValue)
		if err != nil {
			return time.Time{}, time.Time{}, false
		}
	}
	if toValue != "" {
		to, err = time.Parse(time.RFC3339, toValue)
		if err != nil {
			return time.Time{}, time.Time{}, false
		}
	}
	if !from.IsZero() && !to.IsZero() && !from.Before(to) {
		return time.Time{}, time.Time{}, false
	}
	return from, to, true
}

func inDateRange(lastUpdated string, from, to time.Time) bool {
	if from.IsZero() && to.IsZero() {
		return true
	}
	updated, err := time.Parse(time.RFC3339, lastUpdated)
	if err != nil {
		return false
	}
	if !from.IsZero() && updated.Before(from) {
		return false
	}
	return to.IsZero() || updated.Before(to)
}

func parseQueryInt(value string, fallback int, strictlyPositive bool) (int, bool) {
	if value == "" {
		return fallback, true
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 0 || (strictlyPositive && n == 0) {
		return 0, false
	}
	return n, true
}

func writeInvalidQuery(c *echo.Context, message string) error {
	return c.JSON(http.StatusBadRequest, models.OCPIResponse{
		StatusCode:    ocpiInvalidParams,
		StatusMessage: message,
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
	})
}

func buildPaginationLink(request *http.Request, offset, limit, total int) string {
	if request == nil || request.URL == nil || request.Host == "" {
		return ""
	}
	scheme := "http"
	if request.TLS != nil {
		scheme = "https"
	} else if forwarded := request.Header.Get("X-Forwarded-Proto"); forwarded == "http" || forwarded == "https" {
		scheme = forwarded
	}
	base := scheme + "://" + request.Host + request.URL.Path
	links := make([]string, 0, 2)
	if offset < total && total-offset > limit {
		links = append(links, fmt.Sprintf("<%s>; rel=\"next\"", paginationURL(base, request.URL.Query(), offset+limit, limit)))
	}
	if offset > 0 {
		previous := offset - limit
		if previous < 0 {
			previous = 0
		}
		links = append(links, fmt.Sprintf("<%s>; rel=\"prev\"", paginationURL(base, request.URL.Query(), previous, limit)))
	}
	return strings.Join(links, ", ")
}

func paginationURL(base string, original url.Values, offset, limit int) string {
	query := make(url.Values, len(original)+2)
	for key, values := range original {
		query[key] = append([]string(nil), values...)
	}
	query.Set("offset", strconv.Itoa(offset))
	query.Set("limit", strconv.Itoa(limit))
	return base + "?" + query.Encode()
}

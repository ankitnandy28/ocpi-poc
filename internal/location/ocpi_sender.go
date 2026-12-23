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

// OCPISender exposes the CPO's local locations through the OCPI Locations module.
// It reads the same in-memory source used by the local CPO API; it does not call
// the CPO over HTTP because this handler now runs inside the CPO server itself.
type OCPISender struct {
	locations   []models.Location
	countryCode string
	partyID     string
}

func NewOCPISender(locations []models.Location) *OCPISender {
	return &OCPISender{
		locations:   append([]models.Location(nil), locations...),
		countryCode: config.CountryCode,
		partyID:     config.PartyID,
	}
}

// List returns one page of OCPI Locations.
//
// @Summary      List OCPI charging locations
// @Description  Returns the CPO's published locations with OCPI pagination and optional last_updated date filters.
// @Tags         locations
// @Produce      json
// @Security     TokenAuth
// @Param        date_from query string false "Inclusive RFC3339 lower timestamp bound"
// @Param        date_to query string false "Exclusive RFC3339 upper timestamp bound"
// @Param        offset query int false "Number of items to skip" default(0) minimum(0)
// @Param        limit query int false "Page size" default(10) minimum(1) maximum(100)
// @Success      200 {object} models.OCPIResponse
// @Header       200 {string} X-Total-Count "Number of matching locations before pagination"
// @Header       200 {string} X-Limit "Page size used"
// @Header       200 {string} Link "Pagination links"
// @Failure      400 {object} models.OCPIResponse "Invalid date filter"
// @Failure      401 {object} models.OCPIResponse "Invalid token"
// @Router       /ocpi/2.3.0/locations [get]
func (h *OCPISender) List(c *echo.Context) error {
	from, to, valid := parseDateRange(c.QueryParam("date_from"), c.QueryParam("date_to"))
	if !valid {
		return c.JSON(http.StatusBadRequest, models.OCPIResponse{
			StatusCode:    ocpiInvalidParams,
			StatusMessage: "date_from and date_to must use RFC3339 format",
			Timestamp:     time.Now().UTC().Format(time.RFC3339),
		})
	}

	filtered := make([]models.Location, 0, len(h.locations))
	for _, item := range h.locations {
		if inDateRange(item.LastUpdated, from, to) {
			filtered = append(filtered, item)
		}
	}

	offset := parseNonNegativeInt(c.QueryParam("offset"), 0)
	limit := parsePositiveInt(c.QueryParam("limit"), defaultOCPIPageLimit)
	if limit > maxOCPIPageLimit {
		limit = maxOCPIPageLimit
	}
	total := len(filtered)
	start := min(offset, total)
	end := min(start+limit, total)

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
		// The sample data stores ISO alpha-3 country codes in Country.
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

func parseNonNegativeInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 0 {
		return fallback
	}
	return n
}

func parsePositiveInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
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
	if offset+limit < total {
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

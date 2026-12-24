// discovery package is serving ocpi versions and version details endpoints for cpo
package discovery

import (
	"net/http"
	"strings"
	"time"

	"example.com/ocpi-poc/internal/models"

	"github.com/labstack/echo/v5"
)

const (
	supportedOCPIversion = models.OCPIProtocolVersion
	ocpiSuccessCode      = 1000
)

// this struct is making cpo's public ocpi versions and version details responses.
type Handler struct {
	baseURL string
}

// this func make discovery responses using cpo's known public base url
func NewHandler(baseURL string) *Handler {
	return &Handler{
		baseURL: strings.TrimRight(baseURL, "/"),
	}
}

// GetVersions lists the supported ocpi protocol versions.
//
// @Summary      Get supported OCPI versions
// @Description  Returns the OCPI protocol versions supported by this platform and the URL for each version. Both OCPI message-ID headers are required.
// @Tags         discovery
// @Produce      json
// @Security     TokenAuth
// @Param        X-Request-ID header string true "Unique OCPI request identifier"
// @Param        X-Correlation-ID header string true "OCPI correlation identifier"
// @Success      200 {object} models.OCPIVersionsReply
// @Failure      400 {object} models.OCPIResponse
// @Failure      401 {object} models.OCPIResponse
// @Header       200 {string} X-Request-ID "Echoed request identifier"
// @Header       200 {string} X-Correlation-ID "Echoed correlation identifier"
// @Router       /ocpi/versions [get]
func (h *Handler) GetVersions(c *echo.Context) error {
	versions := []models.OCPIVersion{
		{
			Version: supportedOCPIversion,
			URL:     h.baseURL + models.OCPIProtocolVersionPath,
		},
	}
	reply := models.OCPIVersionsReply{
		StatusCode: ocpiSuccessCode,
		Timestamp:  timestamp(),
		Data:       versions,
	}
	return c.JSON(http.StatusOK, reply)
}

// GetVersionDetails lists the ocpi modules and endpoint URLs supported by this platform.
//
// @Summary      Get ocpi version details
// @Description  Returns the supported OSPI version, module identifiers, interface roles, and endpoint URLs. Both OCPI message-ID headers are required.
// @Tags         discovery
// @Produce      json
// @Security     TokenAuth
// @Param        X-Request-ID header string true "Unique OCPI request identifier"
// @Param        X-Correlation-ID header string true "OCPI correlation identifier"
// @Success      200 {object} models.OCPIVersionDetailsReply
// @Failure      400 {object} models.OCPIResponse
// @Failure      401 {object} models.OCPIResponse
// @Header       200 {string} X-Request-ID "Echoed request identifier"
// @Header       200 {string} X-Correlation-ID "Echoed correlation identifier"
// @Router       /ocpi/2.2.1 [get]
func (h *Handler) GetVersionDetails(c *echo.Context) error {
	details := models.OCPIVersionDetailsData{
		Version: supportedOCPIversion,
		Endpoints: []models.OCPIEndpoint{
			{
				Identifier: "credentials",
				Role:       "RECEIVER",
				URL: h.baseURL +
					models.OCPIProtocolVersionPath + "/credentials",
			},
			{
				Identifier: "locations",
				Role:       "SENDER",
				URL: h.baseURL +
					models.OCPIProtocolVersionPath + "/locations",
			},
		},
	}
	reply := models.OCPIVersionDetailsReply{
		StatusCode: ocpiSuccessCode,
		Timestamp:  timestamp(),
		Data:       details,
	}
	return c.JSON(http.StatusOK, reply)
}

// timestamp func is giving current utc timestamp for ocpi response envelope
func timestamp() string {
	return time.Now().UTC().Format(time.RFC3339)
}

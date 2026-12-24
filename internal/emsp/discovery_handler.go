package emsp

import (
	"net/http"
	"strings"
	"time"

	"example.com/ocpi-poc/internal/models"
	"github.com/labstack/echo/v5"
)

const emspSupportedOCPIversion = models.OCPIProtocolVersion

// this publishes ocpi versions and module urls implemented by emsp
type DiscoveryHandler struct {
	baseURL string
}

// creating discovery responses using the eMSP public base url
func NewDiscoveryHandler(baseURL string) *DiscoveryHandler {
	return &DiscoveryHandler{baseURL: strings.TrimRight(baseURL, "/")}
}

// GetVersions advertises the OCPI versions supported by this emsp
//
// @Summary      Get emsp supported ocpi versions
// @Tags         discovery
// @Produce      json
// @Security     TokenAuth
// @Param        X-Request-ID header string true "Unique ocpi request identifier"
// @Param        X-Correlation-ID header string true "ocpi correlation identifier"
// @Success      200 {object} models.OCPIVersionsReply
// @Header       200 {string} X-Request-ID "Echoed request identifier"
// @Header       200 {string} X-Correlation-ID "Echoed correlation identifier"
// @Failure      401 {object} models.OCPIResponse
// @Router       /ocpi/versions [get]
func (h *DiscoveryHandler) GetVersions(c *echo.Context) error {
	return c.JSON(http.StatusOK, models.OCPIVersionsReply{
		StatusCode: ocpiSuccessStatusCode,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Data: []models.OCPIVersion{{
			Version: emspSupportedOCPIversion,
			URL:     h.baseURL + models.OCPIProtocolVersionPath,
		}},
	})
}

// GetVersionDetails showing emsp Credentials and locations receiver endpoints.
//
// @Summary      Get eMSP OCPI version details
// @Tags         discovery
// @Produce      json
// @Security     TokenAuth
// @Param        X-Request-ID header string true "Unique OCPI request identifier"
// @Param        X-Correlation-ID header string true "OCPI correlation identifier"
// @Success      200 {object} models.OCPIVersionDetailsReply
// @Header       200 {string} X-Request-ID "Echoed request identifier"
// @Header       200 {string} X-Correlation-ID "Echoed correlation identifier"
// @Failure      401 {object} models.OCPIResponse
// @Router       /ocpi/2.2.1 [get]
func (h *DiscoveryHandler) GetVersionDetails(c *echo.Context) error {
	return c.JSON(http.StatusOK, models.OCPIVersionDetailsReply{
		StatusCode: ocpiSuccessStatusCode,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Data: models.OCPIVersionDetailsData{
			Version: emspSupportedOCPIversion,
			Endpoints: []models.OCPIEndpoint{
				{
					Identifier: "credentials",
					Role:       "RECEIVER",
					URL:        h.baseURL + models.OCPIProtocolVersionPath + "/credentials",
				},
				{
					Identifier: "locations",
					Role:       "RECEIVER",
					URL:        h.baseURL + models.OCPIProtocolVersionPath + "/locations",
				},
			},
		},
	})
}

package emsp

import (
	"net/http"
	"strings"
	"time"

	"example.com/ocpi-poc/internal/models"
	"github.com/labstack/echo/v5"
)

const emspSupportedOCPIversion = "2.3.0"

// DiscoveryHandler publishes the OCPI modules implemented by the eMSP.
type DiscoveryHandler struct {
	baseURL string
}

func NewDiscoveryHandler(baseURL string) *DiscoveryHandler {
	return &DiscoveryHandler{baseURL: strings.TrimRight(baseURL, "/")}
}

// GetVersions advertises the OCPI versions supported by this eMSP.
//
// @Summary      Get eMSP supported OCPI versions
// @Tags         discovery
// @Produce      json
// @Success      200 {object} models.OCPIVersionsReply
// @Router       /ocpi/versions [get]
func (h *DiscoveryHandler) GetVersions(c *echo.Context) error {
	return c.JSON(http.StatusOK, models.OCPIVersionsReply{
		StatusCode: ocpiSuccessStatusCode,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Data: []models.OCPIVersion{{
			Version: emspSupportedOCPIversion,
			URL:     h.baseURL + "/ocpi/" + emspSupportedOCPIversion,
		}},
	})
}

// GetVersionDetails advertises the eMSP's Locations receiver endpoint.
//
// @Summary      Get eMSP OCPI version details
// @Tags         discovery
// @Produce      json
// @Success      200 {object} models.OCPIVersionDetailsReply
// @Router       /ocpi/2.3.0 [get]
func (h *DiscoveryHandler) GetVersionDetails(c *echo.Context) error {
	return c.JSON(http.StatusOK, models.OCPIVersionDetailsReply{
		StatusCode: ocpiSuccessStatusCode,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Data: models.OCPIVersionDetailsData{
			Version: emspSupportedOCPIversion,
			Endpoints: []models.OCPIEndpoint{{
				Identifier: "locations",
				Role:       "RECEIVER",
				URL:        h.baseURL + "/ocpi/" + emspSupportedOCPIversion + "/locations",
			}},
		},
	})
}

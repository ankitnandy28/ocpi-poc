package discovery

import (
	"net/http"
	"strings"
	"time"

	"example.com/ocpi-poc/internal/models"

	"github.com/labstack/echo/v5"
)

const (
	supportedOCPIversion = "2.3.0"
	ocpiSuccessCode      = 1000
)

// to handle ocpi version and endpoint discovery requests
type Handler struct {
	baseURL string
}

// making discovery handler using public cpo base url.
func NewHandler(baseURL string) *Handler {
	return &Handler{
		baseURL: strings.TrimRight(baseURL, "/"),
	}
}

// GetVersions lists the supported OCPI protocol versions.
//
// @Summary      Get supported OCPI versions
// @Description  Returns the OCPI protocol versions supported by this platform and the URL for each version. Both OCPI message-ID headers are required.
// @Tags         discovery
// @Produce      json
// @Param        X-Request-ID header string true "Unique OCPI request identifier"
// @Param        X-Correlation-ID header string true "OCPI correlation identifier"
// @Success      200 {object} models.OCPIVersionsReply
// @Failure      400 {object} models.OCPIVersionsReply
// @Header       200 {string} X-Request-ID "Echoed request identifier"
// @Header       200 {string} X-Correlation-ID "Echoed correlation identifier"
// @Header       400 {string} X-Request-ID "Echoed request identifier when supplied"
// @Header       400 {string} X-Correlation-ID "Echoed correlation identifier when supplied"
// @Router       /ocpi/versions [get]
func (h *Handler) GetVersions(c *echo.Context) error {
	versions := []models.OCPIVersion{
		{
			Version: supportedOCPIversion,
			URL:     h.baseURL + "/ocpi/" + supportedOCPIversion,
		},
	}

	reply := models.OCPIVersionsReply{
		StatusCode: ocpiSuccessCode,
		Timestamp:  timestamp(),
		Data:       versions,
	}

	return c.JSON(http.StatusOK, reply)
}

// GetVersionDetails lists the OCPI modules and endpoint URLs supported by this platform.
//
// @Summary      Get OCPI version details
// @Description  Returns the supported OCPI version, module identifiers, interface roles, and endpoint URLs. Both OCPI message-ID headers are required.
// @Tags         discovery
// @Produce      json
// @Param        X-Request-ID header string true "Unique OCPI request identifier"
// @Param        X-Correlation-ID header string true "OCPI correlation identifier"
// @Success      200 {object} models.OCPIVersionDetailsReply
// @Failure      400 {object} models.OCPIVersionDetailsReply
// @Header       200 {string} X-Request-ID "Echoed request identifier"
// @Header       200 {string} X-Correlation-ID "Echoed correlation identifier"
// @Header       400 {string} X-Request-ID "Echoed request identifier when supplied"
// @Header       400 {string} X-Correlation-ID "Echoed correlation identifier when supplied"
// @Router       /ocpi/2.3.0 [get]
func (h *Handler) GetVersionDetails(c *echo.Context) error {
	details := models.OCPIVersionDetailsData{
		Version: supportedOCPIversion,
		Endpoints: []models.OCPIEndpoint{
			{
				Identifier: "credentials",
				Role:       "RECEIVER",
				URL: h.baseURL +
					"/ocpi/" + supportedOCPIversion + "/credentials",
			},
			{
				Identifier: "locations",
				Role:       "SENDER",
				URL: h.baseURL +
					"/ocpi/" + supportedOCPIversion + "/locations",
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

// timestamp giving current utc time in RFC3339 style
func timestamp() string {
	return time.Now().UTC().Format(time.RFC3339)
}

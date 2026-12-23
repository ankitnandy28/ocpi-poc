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

// GetVersions is giving ocpi versions supported by this cpo
//
// @Summary      list supported OCPI versions
// @Description  public discovery endpoint. No authorization token required.
// @Tags         discovery
// @Produce      json
// @Success      200{object} models.OCPIVersionsReply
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

// GetVersionDetails is giving modules supported by OCPI 2.3.0
//
// @Summary      list OCPI 2.3.0 endpoints
// @Description  give available OCPI modules and their endpoint URLs.
// @Tags         discovery
// @Produce      json
// @Success      200{object} models.OCPIVersionDetailsReply
// @Router       /ocpi/2.3.0[get]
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

package emsp

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"example.com/ocpi-poc/internal/credentials"
	"example.com/ocpi-poc/internal/models"
	"example.com/ocpi-poc/internal/ocpi"
	"github.com/labstack/echo/v5"
)

const (
	emspCredentialsRoute = models.OCPIProtocolVersionPath + "/credentials"
	maxCredentialsBody   = 1024 * 1024
)

// implements the emsp side of the symmetric ocpi
// redentials module (get, post, put and delete)
type CredentialsReceiver struct {
	store   *PeerCredentialsStore
	baseURL string
	client  *Client
}

// creating emsp symmetric credentials module handler
func NewCredentialsReceiver(store *PeerCredentialsStore, baseURL string, client *Client) *CredentialsReceiver {
	if client == nil {
		client = NewClient(10 * time.Second)
	}
	return &CredentialsReceiver{
		store:   store,
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  client,
	}
}

// nounts get, post, put and delete for the emsp credentials endpoint
func (h *CredentialsReceiver) RegisterRoutes(e *echo.Echo) {
	e.GET(emspCredentialsRoute, h.Get, h.middleware)
	e.POST(emspCredentialsRoute, h.Post, h.middleware)
	e.PUT(emspCredentialsRoute, h.Put, h.middleware)
	e.DELETE(emspCredentialsRoute, h.Delete, h.middleware)
}

func (h *CredentialsReceiver) middleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		requestID := strings.TrimSpace(c.Request().Header.Get(ocpi.RequestIDHeader))
		correlationID := strings.TrimSpace(c.Request().Header.Get(ocpi.CorrelationIDHeader))
		if requestID == "" || correlationID == "" {
			return h.failure(c, http.StatusBadRequest, credentials.StatusNotEnoughInfo, "X-Request-ID and X-Correlation-ID are required")
		}
		if h.store == nil || !h.store.AuthorizesCredentials(c.Request().Header.Get("Authorization")) {
			c.Response().Header().Del(ocpi.RequestIDHeader)
			c.Response().Header().Del(ocpi.CorrelationIDHeader)
			return h.failure(c, http.StatusUnauthorized, credentials.StatusUnknownToken, "invalid or missing OCPI credentials token")
		}
		c.Response().Header().Set(ocpi.RequestIDHeader, requestID)
		c.Response().Header().Set(ocpi.CorrelationIDHeader, correlationID)
		return next(c)
	}
}

// Get returns credentials object peer must use to access this emsp.
// @Summary Get emsp credentials
// @Tags credentials
// @Produce json
// @Security tokenauth
// @Param X-Request-ID header string true unique ocpi request identifier
// @Param X-Correlation-ID header string true "OCPI correlation identifier
// @Success 200{object} models.OCPICredentialsReply
// @Failure 401{object} models.OCPIResponse
// @Router /ocpi/2.2.1/credentials [get]
func (h *CredentialsReceiver) Get(c *echo.Context) error {
	return h.success(c, h.ownCredentials(h.store.OwnToken()))
}

// post accepts a new peer Credentials registration
// @Summary register a peer with the eMSP
// @Tags credentials
// @Accept json
// @Produce json
// @Security tokenauth
// @Param X-Request-ID header string true unique ocpi request identifier
// @Param X-Correlation-ID header string true ocpi correlation identifier
// @Param credentials body models.OCPICredentials true Peer credentials
// @Success 200 {object} models.ocpicredentialsreply
// @Failure 400 {object} models.ocpiResponse
// @Failure 405 {object} models.ocpiResponse "Peer is already registered; use Put"
// @Failure 502 {object} models.opciResponse "Peer discovery failed"
// @Router /ocpi/2.2.1/credentials [post]
func (h *CredentialsReceiver) Post(c *echo.Context) error {
	if h.store.IsRegistered() {
		return h.failure(c, http.StatusMethodNotAllowed, credentials.StatusAlreadyRegistered, "already registered; use PUT to update credentials")
	}
	return h.register(c, false)
}

// put rotates credentials for an existing peer
// @Summary Update peer Credentials at the emsp
// @Tags credentials
// @Accept json
// @Produce json
// @Security TokenAuth
// @Param X-Request-ID header string true "Unique OCPI request identifier"
// @Param X-Correlation-ID header string true "OCPI correlation identifier"
// @Param credentials body models.OCPICredentials true "Updated peer credentials"
// @Success 200 {object} models.OCPICredentialsReply
// @Failure 405 {object} models.OCPIResponse "Peer is not registered; use POST"
// @Failure 502 {object} models.OCPIResponse "Peer discovery failed"
// @Router /ocpi/2.2.1/credentials [put]
func (h *CredentialsReceiver) Put(c *echo.Context) error {
	if !h.store.IsRegistered() {
		return h.failure(c, http.StatusMethodNotAllowed, credentials.StatusNotEnoughInfo, "not registered; use POST first")
	}
	return h.register(c, true)
}

// Delete removing the emsp's incoming peer registration.
// @Summary delete emsp peer Credentials registration
// @Tags credentials
// @Produce json
// @Security TokenAuth
// @Param X-Request-ID header string true "Unique OCPI request identifier"
// @Param X-Correlation-ID header string true "OCPI correlation identifier"
// @Success 200 {object} models.OCPIResponse
// @Failure 401 {object} models.OCPIResponse
// @Router /ocpi/2.2.1/credentials [delete]
func (h *CredentialsReceiver) Delete(c *echo.Context) error {
	c.Response().Header().Del(ocpi.RequestIDHeader)
	c.Response().Header().Del(ocpi.CorrelationIDHeader)
	if err := h.store.DeletePeerContext(c.Request().Context()); err != nil {
		return h.failure(c, http.StatusInternalServerError, credentials.StatusServerError, "could not remove persisted peer Credentials")
	}
	return h.success(c, nil)
}

func (h *CredentialsReceiver) register(c *echo.Context, replace bool) error {
	var peer models.OCPICredentials
	decoder := json.NewDecoder(io.LimitReader(c.Request().Body, maxCredentialsBody))
	if err := decoder.Decode(&peer); err != nil {
		return h.failure(c, http.StatusBadRequest, credentials.StatusNotEnoughInfo, "invalid JSON credentials body")
	}
	if err := credentials.ValidatePeer(peer); err != nil {
		return h.failure(c, http.StatusBadRequest, credentials.StatusNotEnoughInfo, err.Error())
	}
	if !isAbsoluteHTTPURL(peer.URL) {
		return h.failure(c, http.StatusBadRequest, credentials.StatusNotEnoughInfo, "peer URL must be an absolute HTTP(S) Versions endpoint")
	}
	if err := h.validatePeer(c, peer); err != nil {
		return h.failure(c, http.StatusBadGateway, credentials.StatusMissingEndpoint, err.Error())
	}
	issuedToken, err := h.store.RegisterPeerContext(c.Request().Context(), peer, replace)
	if err != nil {
		return h.failure(c, http.StatusInternalServerError, credentials.StatusServerError, "could not persist peer Credentials")
	}
	return h.success(c, h.ownCredentials(issuedToken))
}

func (h *CredentialsReceiver) validatePeer(_ *echo.Context, peer models.OCPICredentials) error {
	parsed, err := url.ParseRequestURI(peer.URL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("peer URL must be an absolute HTTP(S) Versions endpoint")
	}
	var versions models.OCPIVersionsReply
	if err := h.client.GetJSON(peer.URL, peer.Token, &versions); err != nil {
		return fmt.Errorf("discover peer Versions endpoint: %w", err)
	}
	if versions.StatusCode != ocpiSuccessStatusCode {
		return fmt.Errorf("peer Versions endpoint returned OCPI status %d", versions.StatusCode)
	}
	var versionURL string
	for _, version := range versions.Data {
		if version.Version == models.OCPIProtocolVersion {
			versionURL = version.URL
			break
		}
	}
	if !isAbsoluteHTTPURL(versionURL) {
		return fmt.Errorf("peer does not advertise an absolute URL for OCPI %s", models.OCPIProtocolVersion)
	}
	endpoints, err := h.client.DiscoverEndpoints(versionURL, peer.Token)
	if err != nil {
		return fmt.Errorf("discover peer module endpoints: %w", err)
	}
	var credentialsURL, locationsURL string
	for _, endpoint := range endpoints {
		switch strings.ToLower(endpoint.Identifier) {
		case "credentials":
			if strings.EqualFold(endpoint.Role, "RECEIVER") {
				credentialsURL = endpoint.URL
			}
		case "locations":
			if strings.EqualFold(endpoint.Role, "SENDER") {
				locationsURL = endpoint.URL
			}
		}
	}
	if !isAbsoluteHTTPURL(credentialsURL) {
		return fmt.Errorf("peer must expose an absolute HTTP(S) Credentials RECEIVER endpoint")
	}
	if !isAbsoluteHTTPURL(locationsURL) {
		return fmt.Errorf("peer must expose an absolute HTTP(S) Locations SENDER endpoint")
	}
	return nil
}
func isAbsoluteHTTPURL(value string) bool {
	parsed, err := url.ParseRequestURI(value)
	return err == nil && parsed.Host != "" && (parsed.Scheme == "http" || parsed.Scheme == "https")
}
func (h *CredentialsReceiver) ownCredentials(token string) models.OCPICredentials {
	return models.OCPICredentials{
		Token: token,
		URL:   h.baseURL + models.OCPIProtocolVersionsPath,
		Roles: []models.OCPIRole{{
			Role: "EMSP",
			BusinessDetails: models.OCPIPartyBusinessDetails{
				Name: "Mock eMSP (demo)",
			},
			CountryCode: "IN",
			PartyID:     "MSP",
		}},
	}
}
func (h *CredentialsReceiver) success(c *echo.Context, data any) error {
	return c.JSON(http.StatusOK, models.OCPIResponse{
		StatusCode: credentials.StatusSuccess,
		Timestamp:  time.Now().UTC().Format(time.RFC3339Nano),
		Data:       data,
	})
}

func (h *CredentialsReceiver) failure(c *echo.Context, httpStatus, ocpiStatus int, message string) error {
	if httpStatus == http.StatusBadRequest || httpStatus == http.StatusUnauthorized {
		c.Response().Header().Del(ocpi.RequestIDHeader)
		c.Response().Header().Del(ocpi.CorrelationIDHeader)
	}
	return c.JSON(httpStatus, models.OCPIResponse{
		StatusCode:    ocpiStatus,
		StatusMessage: message,
		Timestamp:     time.Now().UTC().Format(time.RFC3339Nano),
	})
}

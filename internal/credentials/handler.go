package credentials

import (
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"example.com/ocpi-poc/internal/config"
	"example.com/ocpi-poc/internal/models"
	"example.com/ocpi-poc/internal/ocpi"
	"github.com/labstack/echo/v5"
)

const (
	ocpiVersion          = models.OCPIProtocolVersion
	credentialsRoute     = models.OCPIProtocolVersionPath + "/credentials"
	maxCredentialsBytes  = 1024 * 1024
	maxDiscoveryBodySize = 2 * 1024 * 1024
)

// handler implements cposide ocpi credentials module
type Handler struct {
	store                 *TokenStore
	cpoBaseURL            string
	bootstrapToken        string
	httpClient            *http.Client
	additionalAuthorizers []func(string) bool
	bootstrapAllowed      func() bool
	credentialsToken      func() string
}

// newhandler will create credentials handler with default bootstrap token policy
func NewHandler(store *TokenStore, cpoBaseURL, bootstrapToken string, additionalAuthorizers ...func(string) bool) *Handler {
	return NewHandlerWithBootstrapPolicy(store, cpoBaseURL, bootstrapToken, nil, additionalAuthorizers...)
}

// this func allowing server composition to retire bootstrap token as soon as either any one registration direction is established. A nil policy default is to retiring it after inbound registration
func NewHandlerWithBootstrapPolicy(store *TokenStore, cpoBaseURL, bootstrapToken string, bootstrapAllowed func() bool, additionalAuthorizers ...func(string) bool) *Handler {
	if store == nil {
		store = NewTokenStore()
	}
	return &Handler{
		store:                 store,
		cpoBaseURL:            strings.TrimRight(cpoBaseURL, "/"),
		bootstrapToken:        bootstrapToken,
		httpClient:            &http.Client{Timeout: 10 * time.Second},
		additionalAuthorizers: additionalAuthorizers,
		bootstrapAllowed:      bootstrapAllowed,
	}
}

// now selecting the token this cpo has issued to its  peer. This covers both emsp and cpo starting registration
func (h *Handler) SetCredentialsTokenProvider(provider func() string) {
	if h != nil {
		h.credentialsToken = provider
	}
}

// this func attaches credentials methods to cpo echo app
func (h *Handler) RegisterRoutes(e *echo.Echo) {
	e.GET(credentialsRoute, h.Get, h.AuthMiddleware)
	e.POST(credentialsRoute, h.Post, h.AuthMiddleware)
	e.PUT(credentialsRoute, h.Put, h.AuthMiddleware)
	e.DELETE(credentialsRoute, h.Delete, h.AuthMiddleware)
}

// thisaccepts bootstrap token during registration and the token issued by this cpo after registration
func (h *Handler) AuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		requestID := strings.TrimSpace(c.Request().Header.Get(ocpi.RequestIDHeader))
		correlationID := strings.TrimSpace(c.Request().Header.Get(ocpi.CorrelationIDHeader))
		if requestID == "" || correlationID == "" {
			return h.writeFailure(c, http.StatusBadRequest, StatusNotEnoughInfo,
				"X-Request-ID and X-Correlation-ID are required")
		}
		// i am trying bootstrap only as temporary onboarding credential. Once it is saidpeer is registered, only issued peer tokens accepted
		got := c.Request().Header.Get("Authorization")
		allowBootstrap := !h.store.IsRegistered()
		if h.bootstrapAllowed != nil {
			allowBootstrap = h.bootstrapAllowed()
		}
		authorized := h.store.MatchesIssuedAuthorization(got) ||
			(allowBootstrap && secureEqual(got, authorizationHeader(h.bootstrapToken)))
		if !authorized {
			for _, authorizer := range h.additionalAuthorizers {
				if authorizer != nil && authorizer(got) {
					authorized = true
					break
				}
			}
		}
		if !authorized {
			// ocpi configuration module authentication errors remove message ids, data module errors still echo the ids of incoming request
			if !isConfigurationModulePath(c.Path()) {
				c.Response().Header().Set(ocpi.RequestIDHeader, requestID)
				c.Response().Header().Set(ocpi.CorrelationIDHeader, correlationID)
			}
			return h.writeFailure(c, http.StatusUnauthorized, StatusUnknownToken, "invalid or missing token")
		}
		c.Response().Header().Set(ocpi.RequestIDHeader, requestID)
		c.Response().Header().Set(ocpi.CorrelationIDHeader, correlationID)
		return next(c)
	}
}

func authorizationHeader(raw string) string {
	return "Token " + base64.StdEncoding.EncodeToString([]byte(raw))
}

func secureEqual(a, b string) bool {
	return len(a) == len(b) && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// Get cunction gives this cpo's credentials object. New registrations return the raw cpo issued token.
// legacy hash only rows need token rotation before GET can reconstruct that token after migration 005
//
// @Summary      Get CPO credentials
// @Tags         credentials
// @Produce      json
// @Security     TokenAuth
// @Param        X-Request-ID header string true "Unique OCPI request identifier"
// @Param        X-Correlation-ID header string true "OCPI correlation identifier"
// @Header       200 {string} X-Request-ID "Echoed request identifier"
// @Header       200 {string} X-Correlation-ID "Echoed correlation identifier"
// @Success      200 {object} models.OCPICredentialsReply
// @Failure      401 {object} models.OCPIResponse
// @Failure      500 {object} models.OCPIResponse "Legacy registration has no recoverable encrypted issued token"
// @Router       /ocpi/2.2.1/credentials [get]
func (h *Handler) Get(c *echo.Context) error {
	token := ""
	if h.credentialsToken != nil {
		token = h.credentialsToken()
	}
	if token == "" {
		token = h.store.PeerToken()
	}
	if h.store.IsRegistered() && token == "" {
		return h.writeFailure(c, http.StatusInternalServerError, StatusServerError,
			"the existing registration predates encrypted issued-token storage; complete a Credentials PUT rotation before using GET")
	}
	if token == "" {
		token = h.bootstrapToken
	}
	return h.writeSuccess(c, h.ownCredentials(token))
}

// Post func below registers new peer. A registered peer must use PUT for updates
//
// @Summary      Register an OCPI peer
// @Tags         credentials
// @Accept       json
// @Produce      json
// @Security     TokenAuth
// @Param        X-Request-ID header string true "Unique OCPI request identifier"
// @Param        X-Correlation-ID header string true "OCPI correlation identifier"
// @Header       200 {string} X-Request-ID "Echoed request identifier"
// @Header       200 {string} X-Correlation-ID "Echoed correlation identifier"
// @Param        credentials body models.OCPICredentials true "Peer credentials"
// @Success      200 {object} models.OCPICredentialsReply
// @Failure      400 {object} models.OCPIResponse
// @Failure      401 {object} models.OCPIResponse
// @Failure      405 {object} models.OCPIResponse "Peer is already registered; use PUT"
// @Failure      502 {object} models.OCPIResponse "Peer discovery failed"
// @Router       /ocpi/2.2.1/credentials [post]
func (h *Handler) Post(c *echo.Context) error {
	if h.store.IsRegistered() {
		return h.writeFailure(c, http.StatusMethodNotAllowed, StatusAlreadyRegistered, "already registered; use PUT to update credentials")
	}
	return h.register(c, false)
}

// Put updates 1 existing registration and result 1 replacement token
//
// @Summary      Update OCPI peer credentials
// @Tags         credentials
// @Accept       json
// @Produce      json
// @Security     TokenAuth
// @Param        X-Request-ID header string true "Unique OCPI request identifier"
// @Param        X-Correlation-ID header string true "OCPI correlation identifier"
// @Header       200 {string} X-Request-ID "Echoed request identifier"
// @Header       200 {string} X-Correlation-ID "Echoed correlation identifier"
// @Param        credentials body models.OCPICredentials true "Peer credentials"
// @Success      200 {object} models.OCPICredentialsReply
// @Failure      400 {object} models.OCPIResponse
// @Failure      401 {object} models.OCPIResponse
// @Failure      405 {object} models.OCPIResponse "Peer is not registered; use POST"
// @Failure      502 {object} models.OCPIResponse "Peer discovery failed"
// @Router       /ocpi/2.2.1/credentials [put]
func (h *Handler) Put(c *echo.Context) error {
	if !h.store.IsRegistered() {
		return h.writeFailure(c, http.StatusMethodNotAllowed, StatusNotEnoughInfo, "not registered; use POST first")
	}
	return h.register(c, true)
}

// Delete func si removing registered peer and its issued token
//
// @Summary      Delete OCPI peer registration
// @Tags         credentials
// @Produce      json
// @Security     TokenAuth
// @Param        X-Request-ID header string true "Unique OCPI request identifier"
// @Param        X-Correlation-ID header string true "OCPI correlation identifier"
// @Success      200 {object} models.OCPIResponse
// @Failure      401 {object} models.OCPIResponse
// @Router       /ocpi/2.2.1/credentials [delete]
func (h *Handler) Delete(c *echo.Context) error {
	// OCPI 2.2.1 specifies that a successful Credentials DELETE response
	// does not include the message-routing headers.
	c.Response().Header().Del(ocpi.RequestIDHeader)
	c.Response().Header().Del(ocpi.CorrelationIDHeader)
	peer := h.store.Peer()
	if err := h.store.DeletePersisted(c.Request().Context()); err != nil {
		return h.writeFailure(c, http.StatusInternalServerError, 3001, "could not remove persisted Credentials registration")
	}
	if peer != nil && len(peer.Roles) > 0 {
		role := peer.Roles[0]
		log.Printf("credentials removed for %s/%s", role.CountryCode, role.PartyID)
	}
	return h.writeSuccess(c, nil)
}

func (h *Handler) register(c *echo.Context, rotating bool) error {
	var peer models.OCPICredentials
	if err := json.NewDecoder(io.LimitReader(c.Request().Body, maxCredentialsBytes)).Decode(&peer); err != nil {
		return h.writeFailure(c, http.StatusBadRequest, StatusNotEnoughInfo, "invalid JSON credentials body")
	}
	if err := ValidatePeer(peer); err != nil {
		return h.writeFailure(c, http.StatusBadRequest, StatusNotEnoughInfo, err.Error())
	}

	// i remember rule do not issue a token until registering peer has proved that its versions and locations receiver endpoints reachable
	if err := validatePeerDiscovery(c.Request(), h.httpClient, peer); err != nil {
		return h.writeFailure(c, http.StatusBadGateway, StatusUnsupportedVersion, err.Error())
	}
	firstRole := peer.Roles[0]
	party := Party{CountryCode: firstRole.CountryCode, PartyID: firstRole.PartyID}
	issuedToken, err := h.store.GenerateAndRememberContext(c.Request().Context(), peer, party)
	if err != nil {
		return h.writeFailure(c, http.StatusInternalServerError, 3001, "could not generate peer token")
	}
	verb := "registered"
	if rotating {
		verb = "updated"
	}
	log.Printf("credentials %s for %s/%s", verb, party.CountryCode, party.PartyID)
	return h.writeSuccess(c, h.ownCredentials(issuedToken))
}

func validatePeerDiscovery(request *http.Request, client *http.Client, peer models.OCPICredentials) error {
	parsed, err := url.ParseRequestURI(peer.URL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("peer url must be an absolute HTTP(S) Versions endpoint")
	}
	var versions models.OCPIVersionsReply
	if err := getPeerJSON(request, client, peer.URL, peer.Token, &versions); err != nil {
		return fmt.Errorf("could not discover peer Versions endpoint: %w", err)
	}
	if versions.StatusCode != StatusSuccess {
		return fmt.Errorf("peer Versions endpoint returned OCPI status %d", versions.StatusCode)
	}
	var versionURL string
	for _, version := range versions.Data {
		if version.Version == ocpiVersion {
			versionURL = version.URL
			break
		}
	}
	if versionURL == "" {
		return fmt.Errorf("peer does not advertise OCPI version %s", ocpiVersion)
	}
	var details models.OCPIVersionDetailsReply
	if err := getPeerJSON(request, client, versionURL, peer.Token, &details); err != nil {
		return fmt.Errorf("could not discover peer Version Details: %w", err)
	}
	if details.StatusCode != StatusSuccess {
		return fmt.Errorf("peer Version Details returned OCPI status %d", details.StatusCode)
	}
	for _, endpoint := range details.Data.Endpoints {
		if endpoint.Identifier == "locations" && strings.EqualFold(endpoint.Role, "RECEIVER") {
			endpointURL, err := url.ParseRequestURI(endpoint.URL)
			if err == nil && endpointURL.Scheme != "" && endpointURL.Host != "" {
				return nil
			}
		}
	}
	return fmt.Errorf("peer does not advertise an absolute Locations RECEIVER endpoint")
}

func getPeerJSON(request *http.Request, client *http.Client, endpoint, token string, dst any) error {
	req, err := http.NewRequestWithContext(request.Context(), http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", authorizationHeader(token))
	req.Header.Set("Accept", "application/json")
	if err := ocpi.EnsureMessageHeaders(req); err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("GET %s returned HTTP %d: %s", endpoint, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxDiscoveryBodySize)).Decode(dst); err != nil {
		return fmt.Errorf("decode %s response: %w", endpoint, err)
	}
	return nil
}

func (h *Handler) ownCredentials(token string) models.OCPICredentials {
	return models.OCPICredentials{
		Token: token,
		URL:   h.cpoBaseURL + models.OCPIProtocolVersionsPath,
		Roles: []models.OCPIRole{{
			Role: "CPO",
			BusinessDetails: models.OCPIPartyBusinessDetails{
				Name:    "Demo CPO India",
				Website: "https://example.com",
			},
			CountryCode: config.CountryCode,
			PartyID:     config.PartyID,
		}},
	}
}

func isConfigurationModulePath(path string) bool {
	return path == models.OCPIProtocolVersionsPath ||
		path == models.OCPIProtocolVersionPath ||
		path == credentialsRoute
}

func (h *Handler) writeSuccess(c *echo.Context, data any) error {
	return c.JSON(http.StatusOK, models.OCPIResponse{
		StatusCode: StatusSuccess,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Data:       data,
	})
}

func (h *Handler) writeFailure(c *echo.Context, httpStatus, ocpiStatus int, message string) error {
	if isConfigurationModulePath(c.Path()) && (httpStatus == http.StatusBadRequest || httpStatus == http.StatusUnauthorized) {
		c.Response().Header().Del(ocpi.RequestIDHeader)
		c.Response().Header().Del(ocpi.CorrelationIDHeader)
	}
	return c.JSON(httpStatus, models.OCPIResponse{
		StatusCode:    ocpiStatus,
		StatusMessage: message,
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
	})
}

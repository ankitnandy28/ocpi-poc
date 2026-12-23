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
	"github.com/labstack/echo/v5"
)

const (
	ocpiVersion          = "2.3.0"
	credentialsRoute     = "/ocpi/2.3.0/credentials"
	maxCredentialsBytes  = 1024 * 1024
	maxDiscoveryBodySize = 2 * 1024 * 1024
)

// Handler implements the CPO-side OCPI Credentials module.
type Handler struct {
	store          *TokenStore
	cpoBaseURL     string
	bootstrapToken string
	httpClient     *http.Client
}

func NewHandler(store *TokenStore, cpoBaseURL, bootstrapToken string) *Handler {
	if store == nil {
		store = NewTokenStore()
	}
	return &Handler{
		store:          store,
		cpoBaseURL:     strings.TrimRight(cpoBaseURL, "/"),
		bootstrapToken: bootstrapToken,
		httpClient:     &http.Client{Timeout: 10 * time.Second},
	}
}

// RegisterRoutes attaches Credentials methods to the CPO Echo application.
func (h *Handler) RegisterRoutes(e *echo.Echo) {
	e.GET(credentialsRoute, h.Get, h.AuthMiddleware)
	e.POST(credentialsRoute, h.Post, h.AuthMiddleware)
	e.PUT(credentialsRoute, h.Put, h.AuthMiddleware)
	e.DELETE(credentialsRoute, h.Delete, h.AuthMiddleware)
}

// AuthMiddleware accepts the bootstrap token during registration and the token
// issued by this CPO after registration.
func (h *Handler) AuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		got := c.Request().Header.Get("Authorization")
		if secureEqual(got, authorizationHeader(h.bootstrapToken)) {
			return next(c)
		}
		if issued := h.store.PeerToken(); issued != "" && secureEqual(got, authorizationHeader(issued)) {
			return next(c)
		}
		return h.writeFailure(c, http.StatusUnauthorized, StatusUnknownToken, "invalid or missing token")
	}
}

func authorizationHeader(raw string) string {
	return "Token " + base64.StdEncoding.EncodeToString([]byte(raw))
}

func secureEqual(a, b string) bool {
	return len(a) == len(b) && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// Get returns this CPO's Credentials object.
//
// @Summary      Get CPO credentials
// @Tags         credentials
// @Produce      json
// @Security     TokenAuth
// @Success      200 {object} models.OCPIResponse
// @Failure      401 {object} models.OCPIResponse
// @Router       /ocpi/2.3.0/credentials [get]
func (h *Handler) Get(c *echo.Context) error {
	return h.writeSuccess(c, h.ownCredentials(h.bootstrapToken))
}

// Post registers a new peer. A registered peer must use PUT for updates.
//
// @Summary      Register an OCPI peer
// @Tags         credentials
// @Accept       json
// @Produce      json
// @Security     TokenAuth
// @Param        credentials body models.OCPICredentials true "Peer credentials"
// @Success      200 {object} models.OCPICredentialsReply
// @Failure      400 {object} models.OCPIResponse
// @Failure      401 {object} models.OCPIResponse
// @Failure      405 {object} models.OCPIResponse "Peer is already registered; use PUT"
// @Failure      502 {object} models.OCPIResponse "Peer discovery failed"
// @Router       /ocpi/2.3.0/credentials [post]
func (h *Handler) Post(c *echo.Context) error {
	if h.store.IsRegistered() {
		return h.writeFailure(c, http.StatusMethodNotAllowed, StatusAlreadyRegistered, "already registered; use PUT to update credentials")
	}
	return h.register(c, false)
}

// Put updates an existing registration and issues a replacement token.
//
// @Summary      Update OCPI peer credentials
// @Tags         credentials
// @Accept       json
// @Produce      json
// @Security     TokenAuth
// @Param        credentials body models.OCPICredentials true "Peer credentials"
// @Success      200 {object} models.OCPICredentialsReply
// @Failure      400 {object} models.OCPIResponse
// @Failure      401 {object} models.OCPIResponse
// @Failure      405 {object} models.OCPIResponse "Peer is not registered; use POST"
// @Failure      502 {object} models.OCPIResponse "Peer discovery failed"
// @Router       /ocpi/2.3.0/credentials [put]
func (h *Handler) Put(c *echo.Context) error {
	if !h.store.IsRegistered() {
		return h.writeFailure(c, http.StatusMethodNotAllowed, StatusNotEnoughInfo, "not registered; use POST first")
	}
	return h.register(c, true)
}

// Delete removes the registered peer and its issued token.
//
// @Summary      Delete OCPI peer registration
// @Tags         credentials
// @Produce      json
// @Security     TokenAuth
// @Success      200 {object} models.OCPIResponse
// @Failure      401 {object} models.OCPIResponse
// @Router       /ocpi/2.3.0/credentials [delete]
func (h *Handler) Delete(c *echo.Context) error {
	peer := h.store.Peer()
	h.store.Clear()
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

	if err := validatePeerDiscovery(c.Request(), h.httpClient, peer); err != nil {
		return h.writeFailure(c, http.StatusBadGateway, StatusUnsupportedVersion, err.Error())
	}

	firstRole := peer.Roles[0]
	party := Party{CountryCode: firstRole.CountryCode, PartyID: firstRole.PartyID}
	issuedToken, err := h.store.GenerateAndRemember(peer, party)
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
		URL:   h.cpoBaseURL + "/ocpi/versions",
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

func (h *Handler) writeSuccess(c *echo.Context, data any) error {
	return c.JSON(http.StatusOK, models.OCPIResponse{
		StatusCode: StatusSuccess,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Data:       data,
	})
}

func (h *Handler) writeFailure(c *echo.Context, httpStatus, ocpiStatus int, message string) error {
	return c.JSON(httpStatus, models.OCPIResponse{
		StatusCode:    ocpiStatus,
		StatusMessage: message,
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
	})
}

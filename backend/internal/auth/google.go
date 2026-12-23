package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// TokenInfoVerifier validates Google ID tokens via Google's tokeninfo endpoint.
// Fails closed with ErrGoogleNotConfigured if GOOGLE_CLIENT_ID is empty.
type TokenInfoVerifier struct {
	clientID   string
	httpClient *http.Client
	endpoint   string
}

func NewTokenInfoVerifier(clientID string) *TokenInfoVerifier {
	return &TokenInfoVerifier{
		clientID:   strings.TrimSpace(clientID),
		httpClient: &http.Client{Timeout: 5 * time.Second},
		endpoint:   "https://oauth2.googleapis.com/tokeninfo",
	}
}

func (v *TokenInfoVerifier) VerifyIDToken(ctx context.Context, idToken string) (*GoogleIdentity, error) {
	if v.clientID == "" {
		return nil, ErrGoogleNotConfigured
	}
	token := strings.TrimSpace(idToken)
	if token == "" {
		return nil, ErrGoogleTokenInvalid
	}

	reqURL := v.endpoint + "?id_token=" + url.QueryEscape(token)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, ErrGoogleTokenInvalid
	}
	resp, err := v.httpClient.Do(req)
	if err != nil {
		return nil, ErrGoogleTokenInvalid
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, ErrGoogleTokenInvalid
	}

	var claims struct {
		Aud           string `json:"aud"`
		Iss           string `json:"iss"`
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified string `json:"email_verified"`
		Exp           string `json:"exp"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&claims); err != nil {
		return nil, ErrGoogleTokenInvalid
	}
	if claims.Aud != v.clientID || claims.Sub == "" {
		return nil, ErrGoogleTokenInvalid
	}
	if claims.Iss != "https://accounts.google.com" && claims.Iss != "accounts.google.com" {
		return nil, ErrGoogleTokenInvalid
	}
	if claims.EmailVerified != "true" {
		return nil, ErrGoogleTokenInvalid
	}
	expUnix, err := strconv.ParseInt(claims.Exp, 10, 64)
	if err != nil || time.Now().Unix() >= expUnix {
		return nil, ErrGoogleTokenInvalid
	}

	return &GoogleIdentity{
		Subject: claims.Sub,
		Email:   claims.Email,
	}, nil
}
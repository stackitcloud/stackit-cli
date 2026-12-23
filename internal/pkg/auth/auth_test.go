package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/spf13/viper"
	"github.com/stackitcloud/stackit-sdk-go/core/clients"
	sdkConfig "github.com/stackitcloud/stackit-sdk-go/core/config"
	"github.com/zalando/go-keyring"

	"github.com/stackitcloud/stackit-cli/internal/pkg/config"
	"github.com/stackitcloud/stackit-cli/internal/pkg/testparams"

	"github.com/stackitcloud/stackit-cli/internal/pkg/print"
)

const saKeyStrPattern = `{
	"active": true,
	"createdAt": "2023-03-23T18:26:20.335Z",
	"credentials": {
	  "aud": "https://stackit-service-account-prod.apps.01.cf.eu01.stackit.cloud",
	  "iss": "stackit@sa.stackit.cloud",
	  "kid": "%s",
	  "sub": "%s"
	},
	"id": "%s",
	"keyAlgorithm": "RSA_2048",
	"keyOrigin": "USER_PROVIDED",
	"keyType": "USER_MANAGED",
	"publicKey": "...",
	"validUntil": "2024-03-22T18:05:41Z"
}`

var (
	testSigningKey        = []byte("Test")
	testServiceAccountKey = fmt.Sprintf(saKeyStrPattern, uuid.New().String(), uuid.New().String(), uuid.New().String())
)

func generatePrivateKey() ([]byte, error) {
	// Generate a new RSA key pair with a size of 2048 bits
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}

	// Encode the private key in PEM format
	privKeyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privKey),
	}

	// Print the private and public keys
	return pem.EncodeToMemory(privKeyPEM), nil
}

func TestAuthenticationConfig(t *testing.T) {
	tests := []struct {
		description                   string
		flow                          AuthFlow
		sessionExpiresAt              time.Time
		accessTokenSet                bool
		refreshToken                  string
		saKey                         string
		privateKeySet                 bool
		tokenEndpoint                 string
		isValid                       bool
		expectedCustomAuthSet         bool
		expectedTokenSet              bool
		expectedReauthorizeUserCalled bool
	}{
		{
			description:      "base_service_account_token",
			flow:             AUTH_FLOW_SERVICE_ACCOUNT_TOKEN,
			sessionExpiresAt: time.Now().Add(time.Hour),
			accessTokenSet:   true,
			refreshToken:     "refresh_token",
			isValid:          true,
			expectedTokenSet: true,
		},
		{
			description:      "service_account_token_session_expired",
			flow:             AUTH_FLOW_SERVICE_ACCOUNT_TOKEN,
			sessionExpiresAt: time.Now().Add(-time.Hour),
			accessTokenSet:   true,
			refreshToken:     "refresh_token",
			isValid:          false,
		},
		{
			description:           "base_service_account_key",
			flow:                  AUTH_FLOW_SERVICE_ACCOUNT_KEY,
			sessionExpiresAt:      time.Now().Add(time.Hour),
			accessTokenSet:        true,
			refreshToken:          "refresh_token",
			saKey:                 testServiceAccountKey,
			privateKeySet:         true,
			tokenEndpoint:         "token_url",
			isValid:               true,
			expectedCustomAuthSet: true,
		},
		{
			description:      "service_account_key_session_expired",
			flow:             AUTH_FLOW_SERVICE_ACCOUNT_KEY,
			sessionExpiresAt: time.Now().Add(-time.Hour),
			accessTokenSet:   true,
			refreshToken:     "refresh_token",
			saKey:            testServiceAccountKey,
			privateKeySet:    true,
			tokenEndpoint:    "token_url",
			isValid:          false,
		},
		{
			description:      "base_user_token",
			flow:             AUTH_FLOW_USER_TOKEN,
			sessionExpiresAt: time.Now().Add(time.Hour),
			accessTokenSet:   true,
			refreshToken:     "refresh_token",
			isValid:          true,
		},
		{
			description:                   "user_token_session_expired",
			flow:                          AUTH_FLOW_USER_TOKEN,
			sessionExpiresAt:              time.Now().Add(-time.Hour),
			accessTokenSet:                true,
			refreshToken:                  "refresh_token",
			isValid:                       true,
			expectedReauthorizeUserCalled: true,
		},
		{
			description: "unsupported_flow",
			flow:        "test_flow",
			isValid:     false,
		},
		{
			description:    "unset_access_token",
			accessTokenSet: false,
			isValid:        false,
		},
		{
			description: "unset_flow",
			flow:        "",
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			t.Setenv(EnvUseOIDC, "") // ensure OIDC mode is off for these tests
			keyring.MockInit()

			timestamp := time.Now().Add(24 * time.Hour)
			authFields := make(map[authFieldKey]string)

			var (
				accessToken string
				err         error
			)
			if tt.accessTokenSet {
				accessTokenJWT := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
					ExpiresAt: jwt.NewNumericDate(timestamp)})

				accessToken, err = accessTokenJWT.SignedString(testSigningKey)
				if err != nil {
					t.Fatalf("Get test access token as string: %s", err)
				}
			}

			if tt.privateKeySet {
				privateKey, err := generatePrivateKey()
				if err != nil {
					t.Fatalf("Generate private key: %s", err)
				}

				authFields[PRIVATE_KEY] = string(privateKey)
			}

			authFields[SESSION_EXPIRES_AT_UNIX] = strconv.FormatInt(tt.sessionExpiresAt.Unix(), 10)
			authFields[ACCESS_TOKEN] = accessToken
			authFields[REFRESH_TOKEN] = tt.refreshToken
			authFields[SERVICE_ACCOUNT_KEY] = tt.saKey
			authFields[TOKEN_CUSTOM_ENDPOINT] = tt.tokenEndpoint

			err = SetAuthFlow(tt.flow)
			if err != nil {
				t.Fatalf("Failed to set auth flow: %s", err)
			}

			err = SetAuthFieldMap(authFields)
			if err != nil {
				t.Fatalf("Failed to set in auth storage: %v", err)
			}

			reauthorizeUserCalled := false
			reauthenticateUser := func(_ *print.Printer, _ UserAuthConfig) error {
				if reauthorizeUserCalled {
					t.Errorf("user reauthorized more than once")
				}

				reauthorizeUserCalled = true

				return nil
			}

			params := testparams.NewTestParams()

			authCfgOption, err := AuthenticationConfig(params.Printer, reauthenticateUser)

			if !tt.isValid {
				if err == nil {
					t.Fatalf("Expected error but no error was returned")
				}
			} else {
				if err != nil {
					t.Fatalf("Expected no error but error was returned: %v", err)
				}

				if reauthorizeUserCalled && !tt.expectedReauthorizeUserCalled {
					t.Errorf("Unexpected user reauthentication")
				} else if !reauthorizeUserCalled && tt.expectedReauthorizeUserCalled {
					t.Errorf("User wasn't reauthenticated when it should've been")
				}

				baseCfg := &sdkConfig.Configuration{}

				err := authCfgOption(baseCfg)
				if err != nil {
					t.Fatalf("Applying returned auth config option: %v", err)
				}

				if tt.expectedCustomAuthSet && baseCfg.CustomAuth == nil {
					t.Fatalf("The returned auth configuration option should set the CustomAuth field but it is nil")
				}

				if tt.expectedTokenSet && baseCfg.Token == "" {
					t.Fatalf("The returned auth configuration option should set the Token field but it is empty")
				}
			}
		})
	}
}

func TestInitKeyFlow(t *testing.T) {
	tests := []struct {
		description   string
		saKey         string
		privateKeySet bool
		isValid       bool
	}{
		{
			description:   "base",
			saKey:         testServiceAccountKey,
			privateKeySet: true,
			isValid:       true,
		},
		{
			description:   "invalid_service_account_key",
			saKey:         "",
			privateKeySet: true,
			isValid:       false,
		},
		{
			description:   "no_private_key_set",
			saKey:         testServiceAccountKey,
			privateKeySet: false,
			isValid:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			keyring.MockInit()

			timestamp := time.Now().Add(24 * time.Hour)
			authFields := make(map[authFieldKey]string)

			var (
				accessToken string
				err         error
			)

			accessTokenJWT := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(timestamp)})

			accessToken, err = accessTokenJWT.SignedString(testSigningKey)
			if err != nil {
				t.Fatalf("Get test access token as string: %s", err)
			}

			if tt.privateKeySet {
				privateKey, err := generatePrivateKey()
				if err != nil {
					t.Fatalf("Generate private key: %s", err)
				}

				authFields[PRIVATE_KEY] = string(privateKey)
			}

			authFields[ACCESS_TOKEN] = accessToken
			authFields[SERVICE_ACCOUNT_KEY] = tt.saKey

			// Mock server to avoid HTTP calls
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)

				resp := clients.TokenResponseBody{
					AccessToken: accessToken,
					ExpiresIn:   3600,
					TokenType:   "Bearer",
				}

				jsonResp, err := json.Marshal(resp) //nolint:gosec // not a real access token, just a testcase
				if err != nil {
					t.Fatalf("Failed to marshal json: %v", err)
				}

				_, err = w.Write(jsonResp)
				if err != nil {
					t.Fatalf("Failed to write response: %v", err)
				}
			}))
			defer server.Close()

			authFields[TOKEN_CUSTOM_ENDPOINT] = server.URL

			err = SetAuthFieldMap(authFields)
			if err != nil {
				t.Fatalf("Failed to set in auth storage: %v", err)
			}

			keyFlowWithStorage, err := initKeyFlowWithStorage()
			if err != nil {
				if !tt.isValid {
					return
				}

				t.Fatalf("Expected no error but error was returned: %v", err)
			}

			getAccessToken, err := keyFlowWithStorage.keyFlow.GetAccessToken()
			if !tt.isValid {
				if err == nil {
					t.Fatalf("Expected error but no error was returned")
				}
			} else {
				if err != nil {
					t.Fatalf("Expected no error but error was returned: %v", err)
				}

				if !cmp.Equal(accessToken, getAccessToken) {
					t.Errorf("The returned result is wrong. Expected %+v, got %+v", accessToken, getAccessToken)
				}
			}
		})
	}
}

func TestGetAccessToken_EnvVar(t *testing.T) {
	const (
		envValue    = "token-from-env"
		storedValue = "stored-token"
	)

	tests := []struct {
		description   string
		envToken      string
		storedToken   string
		expectedToken string
		isValid       bool
	}{
		{
			description:   "env var set and no stored token",
			envToken:      envValue,
			expectedToken: envValue,
			isValid:       true,
		},
		{
			description:   "env var set and stored token present",
			envToken:      envValue,
			storedToken:   storedValue,
			expectedToken: envValue,
			isValid:       true,
		},
		{
			description:   "env var not set and stored token present",
			storedToken:   storedValue,
			expectedToken: storedValue,
			isValid:       true,
		},
		{
			description: "env var not set and no stored token",
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			keyring.MockInit()

			if tt.envToken != "" {
				t.Setenv(envAccessTokenName, tt.envToken)
			}

			if tt.storedToken != "" {
				if err := SetAuthField(ACCESS_TOKEN, tt.storedToken); err != nil {
					t.Fatalf("Failed to set stored token: %v", err)
				}

				if err := SetAuthFlow(AUTH_FLOW_SERVICE_ACCOUNT_TOKEN); err != nil {
					t.Fatalf("Failed to set auth flow: %v", err)
				}
			}

			got, err := GetAccessToken()
			if err != nil {
				if !tt.isValid {
					return
				}

				t.Fatalf("unexpected error: %v", err)
			}

			if tt.expectedToken != got {
				t.Errorf("expected token %q, got %q", tt.expectedToken, got)
			}
		})
	}
}

func TestUserSessionExpired(t *testing.T) {
	const emptyExpiresAt = "<empty>"

	tests := []struct {
		description string
		envToken    string
		useOIDC     string
		expiresAt   string
		expected    bool
		isValid     bool
	}{
		{
			description: "stored session not expired",
			expiresAt:   strconv.FormatInt(time.Now().Add(time.Hour).Unix(), 10),
			isValid:     true,
		},
		{
			description: "stored session expired",
			expiresAt:   strconv.FormatInt(time.Now().Add(-time.Hour).Unix(), 10),
			expected:    true,
			isValid:     true,
		},
		{
			description: "stored session invalid",
			expiresAt:   "not-a-number",
		},
		{
			description: "no stored session",
		},
		{
			description: "empty stored session expiration",
			expiresAt:   emptyExpiresAt,
			isValid:     true,
		},
		{
			description: "access token from env ignores expired session",
			envToken:    "token",
			expiresAt:   strconv.FormatInt(time.Now().Add(-time.Hour).Unix(), 10),
			isValid:     true,
		},
		{
			description: "oidc ignores invalid session",
			useOIDC:     "1",
			expiresAt:   "not-a-number",
			isValid:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			keyring.MockInit()
			t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // avoid reading the real auth storage file
			t.Setenv(envAccessTokenName, tt.envToken)
			t.Setenv(EnvUseOIDC, tt.useOIDC)

			if tt.expiresAt != "" {
				expiresAt := tt.expiresAt
				if expiresAt == emptyExpiresAt {
					expiresAt = ""
				}

				if err := SetAuthField(SESSION_EXPIRES_AT_UNIX, expiresAt); err != nil {
					t.Fatalf("Failed to set session expiration: %v", err)
				}
			}

			got, err := UserSessionExpired()
			if err != nil {
				if !tt.isValid {
					return
				}

				t.Fatalf("unexpected error: %v", err)
			}

			if !tt.isValid {
				t.Fatalf("expected error, got none")
			}

			if got != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, got)
			}
		})
	}
}

func TestGetValidAccessToken_Env(t *testing.T) {
	t.Run("access token from env", func(t *testing.T) {
		keyring.MockInit()
		t.Setenv(EnvUseOIDC, "")
		t.Setenv(envAccessTokenName, "env-token")

		got, err := GetValidAccessToken(testparams.NewTestParams().Printer)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got != "env-token" {
			t.Errorf("expected %q, got %q", "env-token", got)
		}
	})

	t.Run("oidc without service account email", func(t *testing.T) {
		keyring.MockInit()
		t.Setenv(envAccessTokenName, "")
		t.Setenv(EnvUseOIDC, "1")
		t.Setenv(EnvServiceAccountEmail, "")

		if _, err := GetValidAccessToken(testparams.NewTestParams().Printer); err == nil {
			t.Fatalf("expected error, got none")
		}
	})

	t.Run("oidc", func(t *testing.T) {
		keyring.MockInit()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "wif-token",
				"token_type":   "Bearer",
				"expires_in":   3600,
			})
		}))
		defer server.Close()

		viper.Set(config.TokenCustomEndpointKey, server.URL)
		defer viper.Set(config.TokenCustomEndpointKey, "")

		t.Setenv(envAccessTokenName, "")
		t.Setenv(EnvUseOIDC, "1")
		t.Setenv(EnvServiceAccountEmail, "sa@sa.stackit.cloud")
		t.Setenv(EnvServiceAccountFederatedToken, "federated-token")

		got, err := GetValidAccessToken(testparams.NewTestParams().Printer)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if got != "wif-token" {
			t.Errorf("expected %q, got %q", "wif-token", got)
		}
	})
}

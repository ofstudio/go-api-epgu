package aas

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ofstudio/go-api-epgu/utils"
)

const (
	testSignature = "this is a test signature"
	testCertHash  = "test_hash"
)

type suiteTestClient struct {
	suite.Suite
}

type spySigner struct {
	signature string
	certHash  string
	data      []string
}

func newTestSigner(signature, certHash string) *spySigner {
	return &spySigner{signature: signature, certHash: certHash}
}

func newSpySigner() *spySigner {
	return &spySigner{signature: testSignature, certHash: testCertHash}
}

func (s *spySigner) Sign(data []byte) ([]byte, error) {
	if s.signature == "" {
		return nil, errors.New("test")
	}
	s.data = append(s.data, string(data))
	return []byte(s.signature), nil
}

func (s *spySigner) CertHash() string {
	return s.certHash
}

func TestClient(t *testing.T) {
	suite.Run(t, new(suiteTestClient))
}

func (suite *suiteTestClient) TearDownSubTest() {
	guid = utils.GUID
}

func testPermissions() Permissions {
	return Permissions{
		{
			ResponsibleObject: "test",
			Sysname:           "test",
			Expire:            1,
			Actions:           []PermissionAction{{Sysname: "test"}},
			Purposes:          []PermissionPurpose{{Sysname: "test"}},
			Scopes:            []PermissionScope{{Sysname: "test"}},
		},
	}
}

func (suite *suiteTestClient) TestAuthURI() {
	suite.Run("success", func() {
		guid = func() (string, error) {
			return "test-state", nil
		}

		permissions := testPermissions()
		client := NewClient("", "test-client", newTestSigner(testSignature, testCertHash))
		uriStr, state, err := client.AuthURI("test-scope", "test-redirect", permissions)
		suite.NoError(err)
		u, err := url.Parse(uriStr)
		suite.NoError(err)

		q := u.Query()
		suite.Equal("test-state", state)
		suite.Equal(UserEndpoint, u.Path)
		suite.Equal("test-client", q.Get("client_id"))
		suite.Equal("test-scope", q.Get("scope"))
		suite.Equal("test-state", q.Get("state"))
		suite.Equal("test-redirect", q.Get("redirect_uri"))
		suite.Equal("code", q.Get("response_type"))
		suite.Equal(permissions.Base64String(), q.Get("permissions"))
		suite.Equal(testCertHash, q.Get("client_certificate_hash"))
		suite.Regexp(`^\d{4}.\d{2}.\d{2} \d{2}:\d{2}:\d{2} [\+-]\d{4}$`, q.Get("timestamp"))

		sign, err := base64.URLEncoding.DecodeString(q.Get("client_secret"))
		suite.NoError(err)
		suite.Equal(testSignature, string(sign))
		suite.Equal("online", q.Get("access_type"))
	})

	suite.Run("error guid", func() {
		client := NewClient("", "test-client", newTestSigner(testSignature, testCertHash))
		guid = func() (string, error) {
			return "", ErrGUID
		}
		uriStr, state, err := client.AuthURI("test-scope", "test-redirect", Permissions{})
		suite.ErrorIs(err, ErrAuthURI)
		suite.ErrorIs(err, ErrGUID)
		suite.Empty(uriStr)
		suite.Empty(state)
	})

	suite.Run("error sign", func() {
		client := NewClient("", "test", newTestSigner("", ""))
		uriStr, state, err := client.AuthURI("openid", "test", Permissions{})
		suite.ErrorIs(err, ErrAuthURI)
		suite.ErrorIs(err, ErrSign)
		suite.Empty(uriStr)
		suite.Empty(state)
	})

	suite.Run("error signer is nil", func() {
		client := NewClient("", "test", nil)
		uriStr, state, err := client.AuthURI("openid", "test", Permissions{})
		suite.ErrorIs(err, ErrAuthURI)
		suite.ErrorIs(err, ErrSign)
		suite.Empty(uriStr)
		suite.Empty(state)
	})
}

func (suite *suiteTestClient) TestAuthURIPKCS7() {
	suite.Run("success", func() {
		guid = func() (string, error) {
			return "test-state", nil
		}

		permissions := testPermissions()
		client := NewClient("", "test-client", newTestSigner(testSignature, testCertHash))
		uriStr, state, err := client.AuthURIPKCS7("test-scope", "test-redirect", permissions)
		suite.NoError(err)
		u, err := url.Parse(uriStr)
		suite.NoError(err)

		q := u.Query()
		suite.Equal("test-state", state)
		suite.Equal(UserEndpointPKCS7, u.Path)
		suite.Equal("test-client", q.Get("client_id"))
		suite.Equal("test-scope", q.Get("scope"))
		suite.Equal("test-state", q.Get("state"))
		suite.Equal("test-redirect", q.Get("redirect_uri"))
		suite.Equal("code", q.Get("response_type"))
		suite.Equal(permissions.Base64String(), q.Get("permissions"))
		suite.Empty(q.Get("client_certificate_hash"))
		suite.Regexp(`^\d{4}.\d{2}.\d{2} \d{2}:\d{2}:\d{2} [\+-]\d{4}$`, q.Get("timestamp"))

		sign, err := base64.URLEncoding.DecodeString(q.Get("client_secret"))
		suite.NoError(err)
		suite.Equal(testSignature, string(sign))
		suite.Equal("online", q.Get("access_type"))
	})

	suite.Run("error guid", func() {
		client := NewClient("", "test-client", newTestSigner(testSignature, testCertHash))
		guid = func() (string, error) {
			return "", ErrGUID
		}
		uriStr, state, err := client.AuthURIPKCS7("test-scope", "test-redirect", Permissions{})
		suite.ErrorIs(err, ErrAuthURI)
		suite.ErrorIs(err, ErrGUID)
		suite.Empty(uriStr)
		suite.Empty(state)
	})

	suite.Run("error sign", func() {
		client := NewClient("", "test", newTestSigner("", ""))
		uriStr, state, err := client.AuthURIPKCS7("openid", "test", Permissions{})
		suite.ErrorIs(err, ErrAuthURI)
		suite.ErrorIs(err, ErrSign)
		suite.Empty(uriStr)
		suite.Empty(state)
	})

	suite.Run("error signer is nil", func() {
		client := NewClient("", "test", nil)
		uriStr, state, err := client.AuthURIPKCS7("openid", "test", Permissions{})
		suite.ErrorIs(err, ErrAuthURI)
		suite.ErrorIs(err, ErrSign)
		suite.Empty(uriStr)
		suite.Empty(state)
	})
}

func (suite *suiteTestClient) TestParseCallback() {
	suite.Run("success", func() {
		client := NewClient("", "test", newTestSigner(testSignature, testCertHash))
		code, state, err := client.ParseCallback(url.Values{
			"code":  []string{"test-code"},
			"state": []string{"test-state"},
		}, "test-state")
		suite.NoError(err)
		suite.Equal("test-code", code)
		suite.Equal("test-state", state)
	})

	suite.Run("error state mismatch", func() {
		client := NewClient("", "test", newTestSigner(testSignature, testCertHash))
		code, state, err := client.ParseCallback(url.Values{
			"code":  []string{"test-code"},
			"state": []string{"actual-state"},
		}, "expected-state")
		suite.ErrorIs(err, ErrParseCallback)
		suite.ErrorIs(err, ErrStateMismatch)
		suite.Empty(code)
		suite.Equal("actual-state", state)
	})

	suite.Run("error no state", func() {
		client := NewClient("", "test", newTestSigner(testSignature, testCertHash))
		code, state, err := client.ParseCallback(url.Values{
			"code": []string{"ESIA-007014: The request doesn't contain..."},
		})
		suite.ErrorIs(err, ErrParseCallback)
		suite.ErrorIs(err, ErrNoState)
		suite.Equal("ошибка обратного вызова: отсутствует поле state", err.Error())
		suite.Empty(code)
		suite.Empty(state)
	})

	suite.Run("error ESIA", func() {
		client := NewClient("", "test", newTestSigner(testSignature, testCertHash))
		code, state, err := client.ParseCallback(url.Values{
			"state":             []string{"test"},
			"error":             []string{"invalid_request"},
			"error_description": []string{"ESIA-007014: The request doesn't contain..."},
		})
		suite.ErrorIs(err, ErrParseCallback)
		suite.ErrorIs(err, ErrESIA_007014)
		suite.Equal(
			"ошибка обратного вызова: ESIA-007014: Запрос не содержит обязательного параметра [error='invalid_request', error_description='ESIA-007014: The request doesn't contain...', state='test']",
			err.Error(),
		)
		suite.Empty(code)
		suite.Equal("test", state)
	})

	suite.Run("error ESIA unknown", func() {
		client := NewClient("", "test", newTestSigner(testSignature, testCertHash))
		code, state, err := client.ParseCallback(url.Values{
			"state":             []string{"test"},
			"error":             []string{"invalid_request"},
			"error_description": []string{"ESIA-999999: The request doesn't contain..."},
		})

		suite.ErrorIs(err, ErrParseCallback)
		suite.ErrorIs(err, ErrESIA_unknown)
		suite.Equal(
			"ошибка обратного вызова: неизвестная ошибка ЕСИА [error='invalid_request', error_description='ESIA-999999: The request doesn't contain...', state='test']",
			err.Error(),
		)
		suite.Empty(code)
		suite.Equal("test", state)
	})
}

func (suite *suiteTestClient) TestSignedData() {
	permissions := testPermissions()

	suite.Run("AuthURI", func() {
		guid = func() (string, error) {
			return "test-state", nil
		}
		signer := newSpySigner()
		client := NewClient("", "test-client", signer)

		uriStr, state, err := client.AuthURI("test-scope", "test-redirect", permissions)
		suite.NoError(err)
		u, err := url.Parse(uriStr)
		suite.NoError(err)
		timestamp := u.Query().Get("timestamp")

		suite.Equal("test-state", state)
		suite.Equal([]string{"test-client" + "test-scope" + timestamp + "test-state" + "test-redirect"}, signer.data)
	})

	suite.Run("AuthURIPKCS7", func() {
		guid = func() (string, error) {
			return "test-state", nil
		}
		signer := newSpySigner()
		client := NewClient("", "test-client", signer)

		uriStr, state, err := client.AuthURIPKCS7("test-scope", "test-redirect", permissions)
		suite.NoError(err)
		u, err := url.Parse(uriStr)
		suite.NoError(err)
		timestamp := u.Query().Get("timestamp")

		suite.Equal("test-state", state)
		suite.Equal([]string{"test-scope" + timestamp + "test-client" + "test-state"}, signer.data)
	})

	suite.Run("TokenExchange", func() {
		var timestamp string
		var state string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			timestamp = r.FormValue("timestamp")
			state = r.FormValue("state")
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"access_token":"test","id_token":"test","state":"` + state + `","token_type":"Bearer","expires_in":0}`))
		}))
		defer server.Close()

		signer := newSpySigner()
		client := NewClient(server.URL, "test-client", signer)
		_, err := client.TokenExchange(context.Background(), "test-code", "test-scope", "test-redirect")
		suite.NoError(err)

		suite.Equal([]string{"test-client" + "test-scope" + timestamp + state + "test-redirect" + "test-code"}, signer.data)
	})

	suite.Run("TokenExchangePKCS7", func() {
		var timestamp string
		var state string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			timestamp = r.FormValue("timestamp")
			state = r.FormValue("state")
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"access_token":"test","id_token":"test","state":"` + state + `","token_type":"Bearer","expires_in":0}`))
		}))
		defer server.Close()

		signer := newSpySigner()
		client := NewClient(server.URL, "test-client", signer)
		_, err := client.TokenExchangePKCS7(context.Background(), "test-code", "test-scope", "test-redirect")
		suite.NoError(err)

		suite.Equal([]string{"test-scope" + timestamp + "test-client" + state}, signer.data)
	})

	suite.Run("TokenUpdate", func() {
		var timestamp string
		var state string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			timestamp = r.FormValue("timestamp")
			state = r.FormValue("state")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"access_token":"test","id_token":"test","state":"` + state + `","token_type":"Bearer","expires_in":0}`))
		}))
		defer server.Close()

		signer := newSpySigner()
		client := NewClient(server.URL, "test-client", signer)
		_, err := client.TokenUpdate(context.Background(), "test-oid", "test-redirect")
		suite.NoError(err)

		suite.Equal([]string{"test-client" + "prm_chg?oid=test-oid" + timestamp + state + "test-redirect"}, signer.data)
	})

	suite.Run("TokenUpdatePKCS7", func() {
		var timestamp string
		var state string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			timestamp = r.FormValue("timestamp")
			state = r.FormValue("state")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"access_token":"test","id_token":"test","state":"` + state + `","token_type":"Bearer","expires_in":0}`))
		}))
		defer server.Close()

		signer := newSpySigner()
		client := NewClient(server.URL, "test-client", signer)
		_, err := client.TokenUpdatePKCS7(context.Background(), "test-oid", "test-redirect")
		suite.NoError(err)

		suite.Equal([]string{"prm_chg?oid=test-oid" + timestamp + "test-client" + state}, signer.data)
	})
}

func (suite *suiteTestClient) TestTokenExchange() {
	suite.Run("success", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			suite.Equal(http.MethodPost, r.Method)
			suite.Equal("/aas/oauth2/v3/te", r.URL.Path)
			suite.Equal("application/x-www-form-urlencoded", r.Header.Get("Content-Type"))
			suite.Equal("test", r.FormValue("client_id"))
			suite.Equal(base64.URLEncoding.EncodeToString([]byte(testSignature)), r.FormValue("client_secret"))
			suite.Equal("test-code", r.FormValue("code"))
			suite.Equal("test-scope", r.FormValue("scope"))
			suite.Equal(testCertHash, r.FormValue("client_certificate_hash"))
			suite.Equal("test-uri", r.FormValue("redirect_uri"))
			suite.Equal("authorization_code", r.FormValue("grant_type"))
			suite.Equal("Bearer", r.FormValue("token_type"))
			suite.Regexp(`^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`, r.FormValue("state")) // guid
			suite.Regexp(`^\d{4}.\d{2}.\d{2} \d{2}:\d{2}:\d{2} [\+-]\d{4}$`, r.FormValue("timestamp"))                 // timestamp

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"access_token":"test","id_token":"test","state":"` + r.FormValue("state") + `","token_type":"Bearer","expires_in":0}`))
		}))
		defer server.Close()

		client := NewClient(server.URL, "test", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenExchange(context.Background(), "test-code", "test-scope", "test-uri")
		suite.NoError(err)
		suite.Require().NotNil(token)
		suite.Equal("test", token.AccessToken)
	})

	suite.Run("error 500 unexpected content type", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("test"))
		}))
		defer server.Close()

		client := NewClient(server.URL, "test", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenExchange(context.Background(), "test", "test", "test")
		suite.ErrorIs(err, ErrTokenExchange)
		suite.ErrorIs(err, ErrUnexpectedContentType)
		suite.Equal(
			"ошибка запроса токена: HTTP 500 Internal Server Error: неожиданный тип содержимого: 'text/html'",
			err.Error(),
		)
		suite.Nil(token)
	})

	suite.Run("error 400 ESIA-007004", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"access_denied","error_description":"ESIA-007004: Владелец ресурса или сервис авторизации отклонил запрос","state":"test"}`))
		}))
		defer server.Close()

		client := NewClient(server.URL, "test", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenExchange(context.Background(), "test", "test", "test")
		suite.ErrorIs(err, ErrTokenExchange)
		suite.ErrorIs(err, ErrESIA_007004)
		suite.Equal(
			"ошибка запроса токена: HTTP 400 Bad Request: ESIA-007004: Владелец ресурса или сервис авторизации отклонил запрос [error='access_denied', error_description='ESIA-007004: Владелец ресурса или сервис авторизации отклонил запрос', state='test']",
			err.Error(),
		)
		suite.Nil(token)
	})

	suite.Run("error 200 malformed json", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("not a json"))
		}))
		defer server.Close()

		client := NewClient(server.URL, "test", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenExchange(context.Background(), "test", "test", "test")
		suite.ErrorIs(err, ErrTokenExchange)
		suite.ErrorIs(err, ErrJSONUnmarshal)
		suite.Equal(
			"ошибка запроса токена: ошибка чтения JSON: invalid character 'o' in literal null (expecting 'u')",
			err.Error(),
		)
		suite.Nil(token)
	})

	suite.Run("error state mismatch", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"access_token":"test","id_token":"test","state":"wrong-state","token_type":"Bearer","expires_in":0}`))
		}))
		defer server.Close()

		client := NewClient(server.URL, "test", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenExchange(context.Background(), "test", "test", "test")
		suite.ErrorIs(err, ErrTokenExchange)
		suite.ErrorIs(err, ErrStateMismatch)
		suite.Nil(token)
	})

	suite.Run("error 400 malformed json", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte("not a json"))
		}))
		defer server.Close()

		client := NewClient(server.URL, "test", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenExchange(context.Background(), "test", "test", "test")
		suite.ErrorIs(err, ErrTokenExchange)
		suite.ErrorIs(err, ErrJSONUnmarshal)
		suite.Equal(
			"ошибка запроса токена: HTTP 400 Bad Request: ошибка чтения JSON: invalid character 'o' in literal null (expecting 'u')",
			err.Error(),
		)
		suite.Nil(token)
	})

	suite.Run("error guid", func() {
		guid = func() (string, error) {
			return "", errors.New("test")
		}

		client := NewClient("", "test", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenExchange(context.Background(), "test", "test", "test")
		suite.ErrorIs(err, ErrTokenExchange)
		suite.ErrorIs(err, ErrGUID)
		suite.Nil(token)
	})

	suite.Run("error request call", func() {
		client := NewClient("", "test", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenExchange(context.Background(), "test", "test", "test")
		suite.ErrorIs(err, ErrTokenExchange)
		suite.ErrorIs(err, ErrRequest)
		suite.Nil(token)
	})

	suite.Run("error sign", func() {
		client := NewClient("", "test", newTestSigner("", ""))
		token, err := client.TokenExchange(context.Background(), "test", "test", "test")
		suite.ErrorIs(err, ErrTokenExchange)
		suite.ErrorIs(err, ErrSign)
		suite.Nil(token)
	})

	suite.Run("error signer is nil", func() {
		client := NewClient("", "test", nil)
		token, err := client.TokenExchange(context.Background(), "test", "test", "test")
		suite.ErrorIs(err, ErrTokenExchange)
		suite.ErrorIs(err, ErrSign)
		suite.Nil(token)
	})
}

func (suite *suiteTestClient) TestTokenContextCanceled() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	suite.Run("TokenExchange", func() {
		client := NewClient("http://127.0.0.1", "test", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenExchange(ctx, "test", "test", "test")
		suite.ErrorIs(err, ErrTokenExchange)
		suite.ErrorIs(err, ErrRequest)
		suite.ErrorIs(err, context.Canceled)
		suite.Nil(token)
	})

	suite.Run("TokenExchangePKCS7", func() {
		client := NewClient("http://127.0.0.1", "test", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenExchangePKCS7(ctx, "test", "test", "test")
		suite.ErrorIs(err, ErrTokenExchange)
		suite.ErrorIs(err, ErrRequest)
		suite.ErrorIs(err, context.Canceled)
		suite.Nil(token)
	})

	suite.Run("TokenUpdate", func() {
		client := NewClient("http://127.0.0.1", "test", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenUpdate(ctx, "test", "test")
		suite.ErrorIs(err, ErrTokenUpdate)
		suite.ErrorIs(err, ErrRequest)
		suite.ErrorIs(err, context.Canceled)
		suite.Nil(token)
	})

	suite.Run("TokenUpdatePKCS7", func() {
		client := NewClient("http://127.0.0.1", "test", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenUpdatePKCS7(ctx, "test", "test")
		suite.ErrorIs(err, ErrTokenUpdate)
		suite.ErrorIs(err, ErrRequest)
		suite.ErrorIs(err, context.Canceled)
		suite.Nil(token)
	})
}

func (suite *suiteTestClient) TestTokenExchangePKCS7() {
	suite.Run("success", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			suite.Equal(http.MethodPost, r.Method)
			suite.Equal("/aas/oauth2/te", r.URL.Path)
			suite.Equal("application/x-www-form-urlencoded", r.Header.Get("Content-Type"))
			suite.Equal("test", r.FormValue("client_id"))
			suite.Equal(base64.URLEncoding.EncodeToString([]byte(testSignature)), r.FormValue("client_secret"))
			suite.Equal("test-code", r.FormValue("code"))
			suite.Equal("test-scope", r.FormValue("scope"))
			suite.Equal(testCertHash, r.FormValue("client_certificate_hash"))
			suite.Equal("test-uri", r.FormValue("redirect_uri"))
			suite.Equal("authorization_code", r.FormValue("grant_type"))
			suite.Equal("Bearer", r.FormValue("token_type"))
			suite.Regexp(`^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`, r.FormValue("state")) // guid
			suite.Regexp(`^\d{4}.\d{2}.\d{2} \d{2}:\d{2}:\d{2} [\+-]\d{4}$`, r.FormValue("timestamp"))                 // timestamp

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"access_token":"test","id_token":"test","state":"` + r.FormValue("state") + `","token_type":"Bearer","expires_in":0}`))
		}))
		defer server.Close()

		client := NewClient(server.URL, "test", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenExchangePKCS7(context.Background(), "test-code", "test-scope", "test-uri")
		suite.NoError(err)
		suite.Require().NotNil(token)
		suite.Equal("test", token.AccessToken)
	})

	suite.Run("error guid", func() {
		guid = func() (string, error) {
			return "", errors.New("test")
		}

		client := NewClient("", "test", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenExchangePKCS7(context.Background(), "test", "test", "test")
		suite.ErrorIs(err, ErrTokenExchange)
		suite.ErrorIs(err, ErrGUID)
		suite.Nil(token)
	})

	suite.Run("error sign", func() {
		client := NewClient("", "test", newTestSigner("", ""))
		token, err := client.TokenExchangePKCS7(context.Background(), "test", "test", "test")
		suite.ErrorIs(err, ErrTokenExchange)
		suite.ErrorIs(err, ErrSign)
		suite.Nil(token)
	})

	suite.Run("error state mismatch", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"access_token":"test","id_token":"test","state":"wrong-state","token_type":"Bearer","expires_in":0}`))
		}))
		defer server.Close()

		client := NewClient(server.URL, "test", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenExchangePKCS7(context.Background(), "test", "test", "test")
		suite.ErrorIs(err, ErrTokenExchange)
		suite.ErrorIs(err, ErrStateMismatch)
		suite.Nil(token)
	})
}

func (suite *suiteTestClient) TestTokenUpdate() {

	suite.Run("success", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			suite.Equal(http.MethodPost, r.Method)
			suite.Equal("/aas/oauth2/v3/te", r.URL.Path)
			suite.Equal("application/x-www-form-urlencoded", r.Header.Get("Content-Type"))
			suite.Equal("test-client", r.FormValue("client_id"))
			suite.Equal(base64.URLEncoding.EncodeToString([]byte(testSignature)), r.FormValue("client_secret"))
			suite.Equal("prm_chg?oid=test-oid", r.FormValue("scope"))
			suite.Equal(testCertHash, r.FormValue("client_certificate_hash"))
			suite.Equal("test-redirect", r.FormValue("redirect_uri"))
			suite.Equal("client_credentials", r.FormValue("grant_type"))
			suite.Equal("Bearer", r.FormValue("token_type"))
			suite.Regexp(`^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`, r.FormValue("state")) // guid
			suite.Regexp(`^\d{4}.\d{2}.\d{2} \d{2}:\d{2}:\d{2} [\+-]\d{4}$`, r.FormValue("timestamp"))                 // timestamp

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"access_token":"test","id_token":"test","state":"` + r.FormValue("state") + `","token_type":"Bearer","expires_in":0}`))
		}))
		defer server.Close()

		client := NewClient(server.URL, "test-client", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenUpdate(context.Background(), "test-oid", "test-redirect")
		suite.NoError(err)
		suite.Require().NotNil(token)
		suite.Equal("test", token.AccessToken)
	})

	suite.Run("error 500 unexpected content type", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("test"))
		}))
		defer server.Close()

		client := NewClient(server.URL, "test", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenUpdate(context.Background(), "test", "test")
		suite.ErrorIs(err, ErrTokenUpdate)
		suite.ErrorIs(err, ErrUnexpectedContentType)
		suite.Nil(token)
	})

	suite.Run("error 400 ESIA-007004", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"access_denied","error_description":"ESIA-007004: Владелец ресурса или сервис авторизации отклонил запрос","state":"test"}`))
		}))
		defer server.Close()

		client := NewClient(server.URL, "test-client", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenUpdate(context.Background(), "test-oid", "test-redirect")
		suite.ErrorIs(err, ErrTokenUpdate)
		suite.ErrorIs(err, ErrESIA_007004)
		suite.Equal(
			"ошибка обновления токена: HTTP 400 Bad Request: ESIA-007004: Владелец ресурса или сервис авторизации отклонил запрос [error='access_denied', error_description='ESIA-007004: Владелец ресурса или сервис авторизации отклонил запрос', state='test']",
			err.Error(),
		)
		suite.Nil(token)
	})

	suite.Run("error malformed json", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("not a json"))
		}))
		defer server.Close()

		client := NewClient(server.URL, "test-client", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenUpdate(context.Background(), "test-oid", "test-redirect")
		suite.ErrorIs(err, ErrTokenUpdate)
		suite.ErrorIs(err, ErrJSONUnmarshal)
		suite.Equal(
			"ошибка обновления токена: ошибка чтения JSON: invalid character 'o' in literal null (expecting 'u')",
			err.Error(),
		)
		suite.Nil(token)
	})

	suite.Run("error state mismatch", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"access_token":"test","id_token":"test","state":"wrong-state","token_type":"Bearer","expires_in":0}`))
		}))
		defer server.Close()

		client := NewClient(server.URL, "test-client", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenUpdate(context.Background(), "test-oid", "test-redirect")
		suite.ErrorIs(err, ErrTokenUpdate)
		suite.ErrorIs(err, ErrStateMismatch)
		suite.Nil(token)
	})

	suite.Run("error guid", func() {
		guid = func() (string, error) {
			return "", errors.New("test")
		}

		client := NewClient("", "test-client", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenUpdate(context.Background(), "test-oid", "test-redirect")
		suite.ErrorIs(err, ErrTokenUpdate)
		suite.ErrorIs(err, ErrGUID)
		suite.Nil(token)
	})

	suite.Run("error request call", func() {
		client := NewClient("", "test-client", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenUpdate(context.Background(), "test-oid", "test-redirect")
		suite.ErrorIs(err, ErrTokenUpdate)
		suite.ErrorIs(err, ErrRequest)
		suite.Nil(token)
	})

	suite.Run("error sign", func() {
		client := NewClient("", "test-client", newTestSigner("", ""))
		token, err := client.TokenUpdate(context.Background(), "test-oid", "test-redirect")
		suite.ErrorIs(err, ErrTokenUpdate)
		suite.ErrorIs(err, ErrSign)
		suite.Nil(token)
	})

	suite.Run("error signer is nil", func() {
		client := NewClient("", "test-client", nil)
		token, err := client.TokenUpdate(context.Background(), "test-oid", "test-redirect")
		suite.ErrorIs(err, ErrTokenUpdate)
		suite.ErrorIs(err, ErrSign)
		suite.Nil(token)
	})
}

func (suite *suiteTestClient) TestTokenUpdatePKCS7() {
	suite.Run("success", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			suite.Equal(http.MethodPost, r.Method)
			suite.Equal("/aas/oauth2/te", r.URL.Path)
			suite.Equal("application/x-www-form-urlencoded", r.Header.Get("Content-Type"))
			suite.Equal("test-client", r.FormValue("client_id"))
			suite.Equal(base64.URLEncoding.EncodeToString([]byte(testSignature)), r.FormValue("client_secret"))
			suite.Equal("prm_chg?oid=test-oid", r.FormValue("scope"))
			suite.Equal(testCertHash, r.FormValue("client_certificate_hash"))
			suite.Equal("test-redirect", r.FormValue("redirect_uri"))
			suite.Equal("client_credentials", r.FormValue("grant_type"))
			suite.Equal("Bearer", r.FormValue("token_type"))
			suite.Regexp(`^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`, r.FormValue("state")) // guid
			suite.Regexp(`^\d{4}.\d{2}.\d{2} \d{2}:\d{2}:\d{2} [\+-]\d{4}$`, r.FormValue("timestamp"))                 // timestamp

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"access_token":"test","id_token":"test","state":"` + r.FormValue("state") + `","token_type":"Bearer","expires_in":0}`))
		}))
		defer server.Close()

		client := NewClient(server.URL, "test-client", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenUpdatePKCS7(context.Background(), "test-oid", "test-redirect")
		suite.NoError(err)
		suite.Require().NotNil(token)
		suite.Equal("test", token.AccessToken)
	})

	suite.Run("error guid", func() {
		guid = func() (string, error) {
			return "", errors.New("test")
		}

		client := NewClient("", "test-client", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenUpdatePKCS7(context.Background(), "test-oid", "test-redirect")
		suite.ErrorIs(err, ErrTokenUpdate)
		suite.ErrorIs(err, ErrGUID)
		suite.Nil(token)
	})

	suite.Run("error sign", func() {
		client := NewClient("", "test-client", newTestSigner("", ""))
		token, err := client.TokenUpdatePKCS7(context.Background(), "test-oid", "test-redirect")
		suite.ErrorIs(err, ErrTokenUpdate)
		suite.ErrorIs(err, ErrSign)
		suite.Nil(token)
	})

	suite.Run("error state mismatch", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"access_token":"test","id_token":"test","state":"wrong-state","token_type":"Bearer","expires_in":0}`))
		}))
		defer server.Close()

		client := NewClient(server.URL, "test-client", newTestSigner(testSignature, testCertHash))
		token, err := client.TokenUpdatePKCS7(context.Background(), "test-oid", "test-redirect")
		suite.ErrorIs(err, ErrTokenUpdate)
		suite.ErrorIs(err, ErrStateMismatch)
		suite.Nil(token)
	})
}

func (suite *suiteTestClient) TestGetIssuedPermissions() {
	suite.Run("v2 permissions", func() {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			suite.Equal(http.MethodGet, r.Method)
			suite.Equal("/esia-rs/api/public/v2/prns/2080044531/issued/permissions", r.URL.Path)
			suite.Empty(r.URL.RawQuery)
			suite.Equal("Bearer test-token", r.Header.Get("Authorization"))
			body, err := io.ReadAll(r.Body)
			suite.NoError(err)
			suite.Empty(body)

			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_, _ = io.WriteString(w, `{
				"stateFacts":["EntityRoot","hasSize"], "size":99, "elements":[
					{"stateFacts":["Identifiable"], "id":30, "personId":7435533, "subjOid":2080044531,
					 "kidId":86321969, "kidInfo":{"kidFullname":"Ручкин Лука Петрович","kidBirthdate":1507928400},
					 "orgId":7413781, "orgShortName":"Организация", "ogrn":"1047702026701", "orgAddress":"Москва",
					 "permissionId":1, "sysname":"PERS_DATA", "name":"Персональные данные", "description":"Доступ к данным",
					 "responsibleObject":"Ответственный", "sessionId":"session", "signatureId":"signature", "signatureStatus":"ISSUED",
					 "status":"A", "issuedOn":1711009721, "expiredOn":3288857321, "createdOn":1711009700, "updatedOn":1712129958,
					 "scopes":{"size":41,"elements":[{"sysname":"ils_doc","name":"ИЛС ПФР","description":"Сведения об ИЛС","orgGroup":"Социальный фонд России"},{"sysname":"fullname"}]},
					 "purposes":{"elements":[{"sysname":"CREDIT","name":"Выдача кредита"}]},
					 "actions":{"elements":[{"sysname":"ALL_ACTIONS_TO_DATA","name":"Обработка данных"}]}},
					{"id":24, "status":"W", "purposes":{"size":0,"elements":[]}},
					{"id":27, "status":"D", "kidId":86321969, "issuedOn":0}
				]}`)
		}))
		defer server.Close()

		client := NewClient(server.URL, "test", nil).WithHTTPClient(server.Client())
		permissions, err := client.GetIssuedPermissions(context.Background(), "test-token", "2080044531")
		suite.Require().NoError(err)
		kidId := int64(86321969)
		issued := time.Unix(1711009721, 0).UTC()
		expired := time.Unix(3288857321, 0).UTC()
		epoch := time.Unix(0, 0).UTC()
		suite.Equal([]IssuedPermission{
			{
				Id: 30, PersonId: 7435533, SubjOid: 2080044531, KidId: &kidId,
				KidInfo: &IssuedPermissionKid{KidFullname: "Ручкин Лука Петрович", KidBirthdate: time.Unix(1507928400, 0).UTC()},
				OrgId:   7413781, OrgShortName: "Организация", Ogrn: "1047702026701", OrgAddress: "Москва",
				PermissionId: 1, Sysname: "PERS_DATA", Name: "Персональные данные", Description: "Доступ к данным",
				ResponsibleObject: "Ответственный", SessionId: "session", SignatureId: "signature", SignatureStatus: "ISSUED",
				Status: PermissionStatusActive, IssuedOn: &issued, ExpiredOn: &expired,
				CreatedOn: time.Unix(1711009700, 0).UTC(), UpdatedOn: time.Unix(1712129958, 0).UTC(),
				Scopes: []IssuedPermissionScope{
					{Sysname: "ils_doc", Name: "ИЛС ПФР", Description: "Сведения об ИЛС", OrgGroup: "Социальный фонд России"},
					{Sysname: "fullname"},
				},
				Purposes: []IssuedPermissionItem{{Sysname: "CREDIT", Name: "Выдача кредита"}},
				Actions:  []IssuedPermissionItem{{Sysname: "ALL_ACTIONS_TO_DATA", Name: "Обработка данных"}},
			},
			{Id: 24, Status: PermissionStatusWaiting, Purposes: []IssuedPermissionItem{}},
			{Id: 27, Status: PermissionStatusRevoked, KidId: &kidId, IssuedOn: &epoch},
		}, permissions)
	})

	suite.Run("empty elements", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			suite.Equal("/esia-rs/api/public/v2/prns/a%2Fb/issued/permissions", r.URL.EscapedPath())
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"size":3,"elements":[]}`)
		}))
		defer server.Close()

		client := NewClient(server.URL, "test", nil)
		permissions, err := client.GetIssuedPermissions(context.Background(), "test-token", "a/b")
		suite.Require().NoError(err)
		suite.Equal([]IssuedPermission{}, permissions)
	})
}

func (suite *suiteTestClient) TestGetIssuedPermissionsErrors() {
	for _, tc := range []struct {
		name        string
		status      int
		contentType string
		body        string
		wantErr     error
		wantDetail  string
	}{
		{"REST user not found", 404, "application/json", `{"code":"ESIA-035000","message":"Не найдена учетная запись с указанным OID"}`, ErrESIA_035000, "Не найдена учетная запись с указанным OID"},
		{"REST system not found", 404, "application/json", `{"code":"ESIA-039870","message":"Не найдена ИС с указанной мнемоникой"}`, ErrESIA_039870, "Не найдена ИС с указанной мнемоникой"},
		{"REST unknown code", 404, "application/json", `{"code":"ESIA-999999","message":"Ошибка сервиса"}`, ErrESIA_unknown, "code='ESIA-999999', message='Ошибка сервиса'"},
		{"user not found", 404, "application/json", `{"error":"not_found","error_description":"ESIA-035000: User not found"}`, ErrESIA_035000, "User not found"},
		{"system not found", 404, "application/json", `{"error":"not_found","error_description":"ESIA-039870: System not found"}`, ErrESIA_039870, "System not found"},
		{"unknown code", 404, "application/json", `{"error_description":"ESIA-999999"}`, ErrESIA_unknown, "ESIA-999999"},
		{"malformed error", 404, "application/json", "{", ErrJSONUnmarshal, ""},
		{"malformed response", 200, "application/json", "{", ErrJSONUnmarshal, ""},
		{"invalid timestamp", 200, "application/json", `{"elements":[{"id":1},{"expiredOn":"invalid"}]}`, ErrJSONUnmarshal, ""},
		{"invalid scopes", 200, "application/json", `{"elements":[{"scopes":[]}]}`, ErrJSONUnmarshal, ""},
		{"unexpected content type", 200, "text/html", "error", ErrUnexpectedContentType, ""},
	} {
		suite.Run(tc.name, func() {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", tc.contentType)
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()

			client := NewClient(server.URL, "test", nil)
			permissions, err := client.GetIssuedPermissions(context.Background(), "test-token", "123")
			suite.ErrorIs(err, ErrGetIssuedPermissions)
			suite.ErrorIs(err, tc.wantErr)
			if tc.wantDetail != "" {
				suite.ErrorContains(err, tc.wantDetail)
			}
			if tc.status == http.StatusNotFound {
				suite.ErrorContains(err, "HTTP 404 Not Found")
			}
			suite.Nil(permissions)
		})
	}

	suite.Run("transport error", func() {
		server := httptest.NewServer(http.NotFoundHandler())
		server.Close()
		client := NewClient(server.URL, "test", nil)
		permissions, err := client.GetIssuedPermissions(context.Background(), "test-token", "123")
		suite.ErrorIs(err, ErrGetIssuedPermissions)
		suite.ErrorIs(err, ErrRequest)
		suite.Nil(permissions)
	})

	suite.Run("context canceled", func() {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		client := NewClient("http://127.0.0.1", "test", nil)
		permissions, err := client.GetIssuedPermissions(ctx, "test-token", "123")
		suite.ErrorIs(err, ErrGetIssuedPermissions)
		suite.ErrorIs(err, ErrRequest)
		suite.ErrorIs(err, context.Canceled)
		suite.Nil(permissions)
	})
}

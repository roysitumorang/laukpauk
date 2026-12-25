package externals

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"github.com/goccy/go-json/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/roysitumorang/laukpauk/pools"
	"github.com/valyala/fasthttp"
)

type (
	FcmClient struct {
		credentials string // the service account's JSON in base64
		baseURL     string
		client      *fasthttp.Client
	}

	FcmNotification struct {
		Title string `json:"title"`
		Body  string `json:"body"`
		Image string `json:"image,omitzero"`
	}

	FcmRequest struct {
		Fid          string            `json:"fid"`
		Notification *FcmNotification  `json:"notification,omitempty"`
		Data         map[string]string `json:"data"`
	}

	FcmResponse struct {
		Name string `json:"name"`
	}

	FcmConsumerAccount struct {
		PrivateKeyID string `json:"private_key_id"`
		PrivateKey   string `json:"private_key"`
		ClientEmail  string `json:"client_email"`
		TokenURI     string `json:"token_uri"`
	}

	FcmTokenResponse struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		TokenType   string `json:"token_type"`
	}

	FcmCheckTokenRequest struct {
		ValidateOnly bool                 `json:"validate_only"`
		Message      FcmCheckTokenMessage `json:"message"`
	}

	FcmCheckTokenMessage struct {
		Token string `json:"token"`
	}
)

func NewFcmClient(
	projectID,
	credentials string,
	timeout time.Duration,
) *FcmClient {
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "https://fcm.googleapis.com/v1/projects/%s/messages:send", projectID)
	return &FcmClient{
		baseURL:     sb.String(),
		credentials: credentials,
		client: &fasthttp.Client{
			ReadTimeout:  timeout,
			WriteTimeout: timeout,
		},
	}
}

// newFcmRequest is a push with a notification, or a data-only one when there is no title and no body.
func newFcmRequest(fid, title, body, image string, data map[string]string) FcmRequest {
	request := FcmRequest{
		Fid:  fid,
		Data: data,
	}
	if title != "" || body != "" {
		request.Notification = &FcmNotification{
			Title: title,
			Body:  body,
			Image: image,
		}
	}
	return request
}

// Send pushes a notification (title, body, image) with its data to a Firebase installation; with no title and no body
// it is a data-only message, which the app handles without showing anything (e.g. a badge update).
func (q *FcmClient) Send(ctx context.Context, fid, title, body, image string, data map[string]string) (*string, error) {
	ctxt := "FcmClient-Send"
	bearerToken, err := q.CreateOauth2Token(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateOauth2Token")
		return nil, helper.Unexpected(err)
	}
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "Bearer %s", bearerToken.AccessToken)
	requestBody, err := json.Marshal(newFcmRequest(fid, title, body, image, data))
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrMarshal")
		return nil, helper.Unexpected(err)
	}
	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()
	defer func() {
		fasthttp.ReleaseRequest(req)
		fasthttp.ReleaseResponse(resp)
	}()
	req.SetRequestURI(q.baseURL)
	req.Header.SetMethod(fasthttp.MethodPost)
	req.Header.SetContentType("application/json")
	req.Header.Set("Authorization", sb.String())
	req.SetBodyRaw(requestBody)
	if err = q.client.Do(req, resp); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDo")
		return nil, helper.Unexpected(err)
	}
	var response FcmResponse
	if err = json.Unmarshal(resp.Body(), &response); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUnmarshal")
		return nil, helper.Unexpected(err)
	}
	return &response.Name, nil
}

func (q *FcmClient) CheckStaleToken(ctx context.Context, token string) (bool, error) {
	ctxt := "FcmClient-CheckStaleToken"
	bearerToken, err := q.CreateOauth2Token(ctx)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrCreateOauth2Token")
		return false, helper.Unexpected(err)
	}
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	sb.Reset()
	_, _ = fmt.Fprintf(sb, "Bearer %s", bearerToken.AccessToken)
	requestBody, err := json.Marshal(FcmCheckTokenRequest{
		ValidateOnly: true,
		Message:      FcmCheckTokenMessage{Token: token},
	})
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrMarshal")
		return false, helper.Unexpected(err)
	}
	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()
	defer func() {
		fasthttp.ReleaseRequest(req)
		fasthttp.ReleaseResponse(resp)
	}()
	req.SetRequestURI(q.baseURL)
	req.Header.SetMethod(fasthttp.MethodPost)
	req.Header.SetContentType("application/json")
	req.Header.Set("Authorization", sb.String())
	req.SetBodyRaw(requestBody)
	if err = q.client.Do(req, resp); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDo")
		return false, helper.Unexpected(err)
	}
	return resp.StatusCode() == fasthttp.StatusNotFound, nil
}

func (q *FcmClient) CreateOauth2Token(ctx context.Context) (*FcmTokenResponse, error) {
	ctxt := "FcmClient-CreateOauth2Token"
	jsonBytes, err := base64.StdEncoding.DecodeString(q.credentials)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDecodeString")
		return nil, helper.Unexpected(err)
	}
	var sa FcmConsumerAccount
	if err = json.Unmarshal(jsonBytes, &sa); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUnmarshal")
		return nil, helper.Unexpected(err)
	}
	block, _ := pem.Decode(helper.String2ByteSlice(sa.PrivateKey))
	if block == nil {
		return nil, errors.New("error decoding private key PEM")
	}

	parsedKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrParsePKCS8PrivateKey")
		return nil, helper.Unexpected(err)
	}
	privateKey, ok := parsedKey.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("not an RSA private key")
	}
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss":   sa.ClientEmail,
		"scope": "https://googleapis.com",
		"aud":   sa.TokenURI,
		"exp":   now.Add(50 * time.Minute).Unix(),
		"iat":   now.Unix(),
	})
	token.Header["kid"] = sa.PrivateKeyID
	signedJWT, err := token.SignedString(privateKey)
	if err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrSignedString")
		return nil, helper.Unexpected(err)
	}
	data := url.Values{}
	data.Set("grant_type", "urn:ietf:params:oauth:grant-type:jwt-bearer")
	data.Set("assertion", signedJWT)
	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()
	defer func() {
		fasthttp.ReleaseRequest(req)
		fasthttp.ReleaseResponse(resp)
	}()
	req.SetRequestURI(sa.TokenURI)
	req.Header.SetMethod(fasthttp.MethodPost)
	req.Header.SetContentType("application/x-www-form-urlencoded")
	req.SetBodyRaw(helper.String2ByteSlice(data.Encode()))
	if err = q.client.Do(req, resp); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDo")
		return nil, helper.Unexpected(err)
	}
	respBody := resp.Body()
	if resp.StatusCode() != fasthttp.StatusOK {
		return nil, fmt.Errorf("failed to obtain token. status: %d, response: %s", resp.StatusCode(), helper.ByteSlice2String(respBody))
	}
	var tokenResp FcmTokenResponse
	if err = json.Unmarshal(respBody, &tokenResp); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUnmarshal")
		return nil, helper.Unexpected(err)
	}
	return &tokenResp, nil
}

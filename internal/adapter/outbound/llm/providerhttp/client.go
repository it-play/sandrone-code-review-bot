package providerhttp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/it-play/sandrone-code-review-bot/internal/adapter/outbound/llm/provider"
	"github.com/it-play/sandrone-code-review-bot/internal/core/llm"
)

type Client struct {
	descriptor     provider.Descriptor
	requestProfile provider.RequestProfile
	endpoint       string
	headers        http.Header
	protocol       Protocol
	httpClient     *http.Client
}

func NewClient(descriptor provider.Descriptor, profile provider.RequestProfile, endpoint string, headers http.Header, protocol Protocol, httpClient *http.Client) *Client {
	return &Client{
		descriptor:     descriptor,
		requestProfile: profile,
		endpoint:       endpoint,
		headers:        headers,
		protocol:       protocol,
		httpClient:     httpClient,
	}
}

func (c *Client) Name() string {
	return c.descriptor.Name
}

func (c *Client) Model() string {
	return c.descriptor.Model
}

func (c *Client) Capability() llm.Capability {
	return c.descriptor.Capability
}

func (c *Client) Profile() llm.ProviderProfile {
	return c.descriptor.Profile
}

func (c *Client) RequestPolicy(request llm.Request) llm.ProviderRequestPolicyIdentity {
	return c.requestProfile.Identity(request)
}

func (c *Client) PromptLimit() int {
	return c.descriptor.MaxPromptChars
}

func (c *Client) MaxConcurrency() int {
	return c.descriptor.MaxConcurrency
}

func (c *Client) Complete(ctx context.Context, request llm.Request) (llm.Response, error) {
	payload, err := c.protocol.Encode(request)
	if err != nil {
		return llm.Response{}, &llm.Failure{Provider: c.Name(), Kind: llm.FailureInvalid, Cause: err}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return llm.Response{}, &llm.Failure{Provider: c.Name(), Kind: llm.FailureInvalid, Cause: err}
	}
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return llm.Response{}, &llm.Failure{Provider: c.Name(), Kind: llm.FailureInvalid, Cause: err}
	}
	httpRequest.Header = c.headers.Clone()
	httpRequest.Header.Set("Content-Type", "application/json")

	startedAt := time.Now()
	httpResponse, err := c.httpClient.Do(httpRequest)
	if err != nil {
		if ctx.Err() != nil {
			return llm.Response{}, ctx.Err()
		}
		return llm.Response{}, c.transportFailure(err, time.Since(startedAt))
	}
	defer func() {
		_ = httpResponse.Body.Close()
	}()

	raw, err := io.ReadAll(httpResponse.Body)
	elapsed := time.Since(startedAt)
	if err != nil {
		if ctx.Err() != nil {
			return llm.Response{}, ctx.Err()
		}
		return llm.Response{}, c.transportFailure(err, elapsed)
	}
	if httpResponse.StatusCode >= 300 {
		providerErrorCode, providerErrorMessage := parseAPIError(raw)
		if providerErrorMessage == "" {
			providerErrorMessage = "프로바이더가 오류 응답을 반환했습니다"
		}
		return llm.Response{}, &llm.Failure{
			Provider:          c.Name(),
			Kind:              classify(httpResponse.StatusCode, providerErrorCode, providerErrorMessage),
			Status:            httpResponse.StatusCode,
			ProviderErrorCode: providerErrorCode,
			RetryAfter:        providerRetryAfter(httpResponse.Header.Get("Retry-After"), raw, time.Now()),
			Elapsed:           elapsed,
			Cause:             fmt.Errorf("%s", providerErrorMessage),
		}
	}

	response, err := c.protocol.Decode(raw)
	if err != nil {
		return llm.Response{}, &llm.Failure{Provider: c.Name(), Kind: llm.FailureInvalid, Status: httpResponse.StatusCode, Elapsed: elapsed, Cause: err}
	}
	response.Provider = c.Name()
	resolvedModel := strings.TrimSpace(response.Model)
	if resolvedModel == "" {
		resolvedModel = c.descriptor.Model
	}
	modelLabel := c.descriptor.DisplayName
	if resolvedModel != c.descriptor.Model {
		if modelLabel == "" {
			modelLabel = resolvedModel
		} else {
			modelLabel += " [" + resolvedModel + "]"
		}
	}
	response.Model = resolvedModel
	response.ModelLabel = modelLabel
	return response, nil
}

func classify(status int, providerErrorCode string, providerErrorMessage string) llm.FailureKind {
	text := strings.ToLower(providerErrorMessage)
	switch {
	case status == 429:
		switch strings.ToLower(providerErrorCode) {
		case "insufficient_quota":
			return llm.FailureQuota
		case "rate_limit_exceeded":
			return llm.FailureRateLimited
		}
		if strings.Contains(text, "quota") || strings.Contains(text, "exceeded your current") {
			return llm.FailureQuota
		}
		return llm.FailureRateLimited
	case status == 401 || status == 403:
		return llm.FailureAuth
	case status == 402:
		return llm.FailureQuota
	case status == http.StatusRequestEntityTooLarge || (status == http.StatusBadRequest && providerErrorCode == "invalid_request_error" && strings.Contains(text, "prompt is too long")):
		return llm.FailureInputLimit
	case status == http.StatusNotFound:
		return llm.FailureModel
	case status == http.StatusRequestTimeout:
		if providerErrorCode == "3008" {
			return llm.FailureAborted
		}
		return llm.FailureTimeout
	case status >= 500:
		return llm.FailureUnavailable
	default:
		return llm.FailureInvalid
	}
}

func (c *Client) transportFailure(err error, elapsed time.Duration) *llm.Failure {
	kind := llm.FailureUnavailable
	var networkError net.Error
	if errors.As(err, &networkError) && networkError.Timeout() {
		kind = llm.FailureTimeout
	}
	return &llm.Failure{Provider: c.Name(), Kind: kind, Elapsed: elapsed, Cause: err}
}

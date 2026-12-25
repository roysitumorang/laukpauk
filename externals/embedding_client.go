package externals

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/goccy/go-json/v2"
	"github.com/roysitumorang/laukpauk/helper"
	"github.com/valyala/fasthttp"
)

// EmbeddingClient calls a self-hosted embedding model through the OpenAI-compatible embeddings API
// (POST {"model", "input": [...]} → {"data": [{"index", "embedding"}]}), which Ollama, Hugging Face Text Embeddings
// Inference and llama.cpp's server all offer. EMBEDDING_API_ENDPOINT is the full URL (e.g.
// http://localhost:11434/v1/embeddings for Ollama), EMBEDDING_MODEL the model (EmbeddingGemma: "embeddinggemma"), and
// EMBEDDING_API_KEY an optional bearer token.
type EmbeddingClient struct {
	endpoint,
	model,
	apiKey string
	timeout time.Duration
	client  *fasthttp.Client
}

var (
	ErrEmbedding = errors.New("embedding: request failed")
	// ErrEmbeddingTimeout: the model didn't answer within EMBEDDING_TIMEOUT_DURATION (a slow CPU, or the model still
	// loading)
	ErrEmbeddingTimeout = errors.New("embedding: no answer in time")
)

func NewEmbeddingClient(endpoint, model, apiKey string, timeout time.Duration) *EmbeddingClient {
	return &EmbeddingClient{
		endpoint: endpoint,
		model:    model,
		apiKey:   apiKey,
		timeout:  timeout,
		client: &fasthttp.Client{
			ReadTimeout:  timeout,
			WriteTimeout: timeout,
		},
	}
}

// Model is the model the embeddings come from
func (q *EmbeddingClient) Model() string {
	return q.model
}

// Embed answers the embeddings of texts, in their order, each with dimensions values (or an error)
func (q *EmbeddingClient) Embed(ctx context.Context, texts []string, dimensions int) ([][]float32, error) {
	ctxt := "EmbeddingClient-Embed"
	if len(texts) == 0 {
		return nil, nil
	}
	body, err := json.Marshal(map[string]any{
		"model": q.model,
		"input": texts,
	})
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
	req.SetRequestURI(q.endpoint)
	req.Header.SetMethod(fasthttp.MethodPost)
	req.Header.SetContentType("application/json")
	if q.apiKey != "" {
		req.Header.Set(fasthttp.HeaderAuthorization, "Bearer "+q.apiKey)
	}
	req.SetBody(body)
	if err = q.client.Do(req, resp); err != nil {
		if errors.Is(err, fasthttp.ErrTimeout) {
			err = fmt.Errorf("%w: %d texts, none within %s (EMBEDDING_TIMEOUT_DURATION) from %s", ErrEmbeddingTimeout, len(texts), q.timeout, q.endpoint)
		}
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDo")
		return nil, helper.Unexpected(err)
	}
	if statusCode := resp.StatusCode(); statusCode != fasthttp.StatusOK {
		err = fmt.Errorf("%w: status %d: %s", ErrEmbedding, statusCode, helper.ByteSlice2String(resp.Body()))
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrStatusCode")
		return nil, helper.Unexpected(err)
	}
	var response struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err = json.Unmarshal(resp.Body(), &response); err != nil {
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrUnmarshal")
		return nil, helper.Unexpected(err)
	}
	if len(response.Data) != len(texts) {
		err = fmt.Errorf("%w: %d embeddings for %d texts", ErrEmbedding, len(response.Data), len(texts))
		helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrData")
		return nil, helper.Unexpected(err)
	}
	embeddings := make([][]float32, len(texts))
	for _, item := range response.Data {
		if item.Index < 0 || item.Index >= len(texts) || embeddings[item.Index] != nil {
			err = fmt.Errorf("%w: unexpected index %d", ErrEmbedding, item.Index)
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrIndex")
			return nil, helper.Unexpected(err)
		}
		if len(item.Embedding) != dimensions {
			err = fmt.Errorf("%w: %d dimensions, want %d (EMBEDDING_MODEL %q)", ErrEmbedding, len(item.Embedding), dimensions, q.model)
			helper.Log(ctx, slog.LevelError, err.Error(), ctxt, "ErrDimensions")
			return nil, helper.Unexpected(err)
		}
		embeddings[item.Index] = item.Embedding
	}
	return embeddings, nil
}

package externals

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestEmbeddingClientTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer server.Close()
	client := NewEmbeddingClient(server.URL, "embeddinggemma", "", 50*time.Millisecond)
	_, err := client.Embed(context.Background(), []string{"bayam", "kangkung"}, 768)
	if !errors.Is(err, ErrEmbeddingTimeout) {
		t.Fatalf("Embed = %v, want ErrEmbeddingTimeout", err)
	}
	if !strings.Contains(err.Error(), "2 texts") || !strings.Contains(err.Error(), "EMBEDDING_TIMEOUT_DURATION") {
		t.Errorf("the error doesn't say what timed out: %v", err)
	}
}

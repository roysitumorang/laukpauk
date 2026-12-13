package models

import (
	"strconv"
	"strings"
	"uuid"
)

const (
	// ProductEmbeddingDimensions are the dimensions of product_embeddings.embedding, the model's (EmbeddingGemma: 768)
	ProductEmbeddingDimensions = 768
	// ProductEmbeddingBatchSize is how many products one call to the model embeds
	ProductEmbeddingBatchSize = 32
	// MaxProductSimilarities is how many similar products a product keeps (product_similarities)
	MaxProductSimilarities = 20
	// ProductSimilarityCandidates is how many nearest products are scored for a product's similarities
	ProductSimilarityCandidates = 40
	// SameCategoryProductSimilarityBoost is added to the similarity of a product of the same category
	SameCategoryProductSimilarityBoost = 0.05
	// SimilarProductsLimit is how many similar products the buyer product detail shows ("Produk Serupa")
	SimilarProductsLimit = 10
)

// ProductEmbeddingText is the text of a product to embed, in EmbeddingGemma's document prompt ("title: … | text: …"):
// the name as the title, then the category and the description. Its parts are those hashed in
// products.embedding_text_hash.
func ProductEmbeddingText(product *Product) string {
	text := strings.TrimSpace(product.ProductCategoryName + ". " + product.Description)
	return "title: " + product.Name + " | text: " + text
}

// ProductNeighbour is a product near another by their embeddings: Similarity is the cosine similarity (1 = same)
type ProductNeighbour struct {
	ProductID  uuid.UUID
	Similarity float64
}

// ProductSimilarity is a product's similar product, ranked from 1 (the most similar)
type ProductSimilarity struct {
	ProductID        uuid.UUID
	SimilarProductID uuid.UUID
	Rank             int16
	Score            float64
}

// VectorLiteral formats an embedding as pgvector's text input ("[0.1,0.2]"), sent as text and cast to vector: no
// pgvector type is registered with pgx
func VectorLiteral(embedding []float32) string {
	var sb strings.Builder
	sb.Grow(len(embedding) * 12)
	_ = sb.WriteByte('[')
	for i, value := range embedding {
		if i > 0 {
			_ = sb.WriteByte(',')
		}
		_, _ = sb.WriteString(strconv.FormatFloat(float64(value), 'g', -1, 32))
	}
	_ = sb.WriteByte(']')
	return sb.String()
}

package vectorlite

// IndexType represents the type of index to use for a collection
type IndexType string

const (
	IndexTypeFlat IndexType = "flat"
	IndexTypeHNSW IndexType = "hnsw"
)

// SimilarityMetric represents the similarity metric for vector search
type SimilarityMetric string

const (
	MetricCosine     SimilarityMetric = "cosine"
	MetricEuclidean  SimilarityMetric = "euclidean"
	MetricManhattan  SimilarityMetric = "manhattan"
	MetricDotProduct SimilarityMetric = "dotproduct"
)

// CreateCollectionRequest represents a request to create a new collection
type CreateCollectionRequest struct {
	Name      string           `json:"name"`
	IndexType IndexType        `json:"index_type"`
	Metric    SimilarityMetric `json:"metric,omitempty"`
}

// AddTextRequest represents a request to add text to a collection
type AddTextRequest struct {
	Text     string                 `json:"text"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// SearchTextRequest represents a request to search by text
type SearchTextRequest struct {
	Query            string           `json:"query"`
	K                int32            `json:"k,omitempty"`
	SimilarityMetric SimilarityMetric `json:"similarity_metric,omitempty"`
}

// SaveCollectionRequest represents a request to save a collection
type SaveCollectionRequest struct {
	FilePath string `json:"file_path"`
}

// LoadCollectionRequest represents a request to load a collection
type LoadCollectionRequest struct {
	FilePath       string `json:"file_path"`
	CollectionName string `json:"collection_name,omitempty"`
}

// CreateCollectionResponse represents the response from creating a collection
type CreateCollectionResponse struct {
	Name string `json:"name"`
}

// AddTextResponse represents the response from adding text
type AddTextResponse struct {
	ID *int64 `json:"id,omitempty"`
}

// SearchResponse represents the response from a search operation
type SearchResponse struct {
	Results []SearchResult `json:"results,omitempty"`
}

// SearchResult represents a single search result
type SearchResult struct {
	ID       int64                  `json:"id"`
	Score    float64                `json:"score"`
	Text     string                 `json:"text"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// Vector represents a vector in the collection
type Vector struct {
	ID       int64                  `json:"id"`
	Values   []float64              `json:"values"`
	Text     string                 `json:"text"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// GetVectorResponse represents the response from getting a vector
type GetVectorResponse struct {
	Vector Vector `json:"vector"`
}

// ListCollectionsResponse represents the response from listing collections
type ListCollectionsResponse struct {
	Collections []string `json:"collections"`
}

// CollectionInfoResponse represents the response from getting collection info
type CollectionInfoResponse struct {
	Info *CollectionInfo `json:"info,omitempty"`
}

// CollectionInfo contains information about a collection
type CollectionInfo struct {
	Name      string `json:"name"`
	Count     int32  `json:"count"`
	IsEmpty   bool   `json:"is_empty"`
	Dimension int32  `json:"dimension"`
}

// SaveCollectionResponse represents the response from saving a collection
type SaveCollectionResponse struct {
	FilePath *string `json:"file_path,omitempty"`
}

// LoadCollectionResponse represents the response from loading a collection
type LoadCollectionResponse struct {
	CollectionName *string `json:"collection_name,omitempty"`
}

// ErrorResponse represents an error response from the API
type ErrorResponse struct {
	Message string `json:"message"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

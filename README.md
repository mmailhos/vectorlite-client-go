# VectorLite Go Client

Go client for the [VectorLite](https://github.com/mmailhos/vectorlite) - a high-performance, in-memory vector database.

## Installation

```bash
go get github.com/mmailhos/vectorlite-client-go
```

## Usage

```go
package main

import (
    "fmt"
    "log"
    "github.com/mmailhos/vectorlite-client-go"
)

func main() {
    client, err := vectorlite.NewClient("http://localhost:3001")
    if err != nil {
        log.Fatal(err)
    }

    // Create collection
    _, err = client.CreateCollection(vectorlite.CreateCollectionRequest{
        Name:      "my_docs",
        IndexType: vectorlite.IndexTypeHNSW,
        Metric:    vectorlite.MetricCosine,
    })
    if err != nil {
        log.Fatal(err)
    }

    // Add text
    resp, _ := client.AddText("my_docs", vectorlite.AddTextRequest{
        Text: "Sample document",
        Metadata: map[string]interface{}{"author": "John"},
    })

    // Search
    results, _ := client.SearchText("my_docs", vectorlite.SearchTextRequest{
        Query: "sample",
        K:     5,
    })
    for _, r := range results.Results {
        fmt.Printf("ID: %d, Score: %.4f\n", r.ID, r.Score)
    }
}
```

## API Methods

- `HealthCheck()` - Check server health
- `ListCollections()` - List all collections
- `CreateCollection(req)` - Create a collection
- `GetCollectionInfo(name)` - Get collection info
- `DeleteCollection(name)` - Delete collection
- `AddText(name, req)` - Add text to collection
- `SearchText(name, req)` - Search by text
- `GetVector(name, id)` - Get vector by ID
- `DeleteVector(name, id)` - Delete vector
- `SaveCollection(name, req)` - Save to disk
- `LoadCollection(req)` - Load from disk

## Options

- `IndexTypeFlat` / `IndexTypeHNSW` - Index types
- `MetricCosine` / `MetricEuclidean` / `MetricManhattan` / `MetricDotProduct` - Similarity metrics
- `WithTimeout(duration)` - Custom timeout
- `WithHTTPClient(client)` - Custom HTTP client

## Error Handling

```go
result, err := client.GetCollectionInfo("name")
if err != nil {
    if apiErr, ok := err.(*vectorlite.APIError); ok {
        fmt.Printf("API Error: %s\n", apiErr.Message)
    }
}
```
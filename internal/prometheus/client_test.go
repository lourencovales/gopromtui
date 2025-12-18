package prometheus

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	tests := []struct {
		name           string
		timeout        time.Duration
		expectTimeout  time.Duration
	}{
		{
			name:          "with custom timeout",
			timeout:       30 * time.Second,
			expectTimeout: 30 * time.Second,
		},
		{
			name:          "with zero timeout uses default",
			timeout:       0,
			expectTimeout: 10 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := NewClient("http://localhost:9090", tt.timeout)
			if client.httpClient.Timeout != tt.expectTimeout {
				t.Errorf("timeout = %v, want %v", client.httpClient.Timeout, tt.expectTimeout)
			}
			if client.baseURL != "http://localhost:9090" {
				t.Errorf("baseURL = %v, want http://localhost:9090", client.baseURL)
			}
		})
	}
}

func TestClientQuery(t *testing.T) {
	tests := []struct {
		name           string
		response       QueryResponse
		statusCode     int
		expectError    bool
		expectResults  int
	}{
		{
			name: "successful query",
			response: QueryResponse{
				Status: "success",
				Data: QueryData{
					ResultType: "vector",
					Result: []Sample{
						{
							Metric: map[string]string{"__name__": "up"},
							Value:  []any{float64(1700000000), "1"},
						},
					},
				},
			},
			statusCode:    http.StatusOK,
			expectError:   false,
			expectResults: 1,
		},
		{
			name: "empty result",
			response: QueryResponse{
				Status: "success",
				Data: QueryData{
					ResultType: "vector",
					Result:     []Sample{},
				},
			},
			statusCode:    http.StatusOK,
			expectError:   false,
			expectResults: 0,
		},
		{
			name: "query error",
			response: QueryResponse{
				Status:    "error",
				ErrorType: "bad_data",
				Error:     "invalid query",
			},
			statusCode:  http.StatusOK,
			expectError: true,
		},
		{
			name:        "server error",
			statusCode:  http.StatusInternalServerError,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/v1/query" {
					t.Errorf("unexpected path: %s", r.URL.Path)
				}

				query := r.URL.Query().Get("query")
				if query == "" {
					t.Error("query parameter is empty")
				}

				w.WriteHeader(tt.statusCode)
				if tt.statusCode == http.StatusOK {
					json.NewEncoder(w).Encode(tt.response)
				} else {
					w.Write([]byte("server error"))
				}
			}))
			defer server.Close()

			client := NewClient(server.URL, 5*time.Second)
			resp, err := client.Query(context.Background(), "up")

			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(resp.Data.Result) != tt.expectResults {
				t.Errorf("len(results) = %d, want %d", len(resp.Data.Result), tt.expectResults)
			}
		})
	}
}

func TestClientQueryAt(t *testing.T) {
	ts := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	expectedTimeParam := fmt.Sprintf("%d", ts.Unix())

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/query" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		timeParam := r.URL.Query().Get("time")
		if timeParam == "" {
			t.Error("time parameter is missing")
		}

		// Verify the time parameter matches the expected Unix timestamp
		if timeParam != expectedTimeParam {
			t.Errorf("time parameter = %s, want %s (Unix timestamp of input time)", timeParam, expectedTimeParam)
		}

		resp := QueryResponse{
			Status: "success",
			Data: QueryData{
				ResultType: "vector",
				Result:     []Sample{},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, 5*time.Second)
	_, err := client.QueryAt(context.Background(), "up", ts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClientQueryRange(t *testing.T) {
	tests := []struct {
		name           string
		response       QueryResponse
		statusCode     int
		expectError    bool
		expectResults  int
	}{
		{
			name: "successful range query",
			response: QueryResponse{
				Status: "success",
				Data: QueryData{
					ResultType: "matrix",
					Result: []Sample{
						{
							Metric: map[string]string{"__name__": "up"},
							Values: [][]any{
								{float64(1700000000), "1"},
								{float64(1700000015), "1"},
								{float64(1700000030), "1"},
							},
						},
					},
				},
			},
			statusCode:    http.StatusOK,
			expectError:   false,
			expectResults: 1,
		},
		{
			name: "empty range result",
			response: QueryResponse{
				Status: "success",
				Data: QueryData{
					ResultType: "matrix",
					Result:     []Sample{},
				},
			},
			statusCode:    http.StatusOK,
			expectError:   false,
			expectResults: 0,
		},
		{
			name: "range query error response",
			response: QueryResponse{
				Status:    "error",
				ErrorType: "bad_data",
				Error:     "invalid query syntax",
			},
			statusCode:  http.StatusOK,
			expectError: true,
		},
		{
			name:        "range query server error",
			statusCode:  http.StatusInternalServerError,
			expectError: true,
		},
		{
			name: "multiple series in range",
			response: QueryResponse{
				Status: "success",
				Data: QueryData{
					ResultType: "matrix",
					Result: []Sample{
						{
							Metric: map[string]string{"instance": "server1"},
							Values: [][]any{{float64(1700000000), "10"}},
						},
						{
							Metric: map[string]string{"instance": "server2"},
							Values: [][]any{{float64(1700000000), "20"}},
						},
					},
				},
			},
			statusCode:    http.StatusOK,
			expectError:   false,
			expectResults: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/v1/query_range" {
					t.Errorf("unexpected path: %s", r.URL.Path)
				}

				// Verify required parameters
				params := []string{"query", "start", "end", "step"}
				for _, p := range params {
					if r.URL.Query().Get(p) == "" {
						t.Errorf("missing parameter: %s", p)
					}
				}

				w.WriteHeader(tt.statusCode)
				if tt.statusCode == http.StatusOK {
					json.NewEncoder(w).Encode(tt.response)
				} else {
					w.Write([]byte("server error"))
				}
			}))
			defer server.Close()

			client := NewClient(server.URL, 5*time.Second)
			end := time.Now()
			start := end.Add(-1 * time.Hour)
			resp, err := client.QueryRange(context.Background(), "up", start, end, 15*time.Second)

			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(resp.Data.Result) != tt.expectResults {
				t.Errorf("len(results) = %d, want %d", len(resp.Data.Result), tt.expectResults)
			}
		})
	}
}

func TestClientHealth(t *testing.T) {
	tests := []struct {
		name        string
		statusCode  int
		expectError bool
	}{
		{
			name:        "healthy",
			statusCode:  http.StatusOK,
			expectError: false,
		},
		{
			name:        "unhealthy",
			statusCode:  http.StatusServiceUnavailable,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/-/healthy" {
					t.Errorf("unexpected path: %s", r.URL.Path)
				}
				w.WriteHeader(tt.statusCode)
			}))
			defer server.Close()

			client := NewClient(server.URL, 5*time.Second)
			err := client.Health(context.Background())

			if tt.expectError && err == nil {
				t.Error("expected error, got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestClientReady(t *testing.T) {
	tests := []struct {
		name        string
		statusCode  int
		expectError bool
	}{
		{
			name:        "ready",
			statusCode:  http.StatusOK,
			expectError: false,
		},
		{
			name:        "not ready",
			statusCode:  http.StatusServiceUnavailable,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/-/ready" {
					t.Errorf("unexpected path: %s", r.URL.Path)
				}
				w.WriteHeader(tt.statusCode)
			}))
			defer server.Close()

			client := NewClient(server.URL, 5*time.Second)
			err := client.Ready(context.Background())

			if tt.expectError && err == nil {
				t.Error("expected error, got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestClientContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL, 5*time.Second)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	err := client.Health(ctx)
	if err == nil {
		t.Error("expected error due to cancelled context, got nil")
	}
}

func TestClientInvalidURL(t *testing.T) {
	client := NewClient("http://localhost:99999", 1*time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := client.Health(ctx)
	if err == nil {
		t.Error("expected error for invalid URL, got nil")
	}
}

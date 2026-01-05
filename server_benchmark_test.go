package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Helper to create request body
func makeRequestBody() *bytes.Buffer {
	p := Person{
		Name:  "User",
		Age:   30,
		Email: "user@example.com",
	}
	data, _ := json.Marshal(p)
	return bytes.NewBuffer(data)
}

// Benchmark: handler WITHOUT sync.Pool
func BenchmarkNoPoolHandler(b *testing.B) {
	reqBody := makeRequestBody()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(
			http.MethodPost,
			"/nopool",
			bytes.NewBuffer(reqBody.Bytes()),
		)
		rec := httptest.NewRecorder()

		noPoolHandler(rec, req)
	}
}

// Benchmark: handler WITH sync.Pool
func BenchmarkPoolHandler(b *testing.B) {
	reqBody := makeRequestBody()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(
			http.MethodPost,
			"/pool",
			bytes.NewBuffer(reqBody.Bytes()),
		)
		rec := httptest.NewRecorder()

		poolHandler(rec, req)
	}
}

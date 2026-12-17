package service

import (
    "context"
    "errors"
    "net/http"
    "testing"
    "time"

    "github.com/precision-soft/melody/v4/container"
    "github.com/precision-soft/melody/v4/container/runtime"
    "github.com/precision-soft/melody/v4/httpclient"
)

func TestShouldRetryStatus(t *testing.T) {
    cases := []struct {
        statusCode int
        want       bool
    }{
        {200, false},
        {301, false},
        {400, false},
        {404, false},
        {429, true},
        {499, false},
        {500, true},
        {503, true},
        {599, true},
        {600, false},
    }

    for _, testCase := range cases {
        if got := shouldRetryStatus(testCase.statusCode); testCase.want != got {
            t.Errorf("shouldRetryStatus(%d) = %v, want %v", testCase.statusCode, got, testCase.want)
        }
    }
}

func TestRetryAfterDelayHonoursTheHeaderUpToTheCeiling(t *testing.T) {
    cases := map[string]time.Duration{
        "":                              0,
        "soon":                          0,
        "0":                             0,
        "2":                             2 * time.Second,
        "3600":                          maxRetryAfter,
        "Wed, 21 Oct 2026 07:28:00 GMT": 0,
    }
    for header, want := range cases {
        if got := retryAfterDelay(header); want != got {
            t.Errorf("%q: expected %s, got %s", header, want, got)
        }
    }
}

func TestRequestWithRetryRefusesANilRuntime(t *testing.T) {
    client := &fakeHttpClient{response: &fakeResponse{statusCode: 200}}

    if _, requestErr := requestWithRetry(nil, client, http.MethodGet, "https://example.test/", httpclient.RequestOptions{}); nil == requestErr {
        t.Fatalf("a nil runtime must be refused")
    }
    if 0 != len(client.requests) {
        t.Fatalf("nothing may be sent without a runtime, got %v", client.requests)
    }
}

func TestRequestWithRetryStopsTheBackoffWhenTheRunIsCancelled(t *testing.T) {
    runContext, cancel := context.WithCancel(t.Context())
    runtimeInstance := runtime.NewRun(runContext, container.NewContainer(container.ContainerConfig{}).NewScope())
    client := &fakeHttpClient{response: &fakeResponse{statusCode: http.StatusServiceUnavailable}}

    cancel()
    startedAt := time.Now()
    response, requestErr := requestWithRetry(runtimeInstance, client, http.MethodGet, "https://example.test/", httpclient.RequestOptions{})

    if false == errors.Is(requestErr, context.Canceled) {
        t.Fatalf("a cancelled run must answer its cancellation, got response %v and error %v", response, requestErr)
    }
    if 1 != len(client.requests) {
        t.Fatalf("no attempt may follow the cancellation, got %d", len(client.requests))
    }
    if initialBackoff <= time.Since(startedAt) {
        t.Fatalf("the backoff must not be slept through, took %s", time.Since(startedAt))
    }
}

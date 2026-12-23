package service

import (
    "fmt"
    "net/http"
    "strconv"
    "strings"
    "time"

    "github.com/precision-soft/melody/v4/bound"
    containercontract "github.com/precision-soft/melody/v4/container/contract"
    "github.com/precision-soft/melody/v4/httpclient"
    httpclientcontract "github.com/precision-soft/melody/v4/httpclient/contract"
)

const (
    httpTimeout    = 30 * time.Second
    maxAttempts    = 3
    initialBackoff = 500 * time.Millisecond
    maxRetryAfter  = 30 * time.Second
    /* melody's default of 10 MiB is exceeded by a large compare diff */
    maxResponseBodyBytes = 256 * 1024 * 1024
)

/* the configuration is constant, so a refusal is a defect of this file and not of the environment */
func newHttpClient() httpclientcontract.Client {
    client, clientErr := httpclient.NewHttpClient(httpclient.HttpClientConfig{
        Timeout:              bound.Of(httpTimeout),
        MaxResponseBodyBytes: bound.Of(maxResponseBodyBytes),
    })
    if nil != clientErr {
        panic(fmt.Errorf("http client configuration refused: %w", clientErr))
    }

    return client
}

func requestWithRetry(
    runtimeInstance containercontract.Runtime,
    client httpclientcontract.Client,
    method string,
    url string,
    options httpclient.RequestOptions,
) (httpclientcontract.Response, error) {
    if nilErr := containercontract.RefuseNilRuntime(runtimeInstance, "service.requestWithRetry"); nil != nilErr {
        return nil, nilErr
    }

    var lastResponse httpclientcontract.Response
    var lastErr error

    boundClient := httpclient.For(runtimeInstance, client)

    backoff := initialBackoff
    for attempt := 1; attempt <= maxAttempts; attempt++ {
        response, requestErr := boundClient.Request(method, url, options)
        if nil == requestErr && false == shouldRetryStatus(response.StatusCode()) {
            return response, nil
        }

        if nil != response {
            lastResponse = response
        }
        lastErr = requestErr

        if attempt == maxAttempts {
            break
        }

        delay := backoff
        if nil != response {
            if retryAfter := retryAfterDelay(response.Headers().Get("Retry-After")); 0 < retryAfter {
                delay = retryAfter
            }
        }
        if waitErr := waitForRetry(runtimeInstance, delay); nil != waitErr {
            return nil, waitErr
        }
        backoff *= 2
    }

    if nil != lastResponse {
        return lastResponse, nil
    }
    return nil, lastErr
}

/* a cancelled run ends the backoff at once instead of sleeping through it */
func waitForRetry(runtimeInstance containercontract.Runtime, delay time.Duration) error {
    timer := time.NewTimer(delay)
    defer timer.Stop()

    select {
    case <-timer.C:
        return nil
    case <-runtimeInstance.Context().Done():
        return runtimeInstance.Context().Err()
    }
}

func shouldRetryStatus(statusCode int) bool {
    if http.StatusTooManyRequests == statusCode {
        return true
    }
    return 500 <= statusCode && 600 > statusCode
}

func retryAfterDelay(header string) time.Duration {
    seconds, parseErr := strconv.Atoi(strings.TrimSpace(header))
    if nil != parseErr || 0 >= seconds {
        return 0
    }

    delay := time.Duration(seconds) * time.Second
    if maxRetryAfter < delay {
        return maxRetryAfter
    }

    return delay
}

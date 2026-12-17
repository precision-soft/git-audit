package service

import (
    nethttp "net/http"
    "testing"

    "github.com/precision-soft/melody/v4/container"
    containercontract "github.com/precision-soft/melody/v4/container/contract"
    "github.com/precision-soft/melody/v4/container/runtime"
    httpclientcontract "github.com/precision-soft/melody/v4/httpclient/contract"
)

func newTestRuntime(t *testing.T) containercontract.Runtime {
    return runtime.NewRun(t.Context(), container.NewContainer(container.ContainerConfig{}).NewScope())
}

type fakeResponse struct {
    statusCode int
    body       []byte
}

func (instance *fakeResponse) StatusCode() int {
    return instance.statusCode
}

func (instance *fakeResponse) Status() string {
    return ""
}

func (instance *fakeResponse) Headers() nethttp.Header {
    return nil
}

func (instance *fakeResponse) Body() []byte {
    return instance.body
}

func (instance *fakeResponse) Request() *nethttp.Request {
    return nil
}

func (instance *fakeResponse) Json(any) error {
    return nil
}

func (instance *fakeResponse) String() string {
    return string(instance.body)
}

func (instance *fakeResponse) IsSuccess() bool {
    return instance.statusCode >= 200 && instance.statusCode < 300
}

func (instance *fakeResponse) IsClientError() bool {
    return instance.statusCode >= 400 && instance.statusCode < 500
}

func (instance *fakeResponse) IsServerError() bool {
    return instance.statusCode >= 500 && instance.statusCode < 600
}

type fakeHttpClient struct {
    response  httpclientcontract.Response
    responses map[string]httpclientcontract.Response
    err       error
    requests  []string
}

func (instance *fakeHttpClient) respond(url string) (httpclientcontract.Response, error) {
    instance.requests = append(instance.requests, url)
    if response, routed := instance.responses[url]; true == routed {
        return response, nil
    }

    return instance.response, instance.err
}

func (instance *fakeHttpClient) Get(_ containercontract.Runtime, url string, _ httpclientcontract.RequestOptions) (httpclientcontract.Response, error) {
    return instance.respond(url)
}

func (instance *fakeHttpClient) Post(containercontract.Runtime, string, any, httpclientcontract.RequestOptions) (httpclientcontract.Response, error) {
    return instance.response, instance.err
}

func (instance *fakeHttpClient) Put(containercontract.Runtime, string, any, httpclientcontract.RequestOptions) (httpclientcontract.Response, error) {
    return instance.response, instance.err
}

func (instance *fakeHttpClient) Patch(containercontract.Runtime, string, any, httpclientcontract.RequestOptions) (httpclientcontract.Response, error) {
    return instance.response, instance.err
}

func (instance *fakeHttpClient) Delete(containercontract.Runtime, string, httpclientcontract.RequestOptions) (httpclientcontract.Response, error) {
    return instance.response, instance.err
}

func (instance *fakeHttpClient) Request(_ containercontract.Runtime, _ string, url string, _ httpclientcontract.RequestOptions) (httpclientcontract.Response, error) {
    return instance.respond(url)
}

func (instance *fakeHttpClient) RequestStream(containercontract.Runtime, string, string, httpclientcontract.RequestOptions) (httpclientcontract.StreamResponse, error) {
    return nil, nil
}

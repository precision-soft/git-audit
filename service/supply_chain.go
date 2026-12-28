package service

import (
    "encoding/json"
    "fmt"
    "net/http"
    "net/url"
    "strings"

    containercontract "github.com/precision-soft/melody/v4/container/contract"
    "github.com/precision-soft/melody/v4/httpclient"
)

type gitReference struct {
    Object struct {
        Type string `json:"type"`
        Sha  string `json:"sha"`
    } `json:"object"`
}

type gitTagObject struct {
    Verification struct {
        Verified bool   `json:"verified"`
        Reason   string `json:"reason"`
    } `json:"verification"`
}

func (instance *GithubClient) GetTagVerification(runtimeInstance containercontract.Runtime, organization, repository, tag string) (bool, string, error) {
    var reference gitReference
    endpoint := fmt.Sprintf("%s/repos/%s/%s/git/ref/tags/%s", instance.apiBase, organization, repository, escapePathSegments(tag))
    if getErr := instance.get(runtimeInstance, endpoint, &reference); nil != getErr {
        return false, "", getErr
    }
    if "tag" != reference.Object.Type {
        return false, "lightweight tag", nil
    }
    var tagObject gitTagObject
    endpoint = fmt.Sprintf("%s/repos/%s/%s/git/tags/%s", instance.apiBase, organization, repository, reference.Object.Sha)
    if getErr := instance.get(runtimeInstance, endpoint, &tagObject); nil != getErr {
        return false, "", getErr
    }
    return tagObject.Verification.Verified, tagObject.Verification.Reason, nil
}

/* a tag may carry "/" (go submodule tags do), so each segment is escaped and the separators are kept */
func escapePathSegments(value string) string {
    segments := strings.Split(value, "/")
    for index, segment := range segments {
        segments[index] = url.PathEscape(segment)
    }
    return strings.Join(segments, "/")
}

func (instance *GithubClient) HasArtifactAttestation(runtimeInstance containercontract.Runtime, organization, repository, digest string) (bool, error) {
    digest = strings.TrimSpace(digest)
    if "" == digest {
        return false, nil
    }

    endpoint := fmt.Sprintf(
        "%s/repos/%s/%s/attestations/%s",
        instance.apiBase,
        organization,
        repository,
        url.PathEscape(digest),
    )
    options := httpclient.RequestOptions{Headers: githubApiHeaders()}
    if "" != strings.TrimSpace(instance.token) {
        options.BearerToken = instance.token
    }
    response, requestErr := requestWithRetry(runtimeInstance, instance.httpClient, http.MethodGet, endpoint, options)
    if nil != requestErr {
        return false, requestErr
    }
    instance.recordRateLimit(response)
    if http.StatusNotFound == response.StatusCode() {
        return false, nil
    }
    if 200 > response.StatusCode() || 300 <= response.StatusCode() {
        return false, newHttpStatusError(response)
    }

    var result struct {
        Attestations []json.RawMessage `json:"attestations"`
    }
    if decodeErr := json.Unmarshal(response.Body(), &result); nil != decodeErr {
        return false, fmt.Errorf("parse artifact attestations: %w", decodeErr)
    }
    return 0 < len(result.Attestations), nil
}

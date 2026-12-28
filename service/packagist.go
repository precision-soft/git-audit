package service

import (
    "encoding/json"
    "fmt"
    "net/http"
    "strings"

    containercontract "github.com/precision-soft/melody/v4/container/contract"
    "github.com/precision-soft/melody/v4/httpclient"
)

type PackagistVersion struct {
    Version   string
    Reference string
}

type packagistPackageVersion struct {
    Version string `json:"version"`
    Source  struct {
        Reference string `json:"reference"`
    } `json:"source"`
    Dist struct {
        Reference string `json:"reference"`
    } `json:"dist"`
}

type packagistResponse struct {
    Packages map[string][]packagistPackageVersion `json:"packages"`
}

var packagistClient = newHttpClient()

func GetPackagistPackageVersions(runtimeInstance containercontract.Runtime, packageName string) ([]PackagistVersion, error) {
    url := fmt.Sprintf("https://repo.packagist.org/p2/%s.json", packageName)

    response, doErr := requestWithRetry(runtimeInstance, packagistClient, http.MethodGet, url, httpclient.RequestOptions{})
    if nil != doErr {
        return nil, doErr
    }

    if 200 > response.StatusCode() || 300 <= response.StatusCode() {
        return nil, fmt.Errorf("http %d: %s", response.StatusCode(), string(response.Body()))
    }

    var result packagistResponse
    if unmarshalErr := json.Unmarshal(response.Body(), &result); nil != unmarshalErr {
        return nil, unmarshalErr
    }

    versionList, hasPackage := result.Packages[packageName]
    if false == hasPackage {
        return nil, fmt.Errorf("package %s not found in packagist payload", packageName)
    }

    versions := make([]PackagistVersion, 0, len(versionList))
    for _, versionEntry := range versionList {
        version := strings.TrimSpace(versionEntry.Version)
        if "" == version {
            continue
        }

        reference := strings.TrimSpace(versionEntry.Source.Reference)
        if "" == reference {
            reference = strings.TrimSpace(versionEntry.Dist.Reference)
        }

        versions = append(versions, PackagistVersion{
            Version:   version,
            Reference: reference,
        })
    }

    return versions, nil
}

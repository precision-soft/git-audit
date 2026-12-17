package config

import (
    configcontract "github.com/precision-soft/melody/v4/config/contract"
)

const (
    ParameterGithubToken   = "github.token"
    ParameterGithubApiBase = "github.api_base"
    ParameterGithubRawBase = "github.raw_base"

    EnvironmentGithubToken   = "GITHUB_TOKEN"
    EnvironmentGithubApiBase = "GITHUB_API_BASE"
    EnvironmentGithubRawBase = "GITHUB_RAW_BASE"
)

/* an empty default keeps every key optional: exceptions runs without a token, and an empty base keeps the public host */
func EnvironmentKeys() []configcontract.EnvironmentKey {
    return []configcontract.EnvironmentKey{
        {Key: EnvironmentGithubToken, Parameter: ParameterGithubToken, Field: "config.EnvironmentKeys GITHUB_TOKEN", Secret: true},
        {Key: EnvironmentGithubApiBase, Parameter: ParameterGithubApiBase, Field: "config.EnvironmentKeys GITHUB_API_BASE"},
        {Key: EnvironmentGithubRawBase, Parameter: ParameterGithubRawBase, Field: "config.EnvironmentKeys GITHUB_RAW_BASE"},
    }
}

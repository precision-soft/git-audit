package config

import (
    "testing"

    configcontract "github.com/precision-soft/melody/v4/config/contract"
)

func environmentKeysByKey(t *testing.T) map[string]configcontract.EnvironmentKey {
    t.Helper()

    keys := make(map[string]configcontract.EnvironmentKey)
    for _, key := range EnvironmentKeys() {
        if _, duplicate := keys[key.Key]; true == duplicate {
            t.Fatalf("`%s` is declared twice", key.Key)
        }
        keys[key.Key] = key
    }

    return keys
}

func TestEnvironmentKeysFeedTheirParameters(t *testing.T) {
    keys := environmentKeysByKey(t)

    expected := map[string]string{
        EnvironmentGithubToken:   ParameterGithubToken,
        EnvironmentGithubApiBase: ParameterGithubApiBase,
        EnvironmentGithubRawBase: ParameterGithubRawBase,
    }
    if len(expected) != len(keys) {
        t.Fatalf("expected %d keys, got %v", len(expected), keys)
    }
    for key, parameter := range expected {
        declared, found := keys[key]
        if false == found {
            t.Fatalf("`%s` must be declared", key)
        }
        if parameter != declared.Parameter {
            t.Fatalf("`%s` must feed `%s`, got `%s`", key, parameter, declared.Parameter)
        }
        if "" == declared.Field {
            t.Fatalf("`%s` must name its field, melody refuses the boot without one", key)
        }
    }
}

func TestEnvironmentKeysDeclareTheTokenAsACredential(t *testing.T) {
    keys := environmentKeysByKey(t)

    if false == keys[EnvironmentGithubToken].Secret {
        t.Fatalf("`%s` must be declared secret", EnvironmentGithubToken)
    }
}

func TestEnvironmentKeysDeclareTheBaseUrlsAsOptionalHosts(t *testing.T) {
    keys := environmentKeysByKey(t)

    for _, key := range []string{EnvironmentGithubApiBase, EnvironmentGithubRawBase} {
        if true == keys[key].Secret {
            t.Fatalf("`%s` is a host, not a credential", key)
        }
        if "" != keys[key].Default {
            t.Fatalf("`%s` must default to empty so the public host is kept, got `%s`", key, keys[key].Default)
        }
    }
}

package config

import (
    "strings"

    "github.com/precision-soft/git-audit/service"

    applicationcontract "github.com/precision-soft/melody/v4/application/contract"
    melodyconfig "github.com/precision-soft/melody/v4/config"
    containercontract "github.com/precision-soft/melody/v4/container/contract"
)

func (instance *GithubAuditModule) RegisterServices(registrar applicationcontract.ServiceRegistrar) {
    registrar.RegisterService(
        service.ServiceGithubRelease,
        func(resolver containercontract.Resolver) (*service.GithubReleaseService, error) {
            configuration, configurationErr := melodyconfig.ConfigFromResolver(resolver.Runtime().Context(), resolver)
            if nil != configurationErr {
                return nil, configurationErr
            }

            values := make(map[string]string, 3)
            for _, name := range []string{ParameterGithubToken, ParameterGithubApiBase, ParameterGithubRawBase} {
                value, textErr := configuration.Get(name).Text()
                if nil != textErr {
                    return nil, textErr
                }
                values[name] = strings.TrimSpace(value)
            }

            return service.NewGithubReleaseService(
                values[ParameterGithubToken],
                values[ParameterGithubApiBase],
                values[ParameterGithubRawBase],
            ), nil
        },
        containercontract.RegisterOptions{},
    )
}

var _ applicationcontract.ServiceModule = (*GithubAuditModule)(nil)

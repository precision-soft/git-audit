package main

import (
    "context"
    "io/fs"

    "github.com/precision-soft/git-audit/config"

    melodyapplication "github.com/precision-soft/melody/v4/application"
)

var embeddedPublicFiles fs.FS = nil

func main() {
    application := melodyapplication.NewApplication(
        context.Background(),
        melodyapplication.ApplicationConfig{
            EnvironmentFiles: embeddedEnvFiles,
            PublicFiles:      embeddedPublicFiles,
            EnvironmentKeys:  config.EnvironmentKeys(),
            Version:          applicationVersion(),
        },
    )

    application.RegisterModule(config.NewGithubAuditModule())

    application.Run()
}

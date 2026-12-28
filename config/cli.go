package config

import (
    "github.com/precision-soft/git-audit/cli"

    applicationcontract "github.com/precision-soft/melody/v4/application/contract"
    clicontract "github.com/precision-soft/melody/v4/cli/contract"
    kernelcontract "github.com/precision-soft/melody/v4/kernel/contract"
)

func (instance *GithubAuditModule) RegisterCliCommands(
    kernelInstance kernelcontract.Kernel,
    registrar applicationcontract.CliCommandRegistrar,
) {
    for _, command := range []clicontract.Command{
        &cli.AuditCommand{},
        &cli.ExceptionsCommand{},
        &cli.SyncCommand{},
    } {
        registrar.AddCliCommand(applicationcontract.CliCommandRegistration{Command: command})
    }
}

var _ applicationcontract.CliModule = (*GithubAuditModule)(nil)

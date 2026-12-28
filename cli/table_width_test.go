package cli

import (
    "bytes"
    "strings"
    "testing"

    "github.com/precision-soft/melody/v4/bound"
    "github.com/precision-soft/melody/v4/cli/output"
)

func TestAutoTableMaxWidthUnlimitedWhenNotTerminal(t *testing.T) {
    /* under `go test` stdout is a pipe, not a terminal, so the width is effectively unbounded */
    if got := autoTableMaxWidth(); false == got.IsUnlimited() {
        t.Errorf("expected an unlimited width when stdout is not a terminal, got %s", got)
    }
}

func TestWidenForColumnKeepsTheUrlOnOneLine(t *testing.T) {
    const url = "https://github.com/precision-soft/symfony-doctrine-encrypt/releases/tag/v4.0.0-rc.1"

    for name, message := range map[string]string{
        "short message": "no github release for tag",
        "long message":  strings.Repeat("a failed patch ", 40),
        "no message":    "",
    } {
        t.Run(name, func(t *testing.T) {
            builder := output.NewTableBuilder()
            builder.AddBlock("repo", syncTableColumns).AddRow([]string{"v4.0.0-rc.1", "would-update", url, message})
            table := builder.Build()

            var rendered bytes.Buffer
            printer := output.NewTablePrinter(output.TablePrinterConfig{MaxWidth: widenForColumn(bound.Of(autoTableMinWidth), table, syncTableUrlColumn)})
            if printErr := printer.Print(&rendered, output.Envelope{Table: table}, output.Options{Quiet: true}); nil != printErr {
                t.Fatal(printErr)
            }
            if false == strings.Contains(rendered.String(), url) {
                t.Errorf("the url was wrapped:\n%s", rendered.String())
            }
        })
    }
}

func TestWidenForColumnLeavesAWidthThatFits(t *testing.T) {
    builder := output.NewTableBuilder()
    builder.AddBlock("repo", syncTableColumns).AddRow([]string{"v1.0.0", "up-to-date", "https://x.test/a", ""})

    if got := widenForColumn(bound.Of(200), builder.Build(), syncTableUrlColumn); bound.Of(200) != got {
        t.Errorf("expected the terminal width to stay, got %s", got)
    }
    if got := widenForColumn(bound.UnlimitedCount(), builder.Build(), syncTableUrlColumn); false == got.IsUnlimited() {
        t.Errorf("expected an unlimited width to stay, got %s", got)
    }
}

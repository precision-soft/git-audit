package cli

import "testing"

func TestAutoTableMaxWidthUnlimitedWhenNotTerminal(t *testing.T) {
    /* under `go test` stdout is a pipe, not a terminal, so the width is effectively unbounded */
    if got := autoTableMaxWidth(); false == got.IsUnlimited() {
        t.Errorf("expected an unlimited width when stdout is not a terminal, got %s", got)
    }
}

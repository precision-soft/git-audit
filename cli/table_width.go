package cli

import (
    "os"

    "github.com/precision-soft/melody/v4/bound"
    "golang.org/x/term"
)

/* melody's default of 120 wraps on a wide terminal and on a redirected stdout alike */

const autoTableMinWidth = 120

func autoTableMaxWidth() bound.Count {
    fileDescriptor := int(os.Stdout.Fd())
    if false == term.IsTerminal(fileDescriptor) {
        return bound.UnlimitedCount()
    }

    width, _, err := term.GetSize(fileDescriptor)
    if nil != err || 1 > width {
        return bound.UnlimitedCount()
    }

    if autoTableMinWidth > width {
        return bound.Of(autoTableMinWidth)
    }
    return bound.Of(width)
}

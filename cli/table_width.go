package cli

import (
    "os"
    "unicode/utf8"

    "github.com/precision-soft/melody/v4/bound"
    "github.com/precision-soft/melody/v4/cli/output"
    "golang.org/x/term"
)

/* melody's default of 120 wraps on a wide terminal and on a redirected stdout alike */

const autoTableMinWidth = 120

/* the frame of melody's table printer: "| " and " |" around a row, " | " between columns, no column under 4 */
const (
    tableBorderWidth    = 4
    tableColumnGapWidth = 3
    tableMinColumnWidth = 4
)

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

/* the printer narrows the widest column first, so the column stays whole once every other column fits at the lesser of its own width and the kept one's */
func widenForColumn(maxWidth bound.Count, table *output.TableData, keptColumn int) bound.Count {
    width, isSet := maxWidth.Value()
    if false == isSet {
        return maxWidth
    }

    for _, block := range table.Blocks {
        columnWidths := make([]int, len(block.Columns))
        for _, row := range append([][]string{block.Columns}, block.Rows...) {
            for index, cell := range row {
                columnWidths[index] = max(columnWidths[index], tableMinColumnWidth, utf8.RuneCountInString(cell))
            }
        }

        required := tableBorderWidth + tableColumnGapWidth*(len(columnWidths)-1)
        for _, columnWidth := range columnWidths {
            required += min(columnWidth, columnWidths[keptColumn])
        }
        width = max(width, required)
    }

    return bound.Of(width)
}

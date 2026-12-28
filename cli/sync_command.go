package cli

import (
    "errors"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "regexp"
    "sort"
    "strings"
    "time"

    "github.com/precision-soft/git-audit/service"

    clicontract "github.com/precision-soft/melody/v4/cli/contract"
    "github.com/precision-soft/melody/v4/cli/output"
    containercontract "github.com/precision-soft/melody/v4/container/contract"
)

const (
    flagApply = "apply"
    flagTag   = "tag"

    /* without "\r" a lone carriage return rebuilds "\r\n" on each pass and the body never settles */
    lineTrailingWhitespace = " \t\r"
)

var changelogVersionListRegex = regexp.MustCompile(`(?m)^##\s+\[?(` + semverPattern + `)\]?`)

const syncTableUrlColumn = 2

var syncTableColumns = []string{"tag", "status", "url", "message"}

type SyncCommand struct{}

type syncResult struct {
    Repository  string `json:"repository"`
    Tag         string `json:"tag"`
    Status      string `json:"status"`
    Url         string `json:"url,omitempty"`
    Message     string `json:"message,omitempty"`
    Diff        string `json:"diff,omitempty"`
    TitleChange string `json:"titleChange,omitempty"`
}

type syncDiff struct {
    repository  string
    tag         string
    diff        string
    titleChange string
}

func (instance *SyncCommand) Name() string {
    return "sync"
}

func (instance *SyncCommand) Description() string {
    return "sync github release bodies from local changelogs (changelog is the source of truth)"
}

func (instance *SyncCommand) Flags() []clicontract.Flag {
    return output.MergeFlags(
        output.DebugFlags(),
        []clicontract.Flag{
            &clicontract.StringFlag{
                Name:  flagToken,
                Usage: "github token",
            },
            &clicontract.StringFlag{
                Name:  flagRepo,
                Usage: "restrict to one or more repositories by repo name; comma-separated for multiple (e.g. doctrine-type or doctrine-type,doctrine-utility)",
            },
            &clicontract.StringFlag{
                Name:  flagRepoUrl,
                Usage: "github URL for a repo not in the built-in project list (required when --repo is unknown)",
            },
            &clicontract.StringFlag{
                Name:  flagTag,
                Usage: "restrict to a single tag (e.g. v3.4.1) — useful for testing sync on one release before rolling across all tags",
            },
            &clicontract.BoolFlag{
                Name:  flagApply,
                Usage: "actually patch release bodies (default is dry-run: print per-tag unified diff, no API writes)",
                Value: false,
            },
        },
    )
}

func (instance *SyncCommand) Run(
    runtimeInstance containercontract.Runtime,
    commandContext *clicontract.CommandContext,
) error {
    startedAt := time.Now()

    repositoryFilter := strings.TrimSpace(commandContext.String(flagRepo))
    repositoryUrl := strings.TrimSpace(commandContext.String(flagRepoUrl))
    tagFilter := strings.TrimSpace(commandContext.String(flagTag))
    dryRun := false == commandContext.Bool(flagApply)

    filteredProjects, resolveErr := resolveTargetProjects(repositoryFilter, repositoryUrl)
    if nil != resolveErr {
        return resolveErr
    }

    githubClient, resolveErr := resolveGithubClient(runtimeInstance, commandContext)
    if nil != resolveErr {
        return resolveErr
    }
    option, optionErr := output.NormalizeOptions(output.ParseOptionsFromCommand(commandContext))
    if nil != optionErr {
        return optionErr
    }
    isAutoWidth := option.TableMaxWidth.IsAbsent()
    if true == isAutoWidth {
        option.TableMaxWidth = autoTableMaxWidth()
    }
    meta := output.NewMeta(
        instance.Name(),
        output.MetaConfig{
            Arguments: commandContext.Args().Slice(),
            Options:   option,
            StartedAt: startedAt,
            Duration:  time.Since(startedAt),
        },
    )
    envelope := output.NewEnvelope(meta)

    if false == dryRun && true == githubClient.UsesPublicApi() && "" != repositoryUrl && false == isGithubRepositoryUrl(repositoryUrl) {
        return fmt.Errorf("--apply needs a github.com --repo-url: releases are written to github, the changelog would come from elsewhere")
    }

    var results []syncResult
    var diffs []syncDiff
    counts := map[string]int{"updated": 0, "would-update": 0, "up-to-date": 0, "missing": 0, "skipped": 0, "error": 0}

    for _, projectConfig := range filteredProjects {
        organization, repository := parseGithubUrl(projectConfig.GithubUrl)
        if "" == organization || "" == repository {
            results = append(results, syncResult{
                Repository: "--repo-url",
                Status:     "error",
                Message:    "could not read an owner and a repository from the url",
            })
            counts["error"]++
            continue
        }

        cloneDirectory, cloneErr := service.EnsureCloneReset(repository, projectConfig.GithubUrl)
        if nil != cloneErr {
            results = append(results, syncResult{
                Repository: repository,
                Status:     "error",
                Message:    fmt.Sprintf("clone: %s", cloneErr),
            })
            counts["error"]++
            continue
        }

        releases, listErr := githubClient.GetReleases(runtimeInstance, organization, repository)
        if nil != listErr {
            results = append(results, syncResult{
                Repository: repository,
                Status:     "error",
                Message:    fmt.Sprintf("list releases: %s", listErr),
            })
            counts["error"]++
            continue
        }

        releaseByTag := make(map[string]*service.GithubRelease, len(releases))
        for index := range releases {
            releaseByTag[releases[index].TagName] = &releases[index]
        }

        changelogPaths := resolveChangelogPaths(projectConfig)
        for _, relativePath := range changelogPaths {
            absolutePath := filepath.Join(cloneDirectory, relativePath)
            contentBytes, readErr := os.ReadFile(absolutePath)
            /* a changelog of a major kept on its own branch is absent from the default branch's clone; none present is a misconfiguration */
            if true == errors.Is(readErr, os.ErrNotExist) && true == anyChangelogPresent(cloneDirectory, changelogPaths) {
                results = append(results, syncResult{
                    Repository: repository,
                    Tag:        relativePath,
                    Status:     "skipped",
                    Message:    "changelog not on the cloned branch",
                })
                counts["skipped"]++
                continue
            }
            if nil != readErr {
                results = append(results, syncResult{
                    Repository: repository,
                    Tag:        relativePath,
                    Status:     "error",
                    Message:    fmt.Sprintf("read changelog: %s", readErr),
                })
                counts["error"]++
                continue
            }
            content := string(contentBytes)

            versions := listChangelogVersions(content)
            sort.SliceStable(versions, func(leftIndex, rightIndex int) bool {
                return 0 > compareSemver(versions[leftIndex], versions[rightIndex])
            })

            for _, version := range versions {
                if "" != tagFilter && version != tagFilter {
                    continue
                }

                entryBody, found := extractChangelogEntry(content, version)
                if false == found {
                    continue
                }

                release, releaseFound := releaseByTag[version]
                rowUrl := ""
                if true == releaseFound {
                    rowUrl = release.HtmlUrl
                } else if true == isGithubRepositoryUrl(projectConfig.GithubUrl) && true == service.CloneHasTag(cloneDirectory, version) {
                    rowUrl = buildTagUrl(organization, repository, version)
                }

                foldedBody := foldChangelogBody(entryBody)
                if "" == foldedBody {
                    results = append(results, syncResult{
                        Repository: repository,
                        Tag:        version,
                        Status:     "skipped",
                        Url:        rowUrl,
                        Message:    "empty body after normalization",
                    })
                    counts["skipped"]++
                    continue
                }

                if false == releaseFound {
                    results = append(results, syncResult{
                        Repository: repository,
                        Tag:        version,
                        Status:     "missing",
                        Url:        rowUrl,
                        Message:    "no github release for tag",
                    })
                    counts["missing"]++
                    continue
                }

                desiredName := buildReleaseName(projectConfig.Name, version, content)
                bodyMatches := compareReleaseBody(release.Body, foldedBody)
                nameMatches := "" == desiredName || release.Name == desiredName

                if true == bodyMatches && true == nameMatches {
                    results = append(results, syncResult{
                        Repository: repository,
                        Tag:        version,
                        Status:     "up-to-date",
                        Url:        rowUrl,
                    })
                    counts["up-to-date"]++
                    continue
                }

                titleChange := ""
                if false == nameMatches {
                    titleChange = fmt.Sprintf("%q → %q", release.Name, desiredName)
                }

                if true == dryRun {
                    bodyDiff := ""
                    if false == bodyMatches {
                        bodyDiff = unifiedDiff(canonicalReleaseBody(release.Body), canonicalReleaseBody(foldedBody))
                    }
                    results = append(results, syncResult{
                        Repository:  repository,
                        Tag:         version,
                        Status:      "would-update",
                        Url:         rowUrl,
                        Diff:        bodyDiff,
                        TitleChange: titleChange,
                    })
                    diffs = append(diffs, syncDiff{
                        repository:  repository,
                        tag:         version,
                        diff:        bodyDiff,
                        titleChange: titleChange,
                    })
                    counts["would-update"]++
                    continue
                }

                updateErr := githubClient.UpdateRelease(runtimeInstance, organization, repository, release.Id, foldedBody, desiredName)
                if nil != updateErr {
                    results = append(results, syncResult{
                        Repository: repository,
                        Tag:        version,
                        Status:     "error",
                        Url:        rowUrl,
                        Message:    updateErr.Error(),
                    })
                    counts["error"]++
                    continue
                }
                results = append(results, syncResult{
                    Repository: repository,
                    Tag:        version,
                    Status:     "updated",
                    Url:        rowUrl,
                })
                counts["updated"]++
            }
        }
    }

    if output.FormatTable == option.Format {
        builder := output.NewTableBuilder()
        mode := "apply"
        if true == dryRun {
            mode = "dry-run"
        }
        builder.AddSummaryLine(fmt.Sprintf(
            "mode: %s | updated: %d | would-update: %d | up-to-date: %d | missing: %d | skipped: %d | errors: %d",
            mode,
            counts["updated"],
            counts["would-update"],
            counts["up-to-date"],
            counts["missing"],
            counts["skipped"],
            counts["error"],
        ))
        if rateLimitLine := formatRateLimitLine(githubClient.RateLimit()); "" != rateLimitLine {
            builder.AddSummaryLine(rateLimitLine)
        }

        byRepository := make(map[string][]syncResult)
        for _, row := range results {
            byRepository[row.Repository] = append(byRepository[row.Repository], row)
        }
        repositories := make([]string, 0, len(byRepository))
        for repositoryKey := range byRepository {
            repositories = append(repositories, repositoryKey)
        }
        sort.Strings(repositories)
        for _, repositoryKey := range repositories {
            block := builder.AddBlock(repositoryKey, syncTableColumns)
            for _, row := range byRepository[repositoryKey] {
                block.AddRow([]string{row.Tag, row.Status, row.Url, row.Message})
            }
        }
        envelope.Table = builder.Build()
        if true == isAutoWidth {
            option.TableMaxWidth = widenForColumn(option.TableMaxWidth, envelope.Table, syncTableUrlColumn)
        }
    } else {
        envelope.Data = results
    }

    envelope.Meta.DurationMilliseconds = time.Since(startedAt).Milliseconds()

    if renderErr := output.Render(commandContext.Writer, envelope, option); nil != renderErr {
        return renderErr
    }

    if output.FormatTable == option.Format && true == dryRun {
        printSyncDiffs(commandContext.Writer, diffs)
    }

    if 0 < counts["error"] {
        return fmt.Errorf("sync completed with %d errors", counts["error"])
    }
    return nil
}

func printSyncDiffs(writer io.Writer, diffs []syncDiff) {
    if 0 == len(diffs) {
        return
    }

    byRepository := make(map[string][]syncDiff)
    var repositories []string
    for _, entry := range diffs {
        if _, exists := byRepository[entry.repository]; false == exists {
            repositories = append(repositories, entry.repository)
        }
        byRepository[entry.repository] = append(byRepository[entry.repository], entry)
    }
    sort.Strings(repositories)

    fmt.Fprintln(writer)
    fmt.Fprintln(writer, "DIFFS:")
    for _, repositoryKey := range repositories {
        fmt.Fprintf(writer, "  %s\n", repositoryKey)
        for _, entry := range byRepository[repositoryKey] {
            fmt.Fprintf(writer, "    %s\n", entry.tag)
            if "" != entry.titleChange {
                fmt.Fprintf(writer, "      title: %s\n", entry.titleChange)
            }
            if "" == entry.diff {
                if "" == entry.titleChange {
                    fmt.Fprintln(writer, "      (no textual changes after normalization)")
                }
                continue
            }
            for _, line := range strings.Split(entry.diff, "\n") {
                fmt.Fprintf(writer, "      %s\n", line)
            }
        }
    }
}

func unifiedDiff(current, desired string) string {
    currentLines := splitLinesForDiff(current)
    desiredLines := splitLinesForDiff(desired)

    rows, columns := len(currentLines), len(desiredLines)
    commonLengths := make([][]int, rows+1)
    for index := range commonLengths {
        commonLengths[index] = make([]int, columns+1)
    }
    for row := 1; row <= rows; row++ {
        for column := 1; column <= columns; column++ {
            if currentLines[row-1] == desiredLines[column-1] {
                commonLengths[row][column] = commonLengths[row-1][column-1] + 1
            } else if commonLengths[row-1][column] >= commonLengths[row][column-1] {
                commonLengths[row][column] = commonLengths[row-1][column]
            } else {
                commonLengths[row][column] = commonLengths[row][column-1]
            }
        }
    }

    var lines []string
    row, column := rows, columns
    for 0 < row || 0 < column {
        switch {
        case 0 < row && 0 < column && currentLines[row-1] == desiredLines[column-1]:
            lines = append(lines, "  "+currentLines[row-1])
            row--
            column--
        case 0 < column && (0 == row || commonLengths[row][column-1] >= commonLengths[row-1][column]):
            lines = append(lines, "+ "+desiredLines[column-1])
            column--
        case 0 < row:
            lines = append(lines, "- "+currentLines[row-1])
            row--
        }
    }

    for left, right := 0, len(lines)-1; left < right; left, right = left+1, right-1 {
        lines[left], lines[right] = lines[right], lines[left]
    }

    return strings.Join(lines, "\n")
}

func isGithubRepositoryUrl(repositoryUrl string) bool {
    return true == strings.HasPrefix(service.NormalizeRepositoryUrl(repositoryUrl), "github.com/")
}

func buildTagUrl(organization, repository, tag string) string {
    return fmt.Sprintf("https://github.com/%s/%s/releases/tag/%s", organization, repository, tag)
}

func splitLinesForDiff(text string) []string {
    if "" == text {
        return nil
    }
    return strings.Split(text, "\n")
}

func extractChangelogTitle(content, version string) (string, bool) {
    matches := changelogDatedTitledHeading.FindAllStringSubmatch(content, -1)
    for _, match := range matches {
        if match[1] == version {
            return strings.TrimSpace(match[3]), true
        }
    }
    return "", false
}

func buildReleaseName(projectName, version, content string) string {
    if "" == projectName {
        return ""
    }
    title, found := extractChangelogTitle(content, version)
    if false == found {
        return ""
    }
    return fmt.Sprintf("%s %s - %s", projectName, version, title)
}

func listChangelogVersions(content string) []string {
    matches := changelogVersionListRegex.FindAllStringSubmatch(content, -1)
    seen := make(map[string]bool, len(matches))
    versions := make([]string, 0, len(matches))
    for _, match := range matches {
        if 2 > len(match) {
            continue
        }
        if true == seen[match[1]] {
            continue
        }
        seen[match[1]] = true
        versions = append(versions, match[1])
    }
    return versions
}

/* foldChangelogBody raises sections from h3 to h2 and keeps their names; headings inside a fence are sample text */
func foldChangelogBody(body string) string {
    normalized := strings.ReplaceAll(body, "\r\n", "\n")

    var folded []string
    var fence codeFenceScanner
    for _, line := range strings.Split(normalized, "\n") {
        trimmed := strings.TrimRight(line, lineTrailingWhitespace)
        if false == fence.inside(line) {
            if level, text := markdownHeading(line); 3 == level {
                folded = append(folded, "## "+text)

                continue
            }
        }

        folded = append(folded, trimmed)
    }

    return strings.Join(trimBlankEdgeLines(folded), "\n")
}

/* trimming the block as one string would take the indent that marks an indented code block */
func trimBlankEdgeLines(lines []string) []string {
    start := 0
    for start < len(lines) && "" == strings.TrimSpace(lines[start]) {
        start++
    }

    end := len(lines)
    for end > start && "" == strings.TrimSpace(lines[end-1]) {
        end--
    }

    return lines[start:end]
}

func compareReleaseBody(current, desired string) bool {
    return canonicalReleaseBody(current) == canonicalReleaseBody(desired)
}

func canonicalReleaseBody(body string) string {
    normalized := strings.ReplaceAll(body, "\r\n", "\n")
    lines := strings.Split(normalized, "\n")
    var cleaned []string
    for _, line := range lines {
        trimmed := strings.TrimRight(line, lineTrailingWhitespace)
        if "" == trimmed && 0 < len(cleaned) && "" == cleaned[len(cleaned)-1] {
            continue
        }
        cleaned = append(cleaned, trimmed)
    }
    return strings.Join(trimBlankEdgeLines(cleaned), "\n")
}

var _ clicontract.Command = (*SyncCommand)(nil)

func anyChangelogPresent(cloneDirectory string, changelogPaths []string) bool {
    for _, relativePath := range changelogPaths {
        if _, statErr := os.Stat(filepath.Join(cloneDirectory, relativePath)); nil == statErr {
            return true
        }
    }

    return false
}

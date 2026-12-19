# Issue tracker: GitHub

Track issues and specs in https://github.com/vitou-vitou/free-gemini-api/issues.
Run `gh` from this clone so it resolves the repository from `origin`.

- Publish a ticket: `gh issue create --title "..." --body-file <path>`.
- Fetch a ticket with discussion and labels: `gh issue view <number> --json title,body,comments,labels`.
- List open tickets: `gh issue list --state open`. Filter with `--label` when needed.
- Comment: `gh issue comment <number> --body "..."`.
- Change labels: `gh issue edit <number> --add-label "..."` or `--remove-label "..."`.
- Close: `gh issue close <number> --comment "..."`.

**PRs as a request surface: no.**

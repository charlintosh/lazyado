# Configuration

- [Config file](#config-file)
- [Environment variables](#environment-variables)
- [Large files in diffs](#large-files-in-diffs)
- [Large boards](#large-boards)
- [Splash screen](#splash-screen)
- [Personal access token](#personal-access-token)
- [Who you are](#who-you-are)
- [What lazyado remembers](#what-lazyado-remembers)

## Config file

lazyado reads its configuration from `~/.config/lazyado/config.yaml` only. It never reads a `config.yaml` from the directory you start it in, so a token can't end up inside a project or repository by accident. lazyado creates the folder readable only by you; keep the file that way (`chmod 600`) if you put the token in it.

```yaml
organization: "my-organization"
project: "my-project"
team: "my-team"
pat: "your-personal-access-token"
```

| Key | Required | Description |
| --- | :------: | ----------- |
| `organization` | yes | The organization name, as in `https://dev.azure.com/<organization>` |
| `project` | yes | The project to open |
| `team` | yes | The team whose iterations, areas, board and members are used |
| `pat` | yes | A Personal Access Token. Prefer `AZURE_DEVOPS_PAT` so the token stays out of the file. |

If a required value is missing, lazyado stops and names it, for example `organization is required (set in config or AZURE_DEVOPS_ORG)`.

## Environment variables

Environment variables override the config file. They are handy for keeping the token out of the file, or for switching projects in a single command.

| Variable | Overrides |
| -------- | --------- |
| `AZURE_DEVOPS_PAT` | `pat` |
| `AZURE_DEVOPS_ORG` | `organization` |
| `AZURE_DEVOPS_PROJECT` | `project` |
| `AZURE_DEVOPS_TEAM` | `team` |

```bash
AZURE_DEVOPS_PROJECT=other-project lazyado
```

## Large files in diffs

Lockfiles, generated bundles and other very large files make diffs slow and hard to read. Like GitHub and Azure DevOps, lazyado shows **This file is too large to show** for them instead. You can still press `enter` to load the diff, or `o` to open the file in the browser.

```yaml
diff:
  max_file_lines: 3000      # files longer than this aren't rendered
  max_changed_lines: 1000   # diffs that change more lines than this aren't rendered
  max_file_kb: 1024         # files bigger than this aren't downloaded at all (browser only)
  collapse:                 # extra paths to collapse, using .gitattributes patterns
    - "**/*.snap"
```

| Key | Default | Description |
| --- | ------- | ----------- |
| `diff.max_file_lines` | `3000` | The longer of the two versions is over this many lines. This catches `package-lock.json`, `yarn.lock` and similar files. |
| `diff.max_changed_lines` | `1000` | The change itself is bigger than this, even in a shorter file. |
| `diff.max_file_kb` | `1024` | The file is bigger than this. It isn't downloaded, so it can only be opened in the browser. |
| `diff.collapse` | none | Extra patterns to collapse, written like `.gitattributes` paths (`*.lock`, `dist/**`). |

lazyado also reads the repository's root `.gitattributes`, as GitHub does. Files marked `linguist-generated` are collapsed as *generated*, and files marked `-diff` or `binary` are collapsed with their diff turned off. Size limits are checked first, so a large lockfile always says it is too large.

## Large boards

A Boards query loads at most the 1,000 most recently changed work items. When a query reaches the cap, lazyado says so; narrow the iteration, state or area filter to see older items, or raise the cap.

```yaml
boards:
  max_work_items: 1000
```

| Key | Default | Description |
| --- | ------- | ----------- |
| `boards.max_work_items` | `1000` | The most work items one query loads. Each 200 items is one more request to Azure DevOps. |

## Splash screen

While lazyado connects to Azure DevOps it shows its logo, drawn in the terminal: the sloth appears line by line and its *zzz* ripple until your data arrives. It never delays loading. If the data is quick, the splash is gone before the animation ends, and any key skips it.

```yaml
ui:
  splash: animated
```

| Value | What you see |
| ----- | ------------ |
| `animated` (default) | The logo with its reveal and *zzz*, about 12 frames a second |
| `static` | The same logo without motion: one frame, nothing redrawn but the spinner |
| `off` | Just the name and the loading spinner, no logo. Best with a screen reader. |

The logo shrinks to fit: 48 columns wide in a window of at least 60×34, 32 columns in a window of at least 50×22, and 24 columns beside the text in a short window of at least 56×14. Smaller windows get the name only. The colours follow your terminal: full colour where it's supported, the terminal's own 256 or 16 colours otherwise, and only the logo's outline when `NO_COLOR` is set.

## Personal access token

Create the token under *User settings → Personal access tokens* in Azure DevOps. Give it these scopes:

| Scope | Needed for |
| ----- | ---------- |
| **Work Items** · Read | Browsing backlogs, boards, sprints and work items |
| **Work Items** · Read & write | Creating, editing, assigning, moving and deleting work items, and commenting on them |
| **Project and Team** · Read | Iterations, areas and team members |
| **Code** · Read | Repositories, files, branches and tags, pull requests, threads, policies and file contents |
| **Code** · Read & write | Creating, publishing and completing pull requests, setting auto-complete, and voting, commenting, replying, liking and resolving threads on them; creating and deleting branches, and creating tags |
| **Build** · Read | Pipelines, runs, stages and logs |
| **Build** · Read & execute | Running pipelines. Reading a pipeline's branches, tags and YAML parameters also needs *Code* · Read |
| **Release** · Read | Release pipelines, releases, approvals and deployment logs |
| **Release** · Read, write, execute & manage | Creating releases, deploying stages, canceling deployments, and approving or rejecting deployments |

You can skip the *Code* scopes if you only use the Boards hubs, the *Build* and *Release* scopes if you don't use the Builds and Releases hubs, and the *Read & write* and *execute* scopes if you only want to browse.

## Who you are

lazyado asks Azure DevOps who owns the token (`_apis/connectionData`, no extra scope needed). That identity decides:

- what `@Me` means in the Person filter, and which pull requests the **Mine** view shows (ones you created or are reviewing);
- which comments are yours. Only you can edit or delete them, and you can't like your own;
- your vote on a pull request;
- who set auto-complete on a pull request.

Ownership is matched by your identity ID, falling back to your sign-in name. It is never matched by display name, so someone with the same name can't edit your comments. If lazyado can't confirm your identity, comments become read-only, and voting and setting auto-complete are disabled. `Ctrl+r` retries.

## What lazyado remembers

Some choices are saved to `~/.config/lazyado/state.json` and restored the next time you start:

- the sprint, person, state and area filters;
- the repository chosen in the Pull requests hub (or *All repositories*);
- the repository chosen in the Repos hubs (Files, Commits, Branches, Tags);
- the repositories you starred locally (`Ctrl+t` in the repository picker);
- the release pipelines you starred locally (`Ctrl+t` in the Releases hub);
- for each repository, the merge type and *After completing* choices you last used to [complete a pull request](pull-requests.md#completing).

These are only names and IDs of things you picked. lazyado never stores your token, your identity, or any work item, pull request or comment content on disk. Delete the file to start fresh. Repositories you starred in Azure DevOps are read from your account each time and are not stored here. Azure DevOps doesn't expose release pipeline stars through its favorites API for most accounts, so star release pipelines in lazyado with `Ctrl+t`.

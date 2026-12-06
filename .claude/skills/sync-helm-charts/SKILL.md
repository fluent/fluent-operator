---
name: sync-helm-charts
description: Sync the fluent-operator, fluent-operator-fluent-bit-crds and fluent-operator-fluentd-crds Helm charts from a fluent-operator release tag to fluent/helm-charts and open the chart release PR. Use after a fluent-operator release (e.g. "sync the charts for v3.12.0", "publish the helm charts", "release the helm chart").
---

# Sync Helm charts to fluent/helm-charts

The charts in `charts/` are development copies. Users install from
[fluent/helm-charts](https://github.com/fluent/helm-charts), which owns each chart's
`version`, `CHANGELOG.md` and `README.md`. After each fluent-operator release, the three
charts are copied over and released with a PR there. Example: fluent/helm-charts#767 (v3.11.0)
and fluent/helm-charts#776 (v3.12.0).

## 1. Check whether the automation already did it

fluent/fluent-operator#2092 adds a `sync-helm-charts` workflow that opens this PR after each
release. If `.github/workflows/sync-helm-charts.yaml` exists on `master`, look for its PR first:

```shell
gh pr list -R fluent/helm-charts --state all --search "chore/fluent-operator-<tag> in:head"
```

If a PR exists, check out its branch in the helm-charts clone and continue at step 4: the
workflow writes the CHANGELOG entries but doesn't review them. If the workflow run failed, check
its logs before doing it by hand.

## 2. Prerequisites

- The release tag and the previous tag exist locally: `git fetch upstream --tags`
  (the remote for fluent/fluent-operator may be named `upstream` or `origin`).
- `helm`, `helm-docs`, `rsync` and `uvx` (for `rumdl`) are on `PATH`. Install them however you
  like (Homebrew, mise, ...). The sync script calls `rsync` and `helm-docs` directly.
- `helm-docs` is the latest release, because helm-charts CI uses it and other versions render
  READMEs differently. Compare `helm-docs --version` with
  `gh release view -R norwoodj/helm-docs --json tagName -q .tagName`. If they differ, upgrade it
  (e.g. `brew upgrade helm-docs`) or tell the user before running anything.
- A fluent/helm-charts clone, usually `../helm-charts`, with a fork remote to push to. Ask the
  user where it is if it isn't there. Branch from the latest `main` of fluent/helm-charts:

```shell
git -C ../helm-charts fetch upstream
git -C ../helm-charts switch -c chore/fluent-operator-<tag> upstream/main
```

Read the published versions from `charts/fluent-operator/Chart.yaml` in helm-charts. The
release tag must be newer than the published `appVersion`.

## 3. Run the sync script

`hack/sync-helm-charts.sh <tag> <helm-charts-dir>` does the mechanical work:

- copies the three charts from the release tag (keeping helm-charts' own `Chart.yaml`,
  `CHANGELOG.md`, `README.md` and `_description.md`)
- sets `appVersion` and bumps each chart `version` by the same level as the operator release
- adds a CHANGELOG entry per chart from the conventional commits that touched it
- regenerates the READMEs with helm-docs

```shell
hack/sync-helm-charts.sh v3.12.0 ../helm-charts
```

If the script isn't on `master` yet (#2092 not merged), take it from the PR and point
`FLUENT_ROOT` at this repo, since it derives the repo root from its own path:

```shell
git fetch upstream pull/2092/head:pr-2092
SCRIPT=$(mktemp)
git show pr-2092:hack/sync-helm-charts.sh > "$SCRIPT"
sed -i.bak "s|^FLUENT_ROOT=.*|FLUENT_ROOT=$(pwd)|" "$SCRIPT"
bash "$SCRIPT" v3.12.0 ../helm-charts
```

The script refuses a tag that isn't newer than the published `appVersion` (e.g. a patch release
on an older minor line). Don't work around it: publishing an older release from `main` would ship
older operator code and CRDs under a newer chart version. Stop and ask the user how they want to
release it.

## 4. Fix the generated CHANGELOGs

The entries come straight from commit subjects, so read every `CHANGELOG.md` diff and fix them.
All diffs here are in the helm-charts clone, so use `git -C ../helm-charts diff` (or `cd` there
first), not this repo:

- **Upgrade notes.** Read the GitHub release notes (`gh release view <tag> -R fluent/fluent-operator`).
  Anything under "Upgrade Notes" or marked breaking must be in the `fluent-operator` chart
  CHANGELOG under `### Changed`, with what users must do and a link to the release.
- **Values changes.** Read `git -C ../helm-charts diff -- charts/fluent-operator/values.yaml`.
  A removed or changed default needs a `### Changed` entry saying what changed and what users
  should set.
- **RBAC changes.** Read
  `git -C ../helm-charts diff -- charts/fluent-operator/templates/fluent-operator-clusterRole.yaml`
  and mention new permissions.
- **Image bumps.** Commits from the bump-fluent-bit workflow have multi-line subjects and no
  PR number. Collapse them into one "Bumped default Fluent Bit image tag to `X`" line.
- **Duplicates and noise.** Drop entries that say the same thing twice or that don't affect the
  chart.

Keep the existing style: Keep a Changelog sections (`Added`, `Changed`, `Fixed`, ...), one line
per change, PR link at the end, and a `[vX.Y.Z]` release link at the bottom of the file.

## 5. Review the rest of the diff

- All three charts have the same new `version` and `appVersion` matching the tag.
- CRDs in `fluent-operator/crds/` match the CRD charts' `templates/`.
- No file outside `charts/fluent-operator*` changed.

## 6. Validate

Run from the helm-charts checkout. These mirror its `Validate PR` workflow.

CI installs the **latest** helm-docs release, runs it over **every** chart, and fails if any
file changes. Use the version checked in step 2:

```shell
for c in fluent-operator fluent-operator-fluent-bit-crds fluent-operator-fluentd-crds; do
  helm lint charts/$c && helm template t charts/$c > /dev/null
done
# Run helm-docs on all charts, exactly as CI does.
helm-docs --template-files=./_templates.gotmpl --template-files=./_chart-readme.md.gotmpl
git status --short
uvx rumdl check charts/fluent-operator*
```

After helm-docs, `git status` should list only files in the three fluent-operator charts. If
READMEs of other charts change too, a new helm-docs release changed the output and `main` is
out of date. CI will fail for every chart PR until those READMEs are regenerated. Tell the
user and let them decide how to fix `main` (usually a separate PR that regenerates all
READMEs). Don't commit other charts' READMEs in the fluent-operator PR.

## 7. Commit and open the PR

helm-charts requires DCO sign-off. Stage the three chart directories by name, not `git add .`.

```shell
git add charts/fluent-operator charts/fluent-operator-fluent-bit-crds charts/fluent-operator-fluentd-crds
git commit -s -m "chore(fluent-operator): Bump fluent-operator to v<chart-version>" \
  -m "Syncs charts/* from fluent/fluent-operator@<tag>."
git push -u <fork-remote> chore/fluent-operator-<tag>
gh pr create -R fluent/helm-charts --base main --head <fork-owner>:chore/fluent-operator-<tag> \
  --title "chore(fluent-operator): Bump fluent-operator to v<chart-version>"
```

Keep the PR body short: the new chart versions, the fluent-operator tag, and any upgrade note
reviewers should look at. Merging the PR publishes the charts.

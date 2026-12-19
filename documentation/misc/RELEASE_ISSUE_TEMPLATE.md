[//]: # (Below are non-visible steps intended for the issue creator)
<!--{{if .ContentGeneratedWithLotusReleaseCli}}-->
[//]: # (This content was generated using `{{.LotusReleaseCliString}}`.)
[//]: # (Learn more at https://github.com/filecoin-project/lotus/tree/master/cmd/release#readme.)
<!--{{end}}-->
[//]: # (Complete the steps below as part of creating a release issue and mark them complete with an X or checkmark when done.)
[//]: # (Agent/operator guide for completing this release issue:)
[//]: # (1. Treat this issue as the mutable release ledger. Edit it for concrete release progress: links, checked boxes, dates, release URLs, CI/release status, announcement comment links, and short release-specific facts.)
[//]: # (2. Put process/template improvements in the release process improvements PR from Release Setup, not directly in this issue.)
[//]: # (3. Work top-to-bottom. Do not start release PR work for a target until its Dependencies for releases section has linked blockers or an explicit "No additional dependencies" entry and the dependency checkpoint is complete.)
<!--{{if .BaseTag}}-->
[//]: # (4. Create release branches from the v{{.BaseTag}} tag, not origin/master. Changes reach them only through backport PRs that cherry-pick release/backport-labelled PRs from master.)
<!--{{else}}-->
[//]: # (4. For regular releases, create release branches from origin/master after dependencies are resolved. For critical security patches, follow the visible release/vX.Y.x guidance.)
<!--{{end}}-->
[//]: # (5. Keep the release issue and linked PRs synchronized as each step completes. Do this without being asked: in the same edit that ticks a collapsible section's last item, change its `<details open>` to `<details>` so it collapses, and make the next section to be worked on `<details open>`, so the open section shows where the release is. Only the section in progress should be open, plus any section with an item waiting on someone else, such as a PR review. If a later change unticks or adds items in a collapsed section, open it again.)
[//]: # (If the release type changes mid-release, for example Node to Node and Miner, regenerate this issue with `go run ./cmd/release create-issue --create-on-github=false` and the new `--type`, then carry over checked boxes, links and notes rather than editing lines by hand.)
[//]: # (6. Step-specific hints are in "agent:" HTML comments beneath the relevant checklist items. Read the raw issue body to see them.)
[//]: # (7. Never push to a release branch directly, even if your token can bypass the PR rule. Undoing a direct push needs a force-push, which branch protection blocks. The only exceptions are the combined-release miner fast-forward and fast-forwarding a release branch that was cut from `origin/master` and has no commits of its own to `origin/master`.)
[//]: # (8. Before treating a CI failure as a regression, check whether the same test also fails in master's recent CI runs.)
[//]: # (9. Rebase-merge backport PRs into the release branch.)
[//]: # (10. Squash-merge release PRs, which carry only the version bump and changelog, into the release branch. Fixes go through a backport PR from master, never the release PR.)
<!--{{if not .ContentGeneratedWithLotusReleaseCli}}-->
[//]: # ([ ] Start an issue with title "Lotus {{.Type}} v{{.Tag}} Release{{if .NetworkUpgrade}} (nv{{.NetworkUpgrade}}){{end}}" and adjust the title for whether it's a Node or Miner release.)
[//]: # ([ ] Copy in the content of https://github.com/filecoin-project/lotus/blob/master/documentation/misc/RELEASE_ISSUE_TEMPLATE.md)
[//]: # ([ ] Find all the "go templating" "control" logic that is in \{\{ \}\} blocks and mimic the logic manually.)
[//]: # ([ ] Adjust the "Meta" section values)
[//]: # ([ ] Apply the `tpm` label to the issue)
[//]: # ([ ] Create the issue)
<!--{{end}}-->
<!-- At least as of 2025-03-20, it isn't possible to programmatically pin issues. -->
[//]: # ([ ] Pin the issue on GitHub)

# Meta
* Type: {{.Type}}
* Level: {{.Level}}
* Release flow: {{.ReleaseFlow}}<!--{{if ne .RequestedReleaseFlow .ReleaseFlow}}--> (resolved from {{.RequestedReleaseFlow}})<!--{{end}}-->
* Base: <!--{{if .BaseTag}}-->the v{{.BaseTag}} release, not `master`; changes are cherry-picked from `master` for PRs labelled [`release/backport`](https://github.com/filecoin-project/lotus/issues?q=label%3Arelease%2Fbackport+)<!--{{else}}-->`master`<!--{{end}}-->
* Related network upgrade version: <!--{{if not .NetworkUpgrade}}-->n/a<!--{{else}}-->nv{{.NetworkUpgrade}}
   * Scope, dates, and epochs: {{.NetworkUpgradeDiscussionLink}}
   * Lotus changelog with Lotus specifics: {{.NetworkUpgradeChangelogEntryLink}}
<!--{{end}}-->

# Estimated shipping date

[//]: # (If/when we know an exact date, remove the "Week of " prefix.)
[//]: # (If a date week is an estimate, annotate with "estimate".)

| Candidate | Expected Release Date | Release URL |
|-----------|-----------------------|-------------|
<!--{{if .RCRelease}}-->
| RC1 | {{.RC1DateString}} | |
<!--{{end}}-->
| Stable Release | {{.StableDateString}} | |

# Dependencies for releases
> [!NOTE]
> 1. This is the set of changes that need to make it in for a given release target.
> 2. They can be checked as done once they land in `master`.
> 3. They are presented here for quick reference, but backporting is tracked in the corresponding release checklist.

<!--{{range $target := .ReleaseTargets}}-->
## {{$target}}
- [ ] Add linked PRs/issues for changes that must land before {{$target}}, or write "No additional dependencies for {{$target}}" and mark the corresponding dependency checkpoint complete when confirmed.

<!--{{end}}-->
# Release Checklist

## Release Setup
<details open>
  <summary>Section</summary>

> [!IMPORTANT]
> Throughout this release, use the exact Go version from `go.mod` for generation and builds. Rerun this in every shell and after every branch switch: `export GOTOOLCHAIN="go$(awk '$1 == "go" {print $2}' go.mod)"`
<!-- agent:
- A newer installed Go does not downgrade and can generate code that fails CI.
-->

<!--{{if ne .NetworkUpgrade ""}}-->
- [ ] Make sure all [Lotus dependencies are updated to the correct versions for the network upgrade](https://github.com/filecoin-project/lotus/blob/master/documentation/misc/Update_Dependencies_Lotus.md)
   - Link to Lotus PR:
- [ ] Rename the `Xx` placeholder for nv{{.NetworkUpgrade}} to the upgrade's announced codename (see the scope discussion linked in Meta) before the first RC, so the first release that schedules the upgrade uses its final name.
   - Link to Lotus PR:
   <!-- agent:
   - The rename covers `UpgradeXxHeight`, `LOTUS_XX_HEIGHT` and `LOTUS_DISABLE_XX`; `UpgradeXxHeight` is also a field in the `StateGetNetworkParams` response. Follow https://github.com/filecoin-project/lotus/pull/13748.
   - Run `make gen` afterwards to regenerate the API docs and OpenRPC schemas.
   - The skeleton usually ships in earlier releases, so the rename breaks `StateGetNetworkParams` clients: give the PR a `!` title and a `## Release note` block naming the old and new field and environment variables (see https://github.com/filecoin-project/lotus/pull/14121).
   - Leave the placeholder instructions in `documentation/misc/Building_a_network_skeleton.md` unchanged.
   - Target the branch holding the network upgrade work (for example `feat/nvXX`) if it hasn't merged to `master` yet.
   -->
- [ ] Set the nv{{.NetworkUpgrade}} Calibration upgrade epoch (from the scope discussion linked in Meta) in `build/buildconstants/params_calibnet.go` before the RC that Calibration upgrades with, and list that PR under that RC's dependencies above.
   - Link to Lotus PR:
   <!-- agent:
   - Check the epoch against the announced UTC time: Calibration's genesis is 1667326380 (2022-11-01T18:13:00Z) with 30-second epochs, so `date -u -r $((1667326380 + EPOCH*30))` on macOS (`date -u -d @...` on Linux) must print it.
   - Replace the `UpgradeHeightUnscheduled` placeholder and its comment with the epoch and a `// YYYY-MM-DDTHH:MM:SSZ` comment, like the earlier upgrades in that file. The epoch must be greater than the previous upgrade's (`chain/stmgr/forks.go` rejects heights that don't strictly increase).
   - Build and test with `-tags=calibnet` (for example `go test -tags=calibnet ./build/... ./chain/stmgr/...`); CI tests run only the default mainnet configuration, and the Docker workflow's calibnet image build runs only for PRs to `master` and release branches.
   - Precedents: https://github.com/filecoin-project/lotus/pull/13809 (nv29) and https://github.com/filecoin-project/lotus/pull/14120 (nv30).
   -->
<!--{{end}}-->
- [ ] Open a PR with title `chore(release): v{{.Tag}} release process improvements` for improving future releases. It covers [RELEASE_ISSUE_TEMPLATE.md](https://github.com/filecoin-project/lotus/blob/master/documentation/misc/RELEASE_ISSUE_TEMPLATE.md) and anything else that would make the release process better, such as `cmd/release`, the `Makefile` or CI.
   - Link to PR:
   - Open this as a draft PR and use it to collect release-process improvements discovered while running this checklist.
   - Suggested branch: `chore/release-v{{.Tag}}-process-improvements`
   - This will get merged in a `Post-Release` step.
<!--{{if eq .Level "patch"}}-->
<!--  {{if contains "Node" .Type}}-->
<!--    {{if .BaseTag}}-->
- [ ] Fork a new `release/v{{.Tag}}` branch from the `v{{.BaseTag}}` tag (not `master`) and make any further release-related changes to this branch.
   - Suggested commands:
      ```sh
      git fetch origin --tags
      git push origin v{{.BaseTag}}^{commit}:refs/heads/release/v{{.Tag}}
      git ls-remote --heads origin release/v{{.Tag}}
      ```
<!--    {{else}}-->
- [ ] Fork a new `release/v{{.Tag}}` branch from the `master` branch and make any further release-related changes to this branch.
   - For regular releases, use `origin/master` after confirming every {{.FirstReleaseTarget}} dependency above has landed.
   - Suggested commands:
      ```sh
      git fetch origin master --tags
      git push origin origin/master:refs/heads/release/v{{.Tag}}
      git ls-remote --heads origin release/v{{.Tag}}
      ```
   - Note: For critical security patches, fork a new branch from the last stable `release/vX.Y.x` to expedite the release process.
<!--    {{end}}-->
<!--  {{end}}-->
<!--  {{if contains "Miner" .Type}}-->
<!--    {{if and .BaseTag (contains "Node" .Type)}}-->
- [ ] Fork a new `release/miner/v{{.Tag}}` branch from the same `v{{.BaseTag}}` node tag as the node release branch (not `master`) and make any further release-related changes to this branch.
   - A combined release shares one source base, so do not assume a miner tag exists at the same version.
   - Suggested commands:
      ```sh
      git fetch origin --tags
      git push origin v{{.BaseTag}}^{commit}:refs/heads/release/miner/v{{.Tag}}
      git ls-remote --heads origin release/miner/v{{.Tag}}
      ```
<!--    {{else if .BaseTag}}-->
- [ ] Fork a new `release/miner/v{{.Tag}}` branch from the `miner/v{{.BaseTag}}` tag (not `master`) and make any further release-related changes to this branch.
   - Suggested commands:
      ```sh
      git fetch origin --tags
      git push origin miner/v{{.BaseTag}}^{commit}:refs/heads/release/miner/v{{.Tag}}
      git ls-remote --heads origin release/miner/v{{.Tag}}
      ```
<!--    {{else}}-->
- [ ] Fork a new `release/miner/v{{.Tag}}` branch from the `master` branch and make any further release-related changes to this branch.
   - For regular releases, use `origin/master` after confirming every {{.FirstReleaseTarget}} dependency above has landed.
   - Suggested commands:
      ```sh
      git fetch origin master --tags
      git push origin origin/master:refs/heads/release/miner/v{{.Tag}}
      git ls-remote --heads origin release/miner/v{{.Tag}}
      ```
   - Note: For critical security patches, fork a new branch from the last stable `release/vX.Y.x` to expedite the release process.
<!--    {{end}}-->
<!--  {{end}}-->
<!--{{end}}-->
<!--{{if eq .Level "minor"}}-->
<!--  {{if contains "Node" .Type}}-->
- [ ] Fork a new `release/v{{.Tag}}` branch from `master` and make any further release-related changes to this branch.
   - For regular releases, use `origin/master` after confirming every {{.FirstReleaseTarget}} dependency above has landed.
   - Suggested commands:
      ```sh
      git fetch origin master --tags
      git push origin origin/master:refs/heads/release/v{{.Tag}}
      git ls-remote --heads origin release/v{{.Tag}}
      ```
<!--  {{end}}-->
<!--  {{if contains "Miner" .Type}}-->
- [ ] Fork a new `release/miner/v{{.Tag}}` branch from `master` and make any further release-related changes to this branch.
   - For regular releases, use `origin/master` after confirming every {{.FirstReleaseTarget}} dependency above has landed.
   - Suggested commands:
      ```sh
      git fetch origin master --tags
      git push origin origin/master:refs/heads/release/miner/v{{.Tag}}
      git ls-remote --heads origin release/miner/v{{.Tag}}
      ```
<!--  {{end}}-->
<!--{{end}}-->
<!--{{if ne .Level "patch"}}-->
- `master` branch version string updates
   - [ ] Bump the version(s) in `build/version.go` to `v{{.NextTag}}-dev`.
<!--{{  if contains "Node" .Type}}-->
      - Ensure to update `NodeBuildVersion`
<!--{{  end}}-->
<!--{{  if contains "Miner" .Type}}-->
      - Ensure to update `MinerBuildVersion`
<!--{{  end}}-->
   - [ ] Run `make gen && make docsgen-cli` before committing changes.
   - [ ] Create a PR with title `build: update Lotus {{.Type}} version to v{{.NextTag}}-dev in master`
     - Link to PR:
   - [ ] Merge PR
<!--{{end}}-->
</details>

## RCs
<!--{{if .NoRCRelease}}-->
<details>
  <summary>Section</summary>

- Skipped. This release issue uses the no-RC flow for a release with no related network upgrade.
- If release-owner review finds risk that needs soak time, regenerate or edit this issue with `--release-flow=rc`.

</details>

<!--{{end}}-->
<!--{{range $target := .ReleaseTargets}}-->
<!--  {{$stable := eq $target "Stable Release"}}-->
<!--  {{$tagSuffix := ""}}-->
<!--  {{if not $stable}}{{$tagSuffix = printf "-%s" $target}}{{end}}-->
<!--  {{if $stable}}-->
## Stable Release
<details>
  <summary>Section</summary>
<!--  {{else}}-->
### {{$target}}
<details>
  <summary>Section</summary>
<!--  {{end}}-->

> [!IMPORTANT]
> Make changes through PRs that target the release branch; never push to it directly.
<!--  {{if contains "Node" $.Type}}-->
> Node branch: `release/v{{$.Tag}}`
<!--  {{end}}-->
<!--  {{if contains "Miner" $.Type}}-->
> Miner branch: `release/miner/v{{$.Tag}}`
<!--  {{end}}-->

#### Release blockers and backports for {{$target}}
- [ ] All explicitly tracked items from `Dependencies for releases` have landed
<!--  {{if and $stable $.NoRCRelease (not $.BaseTag)}}-->
- No additional backport PR is needed because this no-RC release branch was created from `origin/master` after all included dependencies landed.
   <!-- agent:
   - If a wanted change merges to `master` after the branch was cut and the release branch has no commits of its own yet, fast-forward the release branch to `origin/master` (`git push origin origin/master:refs/heads/release/vX.Y.Z`) instead of opening a backport PR. Check first with `git merge-base --is-ancestor origin/release/vX.Y.Z origin/master`; it must not need a force push.
   -->
<!--  {{else if or $.BaseTag (ne $target "rc1")}}-->
<!--  {{if $stable}}-->
- [ ] Account for every unresolved `release/backport` item: included in this release, intentionally deferred and linked below, or no longer a blocker.
   - Deferred items:
<!--  {{end}}-->
- [ ] Backported [everything with the "backport" label](https://github.com/filecoin-project/lotus/issues?q=label%3Arelease%2Fbackport+)
- [ ] Create a PR with title `build: backport changes for {{$.Type}} v{{$.Tag}}{{$tagSuffix}}`
   - Link to PR:
- [ ] Rebase-merge the backport PR.
   <!-- agent:
   - Rebase, not squash: each backported commit should stay traceable to its master PR.
   - Cherry-pick each labelled PR's squash commit from master with `git cherry-pick -x`, oldest first.
   - Each cherry-pick keeps its master PR's `(#N)` subject, which is how `changelog generate` lists it in the release PR.
   - Drop any `CHANGELOG.md` hunks a cherry-pick brings along; the release PR generates this release's section. Published sections must stay identical to their tags, e.g. `diff <(git show PREVIOUS_TAG:CHANGELOG.md | sed -n '/^# .*PREVIOUS_VERSION /,$p') <(sed -n '/^# .*PREVIOUS_VERSION /,$p' CHANGELOG.md)`.
   - Call out any non-trivial conflict resolution in the PR body.
<!--  {{if $.BaseTag}}-->
   - The release branch runs the base release's `.github/workflows/release.yml` and `cmd/release`, not master's. Check `git log v{{$.BaseTag}}..origin/master -- .github/workflows/release.yml cmd/release scripts/generate-checksums.sh` and label any release-tooling fixes `release/backport` too.
   - A labelled PR that is already in the base release cherry-picks as empty; skip it and note it in the PR body.
<!--  {{end}}-->
   - If the release PR already exists, rebase it onto the updated release branch after this merges. Keep the release PR based on the release branch, not on the backport branch: the Release workflow only runs for PRs into `release/v*` and `release/miner/v*`.
   - Land later fixes as another small backport PR, not in the release PR.
   -->
- [ ] Remove the "backport" label from all backported PRs (no ["backport" issues](https://github.com/filecoin-project/lotus/issues?q=label%3Arelease%2Fbackport+))
<!--  {{end}}-->

#### Release PR for {{$target}}
- [ ] Update the version string(s) in `build/version.go` to `{{$.Tag}}{{$tagSuffix}}` (without a leading `v`).
<!--  {{if contains "Node" $.Type}}-->
    - Change `NodeBuildVersion` to `{{$.Tag}}{{$tagSuffix}}`
<!--  {{end}}-->
<!--  {{if contains "Miner" $.Type}}-->
    - Change `MinerBuildVersion` to `{{$.Tag}}{{$tagSuffix}}`
<!--  {{end}}-->
    - The release tags include the leading `v`; the values in `build/version.go` do not.
<!--  {{if and (contains "Node" $.Type) (contains "Miner" $.Type)}}-->
    - If the release branches still point at the same commit, one PR that updates both version strings is expected. If the branches diverge later, add/link one PR per branch here.
<!--  {{end}}-->
- [ ] Run `make clean && make deps` so FFI is rebuilt for the pinned submodule commit.
   <!-- agent:
   - Stale make stamps can silently skip the FFI rebuild.
   - `git submodule status extern/filecoin-ffi` must show no leading `+`, `-` or `U`.
   - After committing, build each release binary and confirm `--version` reports the intended version with no `.dirty` suffix.
   -->
- [ ] Run `make gen && make docsgen-cli` to generate documentation
- [ ] Create a draft PR with title `build: release Lotus {{$.Type}} v{{$.Tag}}{{$tagSuffix}}`
   - Link to PR:
   - Opening a PR will trigger a CI run that will build assets, create a draft GitHub release, and attach the assets.
- [ ] Changelog prep
   - [ ] Generate the dated `# {{$.Type}} v{{$.Tag}}{{$tagSuffix}} / {date}` section with `go run ./cmd/release changelog generate --type <!--{{if eq $.Type "Node and Miner"}}-->both<!--{{else if eq $.Type "Node"}}-->node<!--{{else}}-->miner<!--{{end}}--> --tag {{$.Tag}}{{$tagSuffix}}` on the release branch, and commit it to the release PR.
      <!-- agent:
      - Fetch tags first (`git fetch origin --tags`). It reads PRs from GitHub with `GITHUB_TOKEN`, or the `gh` CLI's token.
      - It writes Notable Changes (upgrade warnings first: PRs with `!` or `release-note/upgrade-warning`; then PRs with `release-note/highlight` or a `## Release note` block), then the compare links with a collapsed list of every PR merged since the previous stable tag, then the Contributors table. It skips PRs already linked from released sections. Each RC and the stable section list everything since the previous stable release.
      - Read its warnings: commits without a `(#N)` PR number are not listed.
      - Commit the script output unedited, then put all hand edits in one separate editorial commit, so a reviewer can see exactly what changed against the raw output. Squash later edits into that commit rather than stacking more. After a `--force` rerun, repeat the same pair of commits.
      - It also warns about each PR it skips because another section links it. That's normal for a backport already released, but a line added to a published section on `master` hides that PR from this release. If the line isn't in that section at its tag (`git show TAG:CHANGELOG.md`), and neither the PR's commit nor a backport of it is in the tag (`git log TAG --grep='#N'`), the line never shipped: delete it in its own commit and rerun with `--force`, and make the same deletion in the changelog copy-back PR to `master`.
      - When a change needs a missing upgrade warning, get the wording approved, then have a maintainer add the `release-note/upgrade-warning` label and a `## Release note` block to the merged PR and rerun with `--force`, so the warning comes from the PR rather than a hand edit. A warning spanning several PRs still needs a hand edit to merge them.
      - It looks up every commit in the range on GitHub, so it fails with `422 No commit found for SHA` while the release PR's own commits are unpushed. Pass `--to origin/<release branch>` to stop at the pushed branch tip.
      - It stops if it can't read a PR from GitHub, or if a PR's title or description was last changed after merge by someone without write access, since the changelog only trusts post-merge edits from maintainers. Check each PR it lists: a maintainer either accepts the change by editing the flagged title or description (any small edit makes them its latest editor) or reverts it, then rerun.
      - After more backports land, rerun with `--force` to regenerate the section. That discards hand edits, so redo them afterwards.
      - Never edit historical sections, except to delete a line for a change that never shipped in that release, as described above.
<!--      {{if eq $.Type "Node and Miner"}}-->
      - Node and miner can have different previous tags (for example `v1.38.2` and `miner/v1.38.0`). The section gets one compare link per project, and its PRs and Contributors come from the node range.
<!--      {{end}}-->
      -->
<!--{{if eq $.Level "patch"}}-->
   - [ ] Confirm this is still a patch release. Patch releases only contain backwards-compatible changes, so if an upgrade warning breaks an API, command or other behaviour, ask the release owner whether to move to a minor release ([policy](https://github.com/filecoin-project/lotus/blob/master/LOTUS_RELEASE_FLOW.md#adopted-conventions)).
      <!-- agent: check this as soon as the generated section exists, before editing it. Moving to a minor release later means new release branches, a regenerated changelog and issue, and a new CI run. -->
<!--{{end}}-->
   - [ ] Write a short summary under the header, review Notable Changes, and check for missed upgrade warnings.
      <!-- agent:
      - Start from the generated text. PR authors and maintainers already reviewed it, so keep it unless something is clearly wrong. Aim for the smallest possible diff, and don't reword entries for style or add detail because it's accurate.
      - Summary: one or two sentences on what the release is for and who should upgrade, in the style of earlier sections. This is the only edit to make without asking.
      - Clearly wrong means a factual error in an entry, or a missing upgrade warning for a change that will break operators on upgrade. Fix these in the editorial commit, keep them short (what changed and the action to take), and say why in the PR description.
      - Everything else is a recommendation, not an edit. Give the release owner a list of what you'd add, drop or reword, each with why it matters to operators or downstream developers and the evidence for it (PR, code, or what you tested). Apply only what they approve.
      - To build that list, read the PRs in the full list (titles, descriptions and diffs). Flag PRs not marked as upgrade warnings that remove or rename commands, flags, APIs, config or metrics, change defaults, permissions or limits, raise the minimum Go version, or otherwise need operator action. Also flag titles that misdescribe what changed for users. Any new upgrade warning needs its author or a maintainer to confirm.
      - Check each upgrade warning's operator instructions against the code, not only whether a warning is missing. Every config key, value and format it names must parse, and following it must leave a node that starts: read the config types in `node/config/`, the startup checks in `node/builder*.go`, and the modules they wire (for example `node/modules/lp2p/`). Also look for existing configurations the change breaks that the warning doesn't mention, such as a setting turned off while a dependent setting now defaults on. Report a wrong or incomplete instruction to the release owner with the fix; once the author or a maintainer approves the wording, a maintainer updates the PR's `## Release note` block, you rerun with `--force` as above, and then redo the editorial commit.
      - Optionally, ask an independent reviewer, such as a separate agent session, to check the section against the PRs and the code, including the instructions in existing upgrade warnings. It returns findings to the release owner as recommendations in the same form and doesn't edit the section. Check its claims against the code before repeating them.
      -->
   - [ ] After pushing CHANGELOG edits, check the draft GitHub release body. Every Release workflow run regenerates it from `CHANGELOG.md`, so fix the text there, not on GitHub.
      <!-- agent:
      - TAG is `v{{$.Tag}}{{$tagSuffix}}` for node and `miner/v{{$.Tag}}{{$tagSuffix}}` for miner.
      - View with `gh release view TAG --repo filecoin-project/lotus --json body -q .body`.
      - The workflow uses the CHANGELOG section whose header has this project's name and the version, so keep the header format above.
      - Publishing fails, leaving a draft, if no section with content matches.
      -->
   - [ ] Perform editorial review (e.g., callout breaking changes, new features, FIPs, actor bundles)
<!--  {{if ne $.NetworkUpgrade ""}}-->
      <!-- agent:
      - Take FIP titles and scope from https://github.com/filecoin-project/FIPs; do not infer them.
      - Take migration durations from the mainnet benchmark comment for nv{{$.NetworkUpgrade}} in https://github.com/filecoin-project/lotus/issues/12432, and link that comment directly.
      - Compare with the previous network upgrade's CHANGELOG entry for wording and context.
      - If there are no benchmark numbers yet, leave a clearly marked TODO; never invent durations.
      - Recompute the upgrade epoch's time-zone link (World Time Buddy) for this release; never copy an earlier one.
      - World Time Buddy URLs need `sln=H-H+1` in the query string, where H is the UTC hour containing the epoch's timestamp; the page returns 500 without it.
      -->
<!--    {{if $stable}}-->
   - [ ] (network upgrade) Ensure the Mainnet upgrade epoch is specified.
<!--    {{else}}-->
   - [ ] (network upgrade) Specify whether the Calibration or Mainnet upgrade epoch has been specified or not yet.
      - Example where these weren't specified yet: [PR #12169](https://github.com/filecoin-project/lotus/pull/12169)
<!--    {{end}}-->
<!--  {{end}}-->
   - [ ] Read the generator's warnings: add any commit without a PR number that users would care about, and check that each skipped PR really shipped in the section linking it.
<!--  {{if $.BaseTag}}-->
<!--    {{if eq $.Type "Node and Miner"}}-->
      - PREVIOUS_TAG for node is the base release `v{{$.BaseTag}}`. For miner it is the latest stable miner tag, which may be older: `git tag -l 'miner/v*' | grep -v '-' | sort -V -r | head -n 1`. Review miner history from that tag, accounting for node fixes already in the `v{{$.BaseTag}}` source base.
<!--    {{else if contains "Node" $.Type}}-->
      - PREVIOUS_TAG is the base release `v{{$.BaseTag}}`.
<!--    {{else}}-->
      - PREVIOUS_TAG is the base release `miner/v{{$.BaseTag}}`.
<!--    {{end}}-->
      - Every commit in `git log --oneline --graph PREVIOUS_TAG..HEAD` should be a backported fix or a release commit; compare against the `release/backport` PRs rather than everything merged into master.
<!--  {{end}}-->
   - [ ] Update the PR with the commit(s) made to the CHANGELOG
<!--  {{if $stable}}-->
- [ ] Confirm the release PR CI is green, including release asset generation.
- [ ] Confirm the release owner approves publishing this stable release.
- [ ] Confirm any security-advisory staging needed for this release has an owner and follows [policy](https://github.com/filecoin-project/lotus/blob/master/LOTUS_RELEASE_FLOW.md#security-fix-policy).
<!--  {{end}}-->
- [ ] Mark the PR "ready for review" (non-draft)
- [ ] Confirm the release PR has the required approving maintainer review(s).
- [ ] Squash-merge the PR
   - Merging the PR will trigger a CI run that will build assets, attach the assets to the GitHub release, publish the GitHub release, and create the corresponding git tag.
- [ ] Wait for the post-merge Release workflow to finish, then verify each published release.
   <!-- agent:
   - TAG is `v{{$.Tag}}{{$tagSuffix}}` for node and `miner/v{{$.Tag}}{{$tagSuffix}}` for miner; inspect with `gh release view TAG --repo filecoin-project/lotus --json isDraft,isPrerelease,body,assets,targetCommitish`.
   - Body: the output of `go run ./cmd/release changelog-section --project PROJECT --tag TAG`.
   - Flags: not a draft; prerelease only for RCs; the node stable release is marked latest.
   - Tag: `git rev-list -n 1 TAG` is the squash-merge commit on the release branch.
   - Assets: the Linux amd64 and macOS arm64 archives plus their checksum files are attached.
   - Checksums: use a fresh directory for each tag. From that directory, download its archives and checksum files with `gh release download TAG --repo filecoin-project/lotus --pattern '*.tar.gz' --pattern '*.sha512' --dir dist` and run `shasum -a 512 -c dist/*.sha512`. Published checksum files name `dist/ARCHIVE`, so preserve that layout. Repeat for each published release.
   -->
<!--  {{if and (contains "Node" $.Type) (contains "Miner" $.Type)}}-->
- [ ] Fast-forward `release/miner/v{{$.Tag}}` to the node release commit, then check both releases again.
   <!-- agent:
   - `git fetch origin release/v{{$.Tag}} release/miner/v{{$.Tag}}`
   - `git merge-base --is-ancestor origin/release/miner/v{{$.Tag}} origin/release/v{{$.Tag}} && git push origin origin/release/v{{$.Tag}}:refs/heads/release/miner/v{{$.Tag}}`
   - If the ancestry check fails, reconcile through a PR; never force-push.
   -->
<!--  {{end}}-->
- [ ] Update `Estimated shipping date` table
- [ ] Comment on this issue announcing the release:
   - Link to issue comment:

#### Testing for {{$target}}

> [!NOTE]
> Link to any special steps for testing releases beyond ensuring CI is green. Steps can be inlined here or tracked elsewhere.

</details>

<!--{{end}}-->
## Post-Release
<details>
  <summary>Section</summary>

- [ ] Open a PR against `master` that copies the final stable CHANGELOG entry from the release branch. Title it `chore(release): copy v{{.Tag}} changelog back to master`
   - Link to PR:
<!--{{if contains "Node" .Type}}-->
   - Node source branch: `release/v{{.Tag}}`
<!--{{end}}-->
<!--{{if contains "Miner" .Type}}-->
   - Miner source branch: `release/miner/v{{.Tag}}`
<!--{{end}}-->
   - Change only `CHANGELOG.md`, and copy only the final stable entry; RC entries stay on the release branch.
   <!-- agent:
   - Release commits also bump versions and generated files, so do not cherry-pick them.
   - Extract the diff with `git diff RELEASE_COMMIT^ RELEASE_COMMIT -- CHANGELOG.md` and apply it with `git apply --3way`.
   - Put the entry above the newest section on master. Later `changelog generate` runs on master skip the PRs it links, so they are not listed as new again.
   - Confirm the diff touches only `CHANGELOG.md`, with no version rollback and no duplicate release heading.
   -->
- [ ] Finish updating/merging the release process improvements PR from `Release Setup` with any improvements determined from this latest release iteration.
- [ ] Review and approve the auto-generated PR in [lotus-docs](https://github.com/filecoin-project/lotus-docs/pulls) that updates the latest Lotus version information.
   - The PR comes from a daily schedule; to get it sooner, run [Bump Lotus Version](https://github.com/filecoin-project/lotus-docs/actions/workflows/update-version.yml).
   <!-- agent:
   - `gh workflow run update-version.yml --repo filecoin-project/lotus-docs`
   -->
- [ ] Review and approve the auto-generated PR in [homebrew-lotus](https://github.com/filecoin-project/homebrew-lotus/pulls) that updates the homebrew to the latest Lotus version.
   - Check the asset URLs, and compute the SHA-256 checksums from the published archives yourself.
   - The PR comes from a daily schedule; to get it sooner, run [Bump Lotus Version](https://github.com/filecoin-project/homebrew-lotus/actions/workflows/update-version.yml).
   <!-- agent:
   - `gh workflow run update-version.yml --repo filecoin-project/homebrew-lotus`
   - Check each formula this release updates: `Formula/lotus.rb` for node and `Formula/lotus-miner.rb` for miner.
   - Download that project's archives: `gh release download v{{.Tag}} --repo filecoin-project/lotus --pattern '*.tar.gz'` for node, and `gh release download miner/v{{.Tag}} --repo filecoin-project/lotus --pattern '*.tar.gz'` for miner.
   - Run `shasum -a 256 *.tar.gz` and compare with the `url` and `sha256` lines in `gh pr diff PR_NUMBER --repo filecoin-project/homebrew-lotus`.
   -->
- [ ] Stage any security advisories for future publishing per [policy](https://github.com/filecoin-project/lotus/blob/master/LOTUS_RELEASE_FLOW.md#security-fix-policy).
</details>

# Contributors

See the final release notes!

# Do you have questions?

Leave a comment in this ticket!

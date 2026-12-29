# Changelog

All notable changes to the **Nomos** deterministic engineering substrate (Apache 2.0) are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html). Precompiled static binaries (`CGO_ENABLED=0`) and SHA-256 `checksums.txt` manifests are published on [GitHub Releases](https://github.com/mgantlett/nomos/releases).

> **Upgrade / Zero-Install Trial:** `nomos update --check --json` · `npx @mgantlett/nomos xray . --json` · `uvx nomos-cli xray . --json`

---

## [v4.50.6] - 2026-12-29

> Backports pure-Go Blood and Rattle AI-native dialect X-Ray scanning, calibrates cold zero-config X-Ray sensors for near-zero false positives across wild repositories, and sharpens attested release-sink causality on the `v4.50.x` maintenance line.

### Verification & X-Ray
- **Pure-Go Blood (`.blood`) and Rattle (`.rt`) dialect scanning** - Adds zero-CGO structural X-Ray scanning for Blood and Rattle sources with contract-block skipping, `.core.antt` build-artifact exclusion, and `package.blood` workspace unit-root resolution while preserving the 12 core production languages (`INT-2901`, `SUB-5042`).
- **Cold X-Ray high-confidence calibration & `xraycwe` AST scanner** - Replaces whole-file SQL regexes in cold X-Ray scans with exact-line AST and call-site CWE detection (`?`, `$1`, `:name`, and `@name` bind-parameter awareness), counts verified credential tokens without workstation path false positives, skips unlinked prose backtick path guesses, and demotes visible Markdown install snippets and declarative `direnv` `.envrc` files to non-penalizing advisories (`INT-2896`, `SUB-5036`, `INT-2898`, `SUB-5038`).
- **Shared Markdown front-end & agent-surface role split** - Unifies Markdown parsing in `core/workspace/mddoc`, separates repository agent control configs from `SKILL.md` and `PERSONA.md` catalogues, and tightens host-path, JS `child_process.exec`, polymorphic no-op callback, and one-shot loop-header precision (`INT-2892`, `SUB-5030`).

### CLI, Governance & Packaging
- **Attested-HEAD release-sink causality** - Allows pure `git push` under post-verification external-read session taint when `HEAD` still matches an unmodified `refs/notes/nomos/releases` Golden Commit (`INT-2892`, `SUB-5030`).
- **58-gate packaging & MCP icon alignment** - Synchronizes 58-gate counts, Mechanical Owl MCP registry branding, and launcher package metadata across distribution manifests (`INT-2843`, `SUB-4975`).

---

## [v4.50.5] - 2026-12-22

> Brings polyglot X-Ray precision fixes, bounded worst-first file:line scorecard samples, registry discovery metadata, and structured chore card hydration to the `v4.50.x` maintenance line.

### Verification & X-Ray
- **Worst-first diversified `signal_samples` in X-Ray** - Emits bounded `file:line` sample citations across scorecard categories so reviewers jump directly to the highest-severity findings (`INT-2806`, `SUB-4874`).
- **Polyglot SQL, lock, loop, and lifetime hardening** - Tightens false-positive suppression across SQL builders, lock lifetimes, loop heuristics, and multiline string-iterator `.find()` chains (`SUB-4949`, `SUB-4953`).
- **Rust RAII `MutexGuard`, non-HTTP fetch, and `Option` combinator precision** - Avoids flagging scoped Rust `MutexGuard` drops, non-HTTP helper calls, and safe `Option` combinators during `nomos verify` and `nomos xray` (`SUB-4955`).

### CLI, Governance & Packaging
- **Structured chore task cards on 2PC sync** - Backfills `## Scope & Context`, `## Acceptance Criteria`, and `## Verification` sections onto placeholder chore task cards when `nomos task sync` completes (`SUB-4946`).
- **Release maintenance branch push guard** - Resolves symbolic `HEAD` for `release/*` maintenance branches inside the `pre-push` trunk guard while continuing to block direct feature-branch pushes to `main` (`SUB-4946`).
- **Registry discovery & README clarity** - Refreshes symptom keywords, earned-delegation README framing, and VS Code 58-gate metadata across npm, PyPI, AUR, and MCP registry manifests (`SUB-4877`, `SUB-4882`).

---

## [v4.50.4] - 2026-12-20

> Eliminates Unicode supply-chain false positives on legitimate text sanitizers, sharpens Rust workspace X-Ray accuracy, and speeds up cross-file verification.

### Verification & X-Ray
- **Attack-physics Unicode Trojan-Source detection** - Rewrote the Unicode scanner (`ASC-UNI-01`) to flag covert bidirectional and invisible injection payloads while exempting explicit zero-width sanitizer tables and strip maps in application code (`SUB-4835`, `SUB-4858`).
- **Rust crate topology & dead-code precision** - Calibrated workspace crate import resolution and never-called symbol coverage in `nomos xray` and `nomos verify` (`INT-2800`, `SUB-4856`).
- **Faster inter-procedural route & consumer checks** - Reduced cross-package call-graph latency and tightened Information-Flow Control (IFC) hook enforcement (`SUB-4856`, `SUB-4858`).
- **Windows drive-path preservation in `git -C` targets** - Preserves Windows drive backslashes in attested cross-repo `git -C` push targets (`SUB-4860`).
- *Internal CI & benchmark maintenance (`SUB-4833`).*

---

## [v4.50.3] - 2026-12-19

> Sharpens polyglot X-Ray topology accuracy across 12 languages and separates legitimate repo-local agent hooks from supply-chain alerts.

### Verification & X-Ray
- **4-layer file-role & X-Ray topology precision** - Unified file-role classification and unpacked multiline map/struct literals across `nomos verify` and `nomos xray` (`INT-2791`, `SUB-4818`, `SUB-4820`).
- **Polyglot calibration & clone detection** - Tuned nested skill links, worker URLs, polyglot test paths, magic-key checks, and 12-language shingle clone detection (`SUB-4810`).
- **Reduced false positives on tokens & library roots** - Refined npm token matching, test and comment path checks, abstract stubs, library roots, and auxiliary debt scoring (`SUB-4812`).
- **Accurate agent-hook supply-chain alerts** - Distinguished legitimate repo-local coding-agent hooks from hostile supply-chain payloads and exempted zero-width normalizers (`SUB-4816`).

---

## [v4.50.2] - 2026-12-19

> Calibrates 12-language brownfield polyglot gates, tightens Python suppression detection, and honors configured default branches in pre-commit guards.

### Verification & Quality Gates
- **12-language brownfield ratchet calibration** - Tuned Day-0 baseline envelopes and PSR-12 PHP signatures across the polyglot corpus (`INT-2782`, `SUB-4778`).
- **Polyglot corpus & 4ms benchmark ratchet** - Enrolled the 12-language AST corpus command and 4ms benchmark ceiling in `nomos.yaml` (`INT-2784`).
- **Python `pyright: ignore` suppression check** - Extended the suppression-escape detector to catch unreasoned `pyright: ignore` pragmas (`SUB-4780`).
- **Local chore hydration & generated-file exclusions** - Refined commit-message hydration, Unicode Day-0 baseline pins, and generated-file skipping (`INT-2786`, `SUB-4789`).

### Workspace & Hooks
- **Configured `default_branch` in pre-commit guard** - Pre-commit hooks now honor `nomos.yaml` `default_branch` and VS Code settings (`SUB-4800`).

---

## [v4.50.1] - 2026-12-17

> Hardens GitHub Copilot CLI and OpenCode onboarding, closes cross-platform AST edge cases, and enforces gofmt and anti-gaming Go hygiene.

### Verification & Polyglot AST
- **Go formatting & anti-gaming hygiene pass** - Added `gofmt`, vertical declaration spacing, wrapper-burst, and boilerplate-docstring checks across `nomos verify` (`INT-2750`, `SUB-4725`).
- **Wild-OSS AST calibration** - Tuned Go comma-ok assertions, Unicode verification fixtures, `OnceLock` loop checks, typing/example stubs, and benign magic strings (`SUB-4715`).
- **Semicolon-free JS/TS signature parsing** - Switched the polyglot parser to a delimiter body walker for semicolon-free JS/TS and default-object signatures (`SUB-4709`).
- **Fail-closed traversal & polyglot fixes** - Closed container `WalkTargetFiles` fail-open gaps, anti-shim test coverage, Ruby single-line methods, Java `SuppressWarnings`, and Windows `JAVA_HOME` detection (`SUB-4723`, `SUB-4724`).

### CLI & Agent Hooks
- **Copilot CLI, OpenCode & git-plumbing guards** - Registered Copilot `trustedFolders`, guarded tracked `settings.json` on handshake, rejected root cwd fallbacks, and blocked git ref-rewrite bypasses (`INT-2747`, `SUB-4713`, `SUB-4718`).
- **Clean home directories without Copilot CLI** - Skipped creating `~/.copilot` when Copilot CLI is not installed (`SUB-4727`).

---

## [v4.50.0] - 2026-12-16

> Ships 4-ring supply-chain defense across all 8 coding agents with Day-0 SHA-256 pinning, control-plane escalation locks, and post-merge quarantine.

### Security & Verification
- **Ring 1 agent-ingress gate & SHA-256 pinning** - Detects unpinned hooks across 8 coding agents, `folderOpen` tasks, devcontainer `initializeCommand`, OpenCode plugins, credential redirects, `autoApprove` bypasses, and hidden BiDi/GlassWorm Unicode (`INT-2726`, `SUB-4683`, `SUB-4687`).
- **Covert instruction loader scanner (`ASC-INS-01`)** - Flags hidden shell loaders in agent instruction files (visible text and HTML comments) and weights ingress risks into X-Ray scores (`INT-2731`, `SUB-4693`).
- **JSONC & symlink hardening** - Added pure-Go JSONC stripping, `.mcp.json` `headersHelper` checks, workspace-root symlink anchoring, and `GIT_DIR` scrubbing in Git ingress hooks (`SUB-4688`).
- **Auto-pin Day-0 agent configs on init** - Writes `nomos.baseline.json` automatically during `nomos init` when existing agent manifests require SHA-256 pinning (`SUB-4690`).

### Workspace & Agent Hooks
- **Ring 2 control-plane self-escalation lock** - Prompts (`ask`) in Branch Guard mode and hard-blocks (`deny`) in strict mode or `SUB-*` worktrees against edits to governance hooks and configs (`INT-2727`, `SUB-4684`).
- **Ring 3 `git-ingress` quarantine & Ring 4 taint** - Installs `.user`-preserving `post-merge` and `post-checkout` hooks for diff-scoped ingress checks with opt-in quarantine and `SessionStart` taint (`INT-2728`, `SUB-4685`).
- **Windows NTFS hook idempotency** - Skips POSIX exec-bit checks on Windows and downgrades mislabeled `feat(...)` commit prefixes on test-only diffs (`SUB-4702`).
- *Internal CI, red-team & packaging maintenance (`INT-2733`, `INT-2735`, `SUB-4695`, `SUB-4698`).*

---

## [v4.49.1] - 2026-12-16

> Fixes Windows parallel cleanroom packaging so prebuilt binaries stage reliably during release verification.

### Release & Packaging
- **Windows release binary staging** - Stages `nomos.exe` consistently ahead of parallel Windows cleanroom verification checks (`SUB-4678`).

---

## [v4.49.0] - 2026-12-16

> Adds 7-day passive shadow audit mode, dependency slopsquatting defense, turnkey polyglot boundary presets, and multi-agent discipline scorecards.

### Security, Supply Chain & Verification
- **Dependency mass & slopsquatting gate** - Offline manifest checks (`go.mod`, `package.json`, `pyproject.toml`, `Cargo.toml`) enforce net-new budgets, version pinning, SPDX allowlists, and Damerau-Levenshtein slopsquatting detection (`INT-2710`, `SUB-4653`).
- **Turnkey polyglot boundary presets** - Declarative Law 4 schema and route boundary presets configured directly in `nomos.yaml` (`INT-2711`, `SUB-4654`).
- **Inter-procedural net-new blast radius** - Tracks callee-to-caller ripple impact across inter-procedural physics checks (`SUB-4674`).
- **7-day passive shadow audit (`nomos init --shadow`)** - Logs counterfactual hook and pre-commit blocks without halting work, reporting a 7-day bleed-rate digest in `nomos status` (`INT-2709`, `SUB-4652`).

### CLI, Scorecards & Agent Hooks
- **Multi-agent discipline scorecard** - Emits per-agent first-pass yield and shim interception scorecards in terminal, JSON, and SVG formats (`INT-2712`, `SUB-4655`).
- **Shield effectiveness across status, MCP & PR proofs** - Surfaces pre-review catches and memory deflections in `nomos handshake`, Git Notes, `nomos status --badge-svg`, MCP `nomos://shield`, and `action.yml` outputs (`INT-2708`, `INT-2715`, `INT-2719`, `SUB-4651`, `SUB-4658`, `SUB-4663`).
- **Day-0 onboarding & forge-aware CI** - Honors repo-local `core.hooksPath`, preserves tracked `AGENTS.md`/`CLAUDE.md` in stealth mode, detects GitHub vs GitLab remotes, and parses Copilot CLI `tool_result.text_result_for_llm` payloads (`INT-2720`, `SUB-4645`, `SUB-4665`, `SUB-4671`).
- **Root discovery, symlinks & task promotion** - Fixed relative root discovery, unblocked `BLOCKED` auto-promotion on sync, and macOS/Windows 8.3 path canonicalization (`SUB-4633`, `SUB-4637`).

### Documentation & Packaging
- **58-gate alignment across docs & packages** - Updated `README.md`, `CAPABILITIES.md`, VS Code, AUR, npm, PyPI, `action.yml`, `CITATION.cff`, `flake.nix`, and `SKILL.md` to 58 gates (`INT-2692`, `INT-2694`, `INT-2703`, `SUB-4613`, `SUB-4621`, `SUB-4623`, `SUB-4667`).
- *Internal CI, E2E & template maintenance (`INT-2696`, `INT-2724`, `SUB-4625`, `SUB-4628`, `SUB-4672`).*

---

## [v4.48.0] - 2026-12-15

> Reorganizes CLI help around 5 composable building blocks, adds zero-dependency receipt verification, and introduces horizontal-packing readability checks.

### CLI, Receipts & Readability
- **5-block root help & visible MCP** - Groups `nomos --help` into 5 clear blocks with a Zero-Init status card, non-worktree hints, and 3-locale `llms.txt` parity (`INT-2677`, `SUB-4587`).
- **Zero-dependency PR receipt verifier** - Added pure-stdlib `pkg/receipt` verification and `nomos verify --check-receipt` for offline CI attestation (`INT-2676`, `SUB-4586`).
- **Horizontal-packing readability gate** - Flags overly dense single-line packing on net-new Go, polyglot, Svelte, and CSS edits (`INT-2674`, `SUB-4584`).
- **X-Ray magic-string & CSS stylesheet limits** - Attributes magic-string clusters in X-Ray hotspots and enforces orphan CSS reachability with a 1,200-LOC stylesheet cap (`INT-2669`, `INT-2681`, `SUB-4578`, `SUB-4597`).

### Documentation & Onboarding
- **Composable building-blocks README & safer prompts** - Reframed en/pl/pt-BR READMEs around 5 building blocks, portable `nomos verify --pr` receipts, and explicit human approval before `nomos init` mutates hooks (`INT-2675`, `INT-2678`, `SUB-4592`).
- *Internal CI & package maintenance (`SUB-4571`, `SUB-4596`).*

---

## [v4.47.0] - 2026-12-14

> Open-Core executable runbook drift verifier and Pareto autotuning ratchet; Chronological session dialogue, subagent role linking, tool outputs, and configurable event limit.

### Intent & Specifications
- **Align README Hero Terminal SVG with Austere CLI Typography** - Removed the 5-stop hot-pink `#f472b6` title gradient (`brandTitleGrad`), 4-stop purple `horizonRule` gradients, and `#c084fc` radial glow (`INT-2666`).
- **Promote animated blinking Nomos owl emblem to README masthead** - Adopt the 24fps 8-bit alpha animated Nomos cybernetic owl emblem on the README masthead for crisp light and dark theme rendering while retaining `nomos_logo.png` (`INT-2652`).
- **Document ERR_DRIFTED_REFERENCE, ERR_CORRECTNESS_GATE_FAILED, and ERR_NO_PARETO_GAIN in Section 4.23** (`INT-2640`).
- **Replace merged README crest with Z2 Nomos icon and transparent SophiaLabs footer glyph** (`INT-2630`).
- **Add ThresholdOverrideRule and CustomGateConfig Go struct blocks to SSoT spec** (`INT-2618`).
- **Mirror ThresholdOverrides, ProbeSeverities, CustomGates, AllowedPlugins, and PatternProperties in SSoT specs** (`INT-2616`).

### CLI, Distribution & Hooks
- **Report Boundary-Suppressed Plugins Clearly in EnrichMissingPluginError** - Improved `EnrichMissingPluginError` in `substrate/cli/root.go` and `substrate/cli/help_render.go` so invoking an external plugin command suppressed by the active repository's `nomos.yaml` (`governance.boundary.prohibited_commands` or `allowed_plugins`) reports the boundary policy suppression explicitly instead of suggesting the plugin (`SUB-4565`).
- **Refine CLI Lipgloss Theme to Austere Systems Typography** - Replaced per-character RGB hero and divider gradients in `RenderBrandTitle` and `UiRule` with flat bold high-contrast headers (`UiHeaderStyle`) and a single muted slate hairline (`UiRuleStyle`) (`SUB-4563`).
- **Filter Windows plugins to executable extensions and fix cross-OS plugin shims** - Windows plugin discovery restricts to .exe/.cmd/.bat and TestPluginDiscoveryWithAllowlistAndProtocolEnv passes on Windows and Unix (`SUB-4545`).

### Verification & Quality Gates
- **Implement Open-Core executable runbook drift verifier and Pareto autotuning ratchet** (`INT-2639`, `SUB-4525`).

### Configuration & Workspace
- **Add `threshold_overrides`, `probe_severities`, `custom_gates`, and plugin protocol v1** (`INT-2615`, `SUB-4487`).

### Task, Memory & Session
- **Chronological session dialogue, subagent role linking, tool outputs, and configurable event limit** - Sort session events chronologically including MODEL_REPLY and tool outputs, link `invoke_subagent` conversationId+Role deterministically, align turn counts, and expose GetSessionDetailWithOptions (`INT-2625`, `SUB-4501`).

### Release & Packaging
- **Align Official MCP Registry `server.json` description with 58 DoD gates** (`SUB-4519`).
- **Update VS Code extension icon to Z2 macro visor N1 owl** (`SUB-4508`).

---

## [v4.46.1] - 2026-12-11

> Parallelize polyglot Software Physics corpus passes and add O(1) regex pre-guards; Use standalone high-contrast N1 owl head for VS Code extension icon.

### Intent & Specifications
- **Size up merged SophiaLabs-Nomos crest header in README** (`INT-2603`).
- **Promote merged SophiaLabs-Nomos crest to `nomos_logo.png` and README header** (`INT-2600`).

### Verification & Quality Gates
- **Revert unpushed v4.46.1 pin prep and scope SinkEffect union to equal-hop ties** (`INT-2611`, `SUB-4481`).
- **Make interproc call-effect propagation deterministic and cap partial X-Ray coverage at 99%** (`SUB-4476`).
- **Parallelize polyglot Software Physics corpus passes and add O(1) regex pre-guards** (`SUB-4475`).

### Release & Packaging
- **Use standalone high-contrast N1 owl head for VS Code extension icon** (`SUB-4456`).
- **Sync merged SophiaLabs-Nomos crest into VS Code extension icon** (`SUB-4453`).

---

## [v4.46.0] - 2026-12-11

> Promote 52 -> 58 pure-Go probes with 6 12-language 3rd-order inter-procedural physics engines; Sync machined owl icon into VS Code extension media.

### Intent & Specifications
- **Align machined owl brand mark and 58-probe v1.5 hero blueprint in intent assets** (`INT-2598`).

### Verification & Quality Gates
- **Promote 52 -> 58 pure-Go probes with 6 12-language 3rd-order inter-procedural physics engines** - Implement verify/interproc 6 probes across 12 languages, register 58/58 gates, wire xray + baseline, pass 58/58 DoD gates and 0/100 Grade A (`INT-2591`, `SUB-4433`).
- **Exempt async fan-out, deadline/turn loops, and CIDR checks in `loop_amplification`** - ScanCorpusLoopAmplifications exempts goroutine/Promise fan-out, Go deadline and causal turn loops, and O(1) CIDR Contains(ip) (`INT-2579`, `SUB-4413`).
- **Require non-empty SQL args on Query() and exempt daemon ticker and retry loops in `loop_amplification`** - 0-arg url.Query() and daemon/retry loops exempt while preserving all 12-language SQL/HTTP/regex/quadratic tests and 52/52 gates (`INT-2578`, `SUB-4411`).
- **Refine JS/TS string lookup, toggle-flag state entropy, baseline exclude, SvelteKit/Vite roots, and hexagonal dark-matter mediation** - Refine loop string receivers, 2-token lifecycle poles, baseline exclude, SvelteKit/Vite roots, and hexagonal dark-matter mediation (`INT-2574`, `SUB-4406`).

### Release & Packaging
- **Sync machined owl icon into VS Code extension media** (`SUB-4448`).
- **Recognize custom WebSocket frame reader loops as event pumps** (`SUB-4442`).
- **Calibrate WaitGroup disjoint slots, URL.Query args, and select event loops** - Calibrate WaitGroup disjoint slots, Query handles, polyglot callback depth, and read-vs-webhook loop I/O (`SUB-4439`).
- **Preserve `temporal_compat` contracts across subpackage mitosis and subdir xray** - Subpackage relocation of `wire_dto`, `cli_flag`, and `sqlite_schema` contracts produces 0 false positives and subdir xray resolves git root cleanly while genuine removals still fail closed (`SUB-4425`).

---

## [v4.45.0] - 2026-12-10

> `stability_gradient`, local Git-tag `temporal_compat`, Dark Matter X-Ray, CapBAC pacing, and Mneme pruning; Align `README.md` to 52 probes and Software Physics X-Ray signals.

### Intent & Specifications
- **Align 12-language PHP parity and pure-Go polyast across specs and open-core docs** - All nomos intent specs and root open-core docs reflect 12-language PHP parity and pure-Go polyast with zero 11-language or Tree-sitter drift (`INT-2530`).

### Verification & Quality Gates
- **Fix verify --range trunk diff scoping and diff-scoped net-new physics ratchet** - Honors CommitRange in ResolveDiffScope on trunk baseline, ratchets pre-existing physics findings on diff-scoped runs, renames all 16 wave/unstuffed/v424 files to permanent domain names, and detects temporal plan-wave/part/ext shard filenames across 12 languages (`INT-2570`, `SUB-4397`).
- **Implement `stability_gradient`, local Git-tag `temporal_compat`, Dark Matter X-Ray, CapBAC pacing, and Mneme pruning** - Completes Open-Core Software Physics Wave 2B by adding 12-language `stability_gradient` and local Git `temporal_compat` gates (52 total probes), <2s historical Git co-change Dark Matter in xray/physics/radar, single-seat CapBAC high-FanIn bedrock verification pacing (`INT-2554`, `SUB-4369`).
- **Implement 12-language `flow_causality` and `error_conservation` bulkhead gates** - Implement first-class 12-language `flow_causality` and `error_conservation` gates in polyast, astdebt, xray, and `gates_architecture.go` (50 clean 1:1 probes across the 21 Cells), plus automatic Crown-to-Leaf Spine-vs-Leaf bulkhead verification and optional bulkhead: true schema (`INT-2553`, `SUB-4368`).
- **Implement 12-language `loop_amplification` and `state_entropy` gates across polyast and xray** - Implement first-class `loop_amplification` (`cell_1_1`) and `state_entropy` (`cell_4_1`) gates across all 12 supported polyast languages with transitive call-graph loop sink resolution, structural boolean+nullable state-soup analysis, Day-0 brownfield ratchets, fast-file radar integration, and <2s (`INT-2552`, `SUB-4367`).
- **Un-stuff `cwe_sinks`, `package_mass`, `structural_clones`, and `design_slop` into first-class probes** - Promote `cwe_sinks`, `package_mass`, `structural_clones`, and `design_slop` out of secret, `max_file_loc`, and `cognitive_debt` into first-class registered gates inside `matrix.go` and `pipeline.go` (46 clean 1:1 probes across the 21 Cells), align IPLeakGate Law 5 (`INT-2551`, `SUB-4366`).

### Task, Memory & Session
- **Add PHP test suffixes to scope oracle and deterministic 12-language doc parity guard** - Scope_oracle recognizes *Test.php and *_test.php, substrate comments reflect 12 languages, and contract tests fail closed on 11-language or Tree-sitter doc drift (`SUB-4339`).

### Release & Packaging
- **Align `README.md` to 52 probes and Software Physics X-Ray signals** - Updates `README.md` 21-cell probe matrix and active DoD gate counts from 42 to 52 and documents Software Physics X-Ray signals while preserving historical benchmark citations (`SUB-4384`).
- **Render Physics Signals in Gen2 CLI xray terminal output** - Aligns Gen2 Lipgloss CLI xray output with xray.FormatTerminal so loop amplification, state entropy, flow causality, error conservation, inverted gravity, temporal drift, and dark matter signals appear directly in terminal runs (`SUB-4375`).
- **Refine Go hybrid topology, documented error discards, and never-coverage precision** (`SUB-4352`).

---

## [v4.44.0] - 2026-12-08

> 12-language PHP parity, JS AST spans, unified reachability, and X-Ray coverage guard; SafeGitCommand and PreToolUse git boundaries.

### Verification & Quality Gates
- **12-language PHP parity, JS AST spans, unified reachability, and X-Ray coverage guard** - 42/42 nomos verify gates pass and PHP+JS Roundcube-shaped + Elixir unsupported-primary parity tests pass (`INT-2527`, `SUB-4329`).
- **Honor governance excludes for CWE sink checks in SecretGate** - Skip ScanRatchetedCWELeaks on governance.quality_gates.exclude paths and compiled static bundles in SecretGate while preserving full-tree credential token scanning (`SUB-4322`).
- **Add ratcheted CWE backdoor sinks and entrypoint reachability** - DetectPolyglotCWESinks and ScanRatchetedCWELeaks flag net-new CWE-295 disabled TLS, CWE-78 dynamic shell interpolation, and CWE-522 direct host credential-store reads across Go, Python, JS/TS, and Rust with 0 false positives on Nomos itself (`INT-2522`, `SUB-4317`).

### Configuration & Workspace
- **Allow actions/checkout v6 /github/runner_temp credential include** - Permit actions/checkout@v6 Linux container mount alias /github/runner_temp/git-credentials-*.config when RUNNER_TEMP is active while keeping external git config includes fail-closed (`SUB-4323`).
- **Validate bare git repos via structure and core.bare config** - Allow SafeGitCommand bare-repo queries on non-*.git directories initialized via git init --bare when objects/pack, refs/heads, refs/tags, and core.bare=true are verified without core.worktree, while rejecting planted worktree traps (`SUB-4321`).
- **Allow runner temp git credentials include and align xray UI** - Permit actions/checkout RUNNER_TEMP git-credentials-*.config includes while keeping external include confinement fail-closed, and surface Xray entrypoint-to-sink reachability across TUI, MCP App, SARIF, and VS Code (`INT-2523`, `SUB-4319`).
- **Harden SafeGitCommand and PreToolUse git boundaries** - SafeGitCommand pins core.fsmonitor=false and diff.external=, pins core.hooksPath=/dev/null on non-lifecycle subcommands, neutralizes repo-local filter.*/diff.*/sshCommand/gitProxy/credential.helper across confined [include] files up to depth 4, and appends --no-ext-diff --no-textconv on diff/diff-tree/log/show (`INT-2521`, `SUB-4316`).

### Release & Packaging
- **Guard container-sandbox PreToolUse against prompt-argv self-SIGKILL** (`INT-2526`, `SUB-4326`).
- **Clear magic-string clusters and embedded .tmpl dust false positive** - Extract subTaskKeyPrefix in intentlint, add isStr type guard in `nomos.ts.tmpl`, ignore JS typeof primitives in magic-string scan, and treat embedded .tmpl scaffolds as standalone entrypoints (`INT-2520`, `SUB-4313`).
- **Replace Shields.io pills with repo-local SVG badges** - Replace all 4 Shields.io pills in `README.md` with repo-local .github/badges/*.svg files to eliminate GitHub Camo and Shields.io outages (`SUB-4311`).

---

## [v4.43.0] - 2026-12-07

> Add Brazilian Portuguese (pt-br) open-core localization; Fix polyast TS/Svelte wrapped header statement bleed, non-Go range verify skip, and EDIT verify receipt caching.

### Intent & Specifications
- **Switch Page 0 Mermaid topology to 4-row flowchart TB with subgraph-level links** (`INT-2510`).
- **Redesign Page 0 Mermaid topology into aligned 4-column flowchart LR** (`INT-2508`).
- **Define open-core multi-language i18n contract and Polish technical glossary** (`INT-2482`).

### Verification & Quality Gates
- **Fix polyast TS/Svelte wrapped header statement bleed, non-Go range verify skip, and EDIT verify receipt caching** - Fix polyast TS/Svelte statement bleed into JSDoc headers, skip Go suite on non-Go/attested --range pushes, and persist passing EDIT-phase verify receipts (`SUB-4295`).
- **Add `single_line_boolean_golf` anti-Goodhart delta check** (`INT-2495`, `SUB-4261`).
- **Surface net-new cross-file `phantom_wire_key` collisions introduced by new Go JSON tags in diff scope** - Surface cross-file `phantom_wire_key` collisions from new Go JSON tags and isolate NOMOS_PLUGINS_ROOT in doc parity test (`SUB-4219`).

### Release & Packaging
- **Decompose resolveLocalBinary in packaging/vscode/lib/binary.js below max cyclomatic complexity** - Decompose resolveLocalBinary into focused helpers so full-repo release verification passes 42/42 (`SUB-4299`).
- **Add accountability-over-turn-1-speed trade-off note to README** - Add accountability-over-turn-1-speed trade-off callout under 3-Step Tonight Ramp in README (`SUB-4294`).
- **Lead agent setup with zero-pipe launchers and document PM-fleet local verifier mode** - Prioritize zero-pipe agent launchers in README, `SKILL.md`, and llms.txt SSoT and document silent-verifier mode for external PM/worktree fleets (`SUB-4285`).
- **Tighten open-core README for austere developer-first posture** (`SUB-4281`).
- **Add Brazilian Portuguese (pt-br) open-core localization** - `Intent/i18n/glossary.pt-br.yaml` defines cleanroom Brazilian Portuguese glossary and plural rules (`INT-2488`, `SUB-4240`).
- **Implement open-core i18n substrate, locale config, I18nParity check, and Polish (pl) Day-0 localization** - Implement open-core multi-language core/i18n, locale schema parity, ContractParityGate i18n check, Day-0 Polish CLI, and `README.pl.md` (`INT-2483`, `SUB-4222`).

---

## [v4.42.0] - 2026-12-03

> Zero-SaaS Git-Ref Distributed Task Claims, Cross-Harness HandoffCapsule & Lease Takeover, and Ambient Peer-Claim Radar; CoordinationConfig SSoT & SafeGitCommandContext.

### Intent & Specifications
- **Document distributed task claims, handoff, and takeover CLI surface** (`INT-2466`).
- **Open-Core Git-Ref Claims, HandoffCapsule Takeover, and Peer Radar** - Updated `intent/architecture/specs/task_lifecycle_cli_spec.md` with `INV-TSK-007` (zero-SaaS `refs/nomos/claims/<KEY>` atomic CAS transport, automatic `start`/`chore`/`sync`/`abort` claim lifecycle in distributed mode, explicit `nomos task claim`, `handoff`, and `takeover` verbs, multi-seat key allocation, fail-closed write policy with `--offline` (`INT-2449`, `SUB-4183`).

### CLI, Distribution & Hooks
- **Avoid dumping raw walkthrough markdown into sync commit rationale** - Prevent nomos task sync -F from dumping raw walkthrough markdown or duplicating bullets in commit bodies (`SUB-4189`).
- **Ambient Peer-Claim Radar in Handshake, Physics, and Hooks** - Implemented 0ms local-cache peer-claim and low-TTL advisories in `substrate/cli/hookcmd/peer_claim_radar.go` and `peer_claim_radar_test.go`, wired into `EvaluatePostToolHook` (`[Nomos Fleet Claim Advisory]` and `[Nomos Lease TTL Advisory]` in `cmd_hook_post.go`) and opt-in fail-closed `EvaluatePreToolHookWithProfile` lockouts when `coordination.collision_policy (`INT-2461`, `SUB-4168`).
- **Fault-Tolerant Cross-Harness HandoffCapsule and Lease Takeover** - Implemented and `handoff_test.go` providing `HandoffClaim` (WIP snapshotting via `git write-tree` + `git commit-tree` pushed to non-branch `refs/nomos/handoffs/<KEY>`, publishing `HandoffCapsule` with diagnostics, remaining CapBAC budget, and failed hypotheses inside `refs/nomos/claims/<KEY>` with status `HANDED_OFF`) (`INT-2460`, `SUB-4167`).
- **Zero-SaaS Git-Ref Distributed Task Claims & TTL Heartbeats** - Implemented (`types.go`, `store.go`, `claims_test.go`) providing zero-SaaS distributed task claims stored under `refs/nomos/claims/<KEY>` with atomic `git push --force-with-lease` CAS, Law 5 path scrubbing (`ScrubScopePaths`), TTL heartbeat expiration/renewal (`ClaimEnvelope`, `AcquireClaim`, `RenewClaim`, `ReleaseClaim`), and distributed (`INT-2459`, `SUB-4166`).

### Configuration & Workspace
- **Add CoordinationConfig SSoT, `nomos.schema.json` parity, and SafeGitCommandContext** - CoordinationConfig defaults, validation, and JSON Schema Draft 2020-12 parity verified (`INT-2458`, `SUB-4183`).

### Task, Memory & Session
- **Guard live hook session ledger from unisolated temp test runs** (`SUB-4187`).
- **Resolve relative worktrees/ paths in hook session ledger** - Resolve relative worktrees/ paths emitted by Codex `apply_patch` hooks (`SUB-4186`).
- **Universal Hook Session Ledger, Subagent Rollup, and Nomos-Owned Metadata** - All 8 frontier coding agents record canonical hook session heartbeats, bounded event ring buffers, and verify-backed GateBlocked state (`INT-2454`, `SUB-4180`).

### Release & Packaging
- **Register missing remote task record locally before minting takeover CapBAC lease** (`SUB-4191`).
- **Remove tracked Python bytecode caches and ignore __pycache__** (`SUB-4185`).
- **Route managed launcher archive downloads through sophialabs.ca/dl with GitHub checksums and fallback** (`INT-2456`, `SUB-4182`).

---

## [v4.41.0] - 2026-12-02

> Auto-arm surface gates, n/a telemetry, handshake graduation ladder, and trunk IFC sanitization; Align README, llms.txt, CLI help, and packaging copy from 42 AST gates to 42 deterministic quality gates.

### Verification & Quality Gates
- **Auto-arm surface gates, n/a telemetry, handshake graduation ladder, and trunk IFC sanitization** - Auto-arm `infra_ingress` and real `ui_anti_mask` gates, split n/a vs disabled sensor telemetry, add handshake graduation ladder, and sanitize trunk IFC taint on sync (`INT-2453`, `SUB-4174`).

### Release & Packaging
- **Align README, llms.txt, CLI help, and packaging copy from 42 AST gates to 42 deterministic quality gates** (`SUB-4173`).
- **Replace stale Nomos hook matchers on sync while preserving custom hooks** (`SUB-4164`).
- **Skip go/build constraint-excluded packages in Go Merkle cache expansion** (`SUB-4158`).

---

## [v4.40.0] - 2026-12-02

> Support atomic coupled two-plane sync via nomos task sync --pair; Add federated sibling-consumer impact radar and ghost worktree auto-pruning.

### Intent & Specifications
- **Document VerifyContext.SkipPlaneSeparationForCoupledUnion in traceability spec** (`INT-2442`).
- **Align HandshakeEvent and WorkspaceImpactReport struct fields in specs** - Align HandshakeEvent GhostWorktrees and WorkspaceImpactReport FederatedImpacts structs (`INT-2441`).
- **Add FederatedConsumers field to `go_ssot_and_json_schema_spec.md`** (`INT-2440`).

### CLI, Distribution & Hooks
- **Support atomic coupled two-plane sync via nomos task sync --pair** - Coupled `nomos.yaml` + Go SSoT threshold additions land in one atomic --pair sync without 3-step chicken-and-egg tasks (`INT-2430`, `SUB-4118`).
- **Carry forward verified Git tree receipts across nomos task sync** - Zero duplicate 42-gate re-execution during nomos task sync when working tree matches pre-verified receipt (`INT-2426`, `SUB-4114`).

### Verification & Quality Gates
- **Enforce target-language AST gates on embedded templates and AST-symbol test migration audit** - Oversized (>400 LOC) or any-typed .ts.tmpl/.py.tmpl/.sh.tmpl templates fail nomos verify pre-commit before scaffolding (`INT-2428`, `SUB-4116`).
- **Add per-package Merkle test cache and EDIT vs SYNC suite tiering in GoToolchainGate** - Unchanged Go packages reuse verified Merkle test receipts in under 4s during EDIT phase (`INT-2427`, `SUB-4115`).

### Release & Packaging
- **Add federated sibling-consumer impact radar and ghost worktree auto-pruning** - Nomos verify --impact flags downstream consumer breakage when exported paths, templates, or Go symbols move (`INT-2429`, `SUB-4117`).

---

## [v4.39.4] - 2026-12-01

> Attach ComplexitySummary, TrivialWrappers, and WrapperBurstFiles to XrayReport for CLI/JSON/Web X-Ray parity; Add 11-language NPath, cognitive/nesting/exit metrics, anti-hill-climbing wrapper detection, and fast xray --functions readout.

### Verification & Quality Gates
- **Add 11-language NPath, cognitive/nesting/exit metrics, anti-hill-climbing wrapper detection, and fast xray --functions readout** - Polyast computes Cognitive, MaxNesting, NPath, Exits, and TrivialWrapper across 11 languages; nomos xray --functions [paths...] emits compact <4KB table + JSON; opt-in max_npath/block_trivial_wrappers in `nomos.yaml` and PostToolUse radar (`INT-2435`, `SUB-4143`).

### Release & Packaging
- **Attach ComplexitySummary, TrivialWrappers, and WrapperBurstFiles to XrayReport for CLI/JSON/Web X-Ray parity** - XrayReport includes ComplexitySummary, TrivialWrappers, and WrapperBurstFiles populated in ScanRepository with zero extra file reads and rendered in CLI/JSON output (`INT-2436`, `SUB-4144`).

---

## [v4.39.3] - 2026-12-01

> Resolve Python, Ruby, JVM, C#, and C/C++ polyglot topology and test-project precision across all 11 languages.

### Release & Packaging
- **Resolve Python, Ruby, JVM, C#, and C/C++ polyglot topology and test-project precision across all 11 languages** (`SUB-4137`).

---

## [v4.39.2] - 2026-12-01

> Resolve JS/TS workspace package imports and add deterministic precision and parity tests.

### Release & Packaging
- **Resolve JS/TS workspace package imports and add deterministic precision and parity tests** - Resolve JS/TS workspace package imports, align vscope dir exclusions, and add precision/parity test suite (`SUB-4131`).

---

## [v4.39.1] - 2026-12-01

> Scope container shell mutation tracking to current command diff and handle heredoc behavioral runs; Filter generated files, stories/fixtures/tests dust, and calibrate monorepo hangover score.

### CLI, Distribution & Hooks
- **Scope container shell mutation tracking to current command diff and handle heredoc behavioral runs** (`SUB-4126`).

### Release & Packaging
- **Filter generated files, stories/fixtures/tests dust, and calibrate monorepo hangover score** (`SUB-4122`).

---

## [v4.39.0] - 2026-12-01

> Refactor astdebt below 4.7k LOC, eliminate all *_helpers.go shards, and arm MaxPackageLOC + Type-3 shingle + inline-eval gates; Add first-class OpenCode v2 plugin support with context, tool, and idle synthetic hooks.

### Intent & Specifications
- **Lock `max_package_loc` to 5000 in root `nomos.yaml`** (`INT-2424`).
- **Restore --codex and --windsurf CLI flag tokens in `task_lifecycle_cli_spec.md`** (`INT-2410`).

### CLI, Distribution & Hooks
- **Dynamically resolve plain object default export under OpenCode v2 runtime while preserving v1 function exports** - Detect `@opencode/plugin` host module at load time so OpenCode v2 receives a plain {id, setup} object default export (passing Effect Schema) while OpenCode 1.x sees only callable function exports (`INT-2432`, `SUB-4120`).
- **Attach OpenCode v2 id and setup onto callable NomosGovernancePlugin default export** - Export only callable function exports from `nomos.ts` with attached v2 id and setup so OpenCode 1.19.6 and v2 both pass cleanroom probes (`INT-2425`, `SUB-4113`).
- **Replace any type-escapes and compress `nomos.ts.tmpl` under 385 LOC** - Eliminate TypeScript any escapes in `nomos.ts.tmpl` and keep rendered `.opencode/plugins/nomos.ts` under 385 LOC (`INT-2423`, `SUB-4112`).
- **Add first-class OpenCode v2 plugin support with context, tool, and idle synthetic hooks** (`INT-2423`, `SUB-4110`).

### Verification & Quality Gates
- **Centralize vscope gate outcome helpers and consolidate verify and cli below 5k LOC** - Consolidate verify and cli packages below 5,000 LOC with shared vscope gate helpers and unified verify receipt caching (`INT-2417`, `SUB-4102`).
- **Add canonical vscope.ResolveDiffScope SSoT, migrate repo-wide sensors, and enforce 42-gate `verify_scope=diff` meta-test** - Add vscope.ResolveDiffScope, migrate taxonomy_jaccard/orphan_fixtures/primitive_shadowing/package_cohesion/boundary_wire_drift and any fall-open gates, and verify TestAllPipelineGatesHonorVerifyScopeDiff (`TC-TS-28`) (`INT-2415`, `SUB-4097`).
- **Add intra-package cohesion and docstring singularity gate and re-home CLI and verify splinters** - Implement ScanPackageCohesionViolations in verify/sensorsummary wired into MaxFileLOCGate, fold 11 splinter packages into cohesive domain packages (cli/initcmd, cli/taskcmd, cli/inspectcmd, cli/hookcmd/shellguard, verify/polygate, verify/prproof, verify/sensorsummary), unify verify receipt caches, and deduplicate all package docstrings (`INT-2411`, `SUB-4091`).
- **Add ScanCorePrimitiveShadowing gate** - Add ScanCorePrimitiveShadowing gate, unify 5 POSIX shell lexers into core/capbac, and collapse IDE hook installers + 5 .sh scripts into AgentProviderSpec + `nomos-hook.sh` (`INT-2409`, `SUB-4090`).
- **Add Composite-Set Jaccard taxonomy sensor and unify workspace skip-dir and corpus cache** - Composite-Set Jaccard sensor detects >=3 production files sharing >=4 domain literals with Jaccard >= 0.50 and supports brownfield ratcheting (`INT-2408`, `SUB-4089`).
- **Support JS and TS regex literals in polyast delimiter stripping** - Strip JS and TS regex literals before delimiter balance scanning (`SUB-4086`).
- **Migrate treesitter to pure-Go polyast and add** - Github.com/tetratelabs/wazero and synthetic WASM/.scm files are completely removed and verify/treesitter is migrated to verify/polyast (`INT-2406`, `SUB-4083`).

### Task, Memory & Session
- **Deduplicate gate-classifier** - Compress intent/assets raster weight by ~90%, archive pre-v4.30 CHANGELOG entries, refresh `llms.txt/CAPABILITIES.md`, consolidate mem/session boilerplate, and enforce compiled doc-surface parity (`INT-2413`, `SUB-4094`).

### Release & Packaging
- **Refactor astdebt below 4.7k LOC, eliminate all *_helpers.go shards, and arm MaxPackageLOC + Type-3 shingle + inline-eval gates** - Refactor astdebt below 4,700 LOC and <= 14 files, eliminate all 6 remaining *_helpers.go files, and ship MaxPackageLOC, DetectNearCloneShingles (`TC-TS-29`), dump-shard ban (`TC-TS-30`), and ScanInlineScriptGolf (`TC-TS-31`) with 0 full-repo violations (`INT-2422`, `SUB-4109`).
- **Consolidate MCP/capabilities descriptors below 4.5k LOC and eliminate `brain_common.go`** - Consolidate inspectcmd MCP and capabilities files onto declarative tables below 4,500 LOC and <= 14 files, and rename/fold `session/brain_common.go` (`INT-2421`, `SUB-4108`).
- **Collapse polyglot toolchain runners, coverage evaluators, and ratchet helpers below 5k LOC** - Unify polyglot runner, coverage, and ratchet files onto PolyglotToolchainSpec, eliminate `brownfield_ratchet_helpers.go` and `common.go`, and drive polygate below 4,700 LOC and <= 14 files (`INT-2420`, `SUB-4106`).
- **Unify 8-vendor HookProtocolCodec, eliminate `cmd_hook_helpers.go`, and consolidate hookcmd below 5k LOC** - Unify 8-vendor hook envelope/response codec in shellguard, move hull helpers to handshake, eliminate `cmd_hook_helpers.go`, and drive hookcmd below 4,800 LOC and <= 15 files (`INT-2419`, `SUB-4105`).
- **Add NOMOS_CONTAINER_SANDBOX parity** - Declarative SandboxPolicy.DeniedPackages replaces hardcoded game-solver list; NOMOS_CONTAINER_SANDBOX=1 env parity across hooks and OpenCode plugin; <5ms pure-Go Container Runtime Handshake on uninitialized containers; container-scoped HookSessionTrace, 12/20/22 Read-Spiral, unredirected & guard, Exit 137/124 diagnostics (`INT-2416`, `SUB-4101`).
- **Block external game solver installs** - Block external game solver installs and cap runaway Bash timeouts against remaining budget (`INT-2412`, `SUB-4092`).
- **Prune unused wazero dependency from substrate go.mod and go.sum** (`SUB-4085`).

---

## [v4.38.0] - 2026-11-30

> Add Instruction/Skill Drift Scanner, Workaround & Chesterton's-Fence Comment Hygiene, and 3-Step Tonight Ramp; Honor `go_build_tags` during substrate binary recompile.

### CLI, Distribution & Hooks
- **Auto-seal touched `spec_digests` on late-arriving INT twin sync when SUB twin is already DONE** (`SUB-4055`).

### Verification & Quality Gates
- **Add fail-closed test-deletion approval gate and PR Proof surfacing** - Add fail-closed test-deletion approval gate, whole-suite and padding-proof case deletion guards, polyglot assertion erosion parity, and PR Proof TestDeletionAudit surfacing (`TC-AGT-14`, `TC-PR-04`) (`INT-2394`, `SUB-4044`).

### Configuration & Workspace
- **Honor `go_build_tags` during substrate binary recompile** - Honor `go_build_tags` during substrate binary recompile and export NOMOS_RECOMPILED_TARGETS/NOMOS_RECOMPILED_BUILD_TAGS to post-sync scripts (`TC-SYNC-026`) (`INT-2396`, `SUB-4048`).

### Release & Packaging
- **Render Instruction Drift, Untracked Workarounds, and 3-Step Tonight Ramp in TUI xray card** (`SUB-4074`).
- **Add Instruction/Skill Drift Scanner, Workaround & Chesterton's-Fence Comment Hygiene, and 3-Step Tonight Ramp** - Nomos xray scans `CLAUDE.md`, `AGENTS.md`, `SKILL.md`, .cursor/rules/*.mdc, and .claude/commands/*.md for dead paths, missing scripts, and dead file#Symbol refs (<=6 HangoverScore pts) (`INT-2404`, `SUB-4073`).
- **Fix Rust workspace topology resolution (pub(crate) mod, 2018+ stem subdirs, path/include, super/crate symbols, tests/ classification)** - Resolve Rust pub(crate) mod, 2018+ stem subdirs, path/include, Cargo workspaces, examples, and tests/ classification (`SUB-4071`).

---

## [v4.37.0] - 2026-11-29

> Add three-tier `ask_first_paths`, negative forbid-paths denylist, task write roles, chore lock-tests, and pre-tool shell write parity; Add Never-to-sensor coverage audit in xray and diff-ratcheted test assertion weakening guard.

### Intent & Specifications
- **Document --codex and --windsurf CLI flags in `task_lifecycle_cli_spec`** - Document --codex and --windsurf CLI flags on nomos hook install (`INT-2381`).

### CLI, Distribution & Hooks
- **Honor inline conventional sync prefix and default** (`SUB-4037`).
- **Bump SQLite schema `user_version` to 6 and render Never Coverage in xray TUI** (`INT-2389`, `SUB-4034`).
- **Add three-tier `ask_first_paths`, negative forbid-paths denylist, task write roles, chore lock-tests, and pre-tool shell write parity** - Ask_first_paths emits PreToolUse ask decisions, `exclude_scope_paths` and task roles enforce write boundaries, chore supports --lock-tests, and shell write commands enforce worktree fences with `TC-TSK-25`, `TC-TSK-26`, and `TC-TSK-27` verified (`INT-2388`, `SUB-4033`).
- **Fix Codex `apply_patch` `tool_input.command` parsing and SessionStart hookSpecificOutput.additionalContext across Claude, Codex, Gemini, and VS Code** (`SUB-4024`).
- **Fix Windows 4KB os.Pipe deadlock in captureStdoutRun and pipe PowerShell stdin in VS Code hook** - Drain os.Pipe concurrently in captureStdoutRun and forward PowerShell stdin into VS Code hook (`SUB-4020`).
- **Fix final 6 macOS and Windows cross-OS CI regressions (XDG_CACHE_HOME, canonical hygiene root, Windows containerguard, CRLF script drift)** - Honor XDG_CACHE_HOME in capbac/diag/treesitter caches, canonicalize hygiene root, support Windows backslash paths in containerguard, and normalize CRLF script drift (`SUB-4018`).
- **Fix macOS and Windows cross-OS hook, path, SQLite, and CI smoke matrix regressions** - Resolve macOS /var/folders, symlink, Windows backslash, SQLite handle leak, and CI cross-platform smoke regressions (`SUB-4013`).
- **Add Codex CLI and Windsurf Cascade native hooks plus multi-OS CI matrix** - Native codex (`.codex/hooks.json`) and windsurf (`.windsurf/hooks.json` + exit code 2 deny) adapters wired into init, hook install, stealth, and drift plus macOS/Windows CI smoke and PR extension tests (`INT-2380`, `SUB-4011`).

### Verification & Quality Gates
- **Add Never-to-sensor coverage audit in xray and diff-ratcheted test assertion weakening guard** - Xray.ScanNeverCoverage audits prose Never rules against active sensors and AntiShimGate rejects net test assertion weakening with `TC-XRAY-05` and `TC-AGT-13` verified (`INT-2387`, `SUB-4032`).

### Task, Memory & Session
- **Add read-time stale and drifted file-reference grounding and dated recall to Nomos Mneme** - Add read-time `stale_reference` and `drifted_reference` file grounding, 0.5x all-absent ranking demotion, handshake dead-path axiom annotation, and dated nomos mem recall output (`TC-MEM-22`, `TC-MEM-23`) (`INT-2378`, `SUB-4009`).

### Release & Packaging
- **Auto-squash multi-commit task branches into 1 atomic commit before 2PC receipt** - Auto-squash multi-commit and merge-containing task branches into a single linear Golden Conventional Commit inside nomos task sync (preserving primary conventional subjects and unioning Twin trailers across squashed commits) with fail-closed rollback (`SUB-4029`).
- **Treat vsce/ovsx already-exists during Marketplace scan window as idempotent** (`SUB-4002`).

---

## [v4.36.2] - 2026-11-28

> Add Windows PowerShell hook field to `.github/hooks/nomos.json` and instant MCP provider refresh in packaging/vscode; Make CI VS Code Marketplace and Open VSX publish steps idempotent on already-published versions.

### Release & Packaging
- **Add Windows PowerShell hook field to `.github/hooks/nomos.json` and instant MCP provider refresh in packaging/vscode** - Add native Windows powershell hook field (with PATH, Scoop, go/bin, .local/bin, and VS Code globalStorage fallback) to `.github/hooks/nomos.json` and fire onDidChangeMcpServerDefinitions after binary provisioning or nomos.binaryPath change (`SUB-3996`).
- **Make CI VS Code Marketplace and Open VSX publish steps idempotent on already-published versions** (`SUB-3992`).

---

## [v4.36.1] - 2026-11-28

> Rename VS Code and Open VSX extension slug to sophialabs.nomos-cli.

### Release & Packaging
- **Rename VS Code and Open VSX extension slug to sophialabs.nomos-cli** - Update `packaging/vscode/package.json` name to nomos-cli, update `packaging/vscode/CHANGELOG.md`, test/extension.test.js, and `.github/workflows/ci.yaml` VSIX artifact naming to sophialabs.nomos-cli (`INT-2367`, `SUB-3987`).

---

## [v4.36.0] - 2026-11-28

> Add `context7.json` indexing config for Context7 MCP doc retrieval; VS Code 1.148 native hooks, MCP Skills & X-Ray App, and extension MCP provider.

### CLI, Distribution & Hooks
- **Harden CapBAC IFC: exit-0-only taint clearing, shell-token release sink parser, and pre-push IFC check** - Clear untrusted taints only on verified exit-0, parse git flags/prefixes without quoted false positives, and enforce IFC taint in pre-push (`INT-2363`, `SUB-3977`).
- **Implement VS Code 1.148 native hooks, MCP Skills & X-Ray App, and extension MCP provider** - Nomos init --agents vscode and nomos hook install --vscode scaffold and merge `.github/hooks/nomos.json` cleanly with stealth --local exclude and toolArgs parsing (`INT-2355`, `SUB-3966`).

### Release & Packaging
- **Update VS Code extension `CHANGELOG.md` for 4.36.0 release** - Add 4.36.0 release notes to `packaging/vscode/CHANGELOG.md` (`SUB-3984`).
- **Add `context7.json` indexing config for Context7 MCP doc retrieval** - Add `context7.json` indexing manifest and contract parity test (`INT-2362`, `SUB-3974`).
- **Polish `README.md` into crisp Anglo-Canadian Hoodie voice** (`SUB-3967`).
- **Make Agent Upgrade Brief commands host-adaptive in `CHANGELOG.md`** - Align `CHANGELOG.md` Agent Upgrade & New Surfaces blocks (v4.31.0-v4.35.0) with host-adaptive nomos update --check/--sync-workspace guidance and separate Zero-Install Scan commands so portal sync-releases stays in parity (`SUB-3963`).
- **Detect Scoop, Winget, and mise installs in nomos update** - Protect Scoop, Winget, and mise package-manager binaries from self-overwrite in DetectInstallMethodForHost and emit exact `upgrade_command` remedies with cross-platform unit tests (`SUB-3962`).

---

## [v4.35.0] - 2026-11-28

> Add `nomos.yaml` threshold loading and CLI overrides (--max-file-loc, --max-func-loc, --max-complexity) to nomos xray; Add machine-actionable verify --fixes repair recipes and deterministic safe --fix auto-remediation.

### CLI, Distribution & Hooks
- **Add machine-actionable verify --fixes repair recipes and deterministic safe --fix auto-remediation** - Support nomos verify --fixes (terminal and --json VerifyFixPlan) and --fix deterministic safe auto-remediation (gofmt on modified Go files and `nomos.schema.json` regeneration inside worktrees) with re-verification proof (`INT-2340`, `SUB-3942`).
- **Refresh MTPO base commit after verified sync even when worktree was manually rebased** (`INT-2341`, `SUB-3943`).
- **Add nfpms schema to GoReleaser v2 strict contract test** (`INT-2337`, `SUB-3940`).

### Verification & Quality Gates
- **Add `nomos.yaml` threshold loading and CLI overrides (--max-file-loc, --max-func-loc, --max-complexity) to nomos xray** - Respect `nomos.yaml` governance.quality_gates.thresholds in nomos xray and support --max-file-loc, --max-func-loc, and --max-complexity CLI overrides with dynamic rendered labels (`INT-2343`, `SUB-3945`).
- **Add PR-scoped xray --diff and shareable --badge/--badge-svg outputs** - Support nomos xray --diff <base-ref> PR delta scanning and --badge / --badge-svg shareable README outputs across terminal, markdown, json, and sarif (`INT-2339`, `SUB-3941`).
- **Allow zero-dependency packaging/*/package.json under boundary.lock_dependencies** (`INT-2334`, `SUB-3937`).

### Release & Packaging
- **Add Linux deb, rpm, and apk nfpms packages to GoReleaser configuration** (`INT-2336`, `SUB-3939`).
- **Add Apache-2.0 VS Code and Open VSX extension (sophialabs.nomos) with release packaging** (`INT-2332`, `SUB-3935`).

---

## [v4.34.1] - 2026-11-27

> Fix budget critical and final-deadline deliverable flush advisories.

### CLI, Distribution & Hooks
- **Fix budget critical and final-deadline deliverable flush advisories** - Strengthen critical budget deliverable-flush and add final-deadline checkpoint (`INT-2330`, `SUB-3928`).

---

## [v4.34.0] - 2026-11-26

> Suppression & Type-Escape Diff-Ratchet, Native Zod 4 Contract Parity, Held-Out Test Oracle Lock (`--lock-tests`), Hard `--scope` Write Fence, 15-Second Architectural Intent Brief (`--intent-brief`), Optional Runtime `benchmark_ratchet`, and Polyglot `SiblingDelta` Multi-Agent Isolation.

### Static Escape & Polyglot Contract Hardening
- **Diff-Ratcheted Suppression & Type-Escape Guard** - `AntiShimGate` rejects net-new linter suppression pragmas and TypeScript type escapes (`//nolint`, `eslint-disable`, `@ts-ignore`, `@ts-expect-error`, `# noqa`, `# type: ignore`, `#[allow(`, `: any`, `as any`) by default while grandfathering pre-existing baseline occurrences (`forbid_suppressions (`SUB-3878`).
- **Native Zod 4 Contract Parity & Polyglot `SiblingDelta` Isolation** - Extracts contract field shapes from TypeScript `z.object` / `z.strictObject` / `z.looseObject` schemas (`TC-OBL-017`), extends `SiblingDelta` deferral to polyglot contract blocks and bidirectional multi-`INT-*` twins, and bounds trunk deferral strictly to non-terminal sibling (`SUB-3875`, `SUB-3878`).

### Pre-Tool Hook & Verification Oracle Boundaries
- **Held-Out Test Oracle Lock (`--lock-tests`, `immutable_test_paths`)** - Persists `LockTests` in SQLite schema v5 and blocks edits to pre-existing committed verification suites while allowing net-new test files; `immutable_test_paths` globs remain write-protected across every `SUB-*` task in both 4ms Pre-Tool Hooks.
- **Hard `--scope` Write Fence** - Enforces declared `scope_paths` in both 4ms Pre-Tool Hooks and `nomos verify` while automatically permitting paired unit test files so TDD never deadlocks (`TC-TSK-24`).

### Review Compression & Runtime Ratchet
- **15-Second Architectural Intent Brief (`--pr`, `--intent-brief`)** - Embeds ``#ArchitecturalIntentBrief`` (mutated contracts, dependency/boundary manifests, `TC-*` obligation deltas, and mechanical debt seal) directly into `PRProofReceipt` Markdown and exposes standalone `nomos verify --intent-brief` output (`TC-PR-03`).
- **Optional Runtime Benchmark Ratchet (`benchmark_ratchet`, `--update-bench-baseline`)** - Runs opt-in Go `-bench` (`ns/op`, `allocs/op`, `B/op`) or generic JSON metric commands inside `GoToolchainGate`, rejects regressions exceeding `max_regression_pct` (default `15%`), pins `benchmark_ratchet.command` to trunk in `ConfigImmutabilityGate`, and refreshes baselines via `nomos verify.

### Release & Packaging
- **Prepare v4.34.0 Open-Core milestone release and align version pins** - Bump all statutory version pins to v4.34.0 and record v4.34.0 `CHANGELOG.md` section (`INT-2308`, `SUB-3883`).

---

## [v4.33.0] - 2026-11-25

> Ratchet-by-Default Compact Init, Repo-Scoped Shield Scorecard Telemetry, Smart Home Agent Detection, and Branch-Guard 4-Rung Graduation Ladder.

### Intent & Specifications
- **Specify Shield telemetry, ratchet-by-default init, and Branch-Guard status ladder** - Add `shield_events` SQLite table, `#ShieldSummary` Go SSoT, compact `templates/nomos_branch.yaml`, smart agent detection without 5-folder fallback, Branch-Guard `nomos status` 4-rung graduation ladder, quiet post-commit Shield Receipts, and compliance vectors `TC-SHIELD-01..03`, `TC-INIT-08..10`, and `TC-STATUS-BG-01..02` (`INT-2294`).

### CLI, Onboarding & Cognitive Memory
- **Add Ratchet-by-default compact init, smart `$HOME` agent detection, and idempotent `--strict` promotion** - Plain `nomos init` always starts in safe Ratchet posture (`strict_mode: false`) with compact `~18`-line `nomos.yaml`, checks repo -> `$PATH` -> `$HOME` agent config directories without dumping unused IDE folders, prints plain-English ratchet (`SUB-3851`).
- **Add Shield Scorecard telemetry, Branch-Guard `nomos status`, and quiet 1-line post-commit receipts** - Record `PreToolUse` denies, `Stop` blocks, verification gate catches, and verified commits into repo-scoped `shield_events` in `mneme.db` (`0ms` cost on clean allows), render the Branch Guard Status Card with a 4-rung graduation ladder (`SUB-3851`, `SUB-3853`).

---

## [v4.32.1] - 2026-11-25

> Wrap `@verifies` and `#StructName` in backticks in v4.32.0 changelog.

### Release & Packaging
- **Wrap `@verifies` and `#StructName` in backticks in v4.32.0 changelog** (`SUB-3711`).

---

## [v4.32.0] - 2026-11-24

> Add polyglot dependency spine, reachable branch, and unreached file topology to xray and verify; Add intent contract lookup, impact boundary hints, and Mneme lineage recall.

### Intent & Specifications
- **Specify GateResult sensor scopes and orphan fixture checks** - Specify diff-ratcheted orphan fixture detection in AntiShimGate and sensor execution summaries across GateResult, PipelineReport, SARIF, and ReleaseNotePayload (`INT-2258`, `SUB-3527`).
- **Remove closed Smithery reference from distribution manifest spec** (`INT-2253`).

### CLI, Distribution & Hooks
- **Add intent contract lookup, impact boundary hints, and Mneme lineage recall** - Nomos capabilities and `nomos_capabilities` resolve `#StructName`, `TC-*`, `ERR_*`, and spec filenames with zero-markup extraction, reverse `@intent`/`@verifies` links, and `sha256` digest (`INT-2260`, `SUB-3533`).

### Verification & Quality Gates
- **Add polyglot dependency spine, reachable branch, and unreached file topology to xray and verify** - XrayReport emits SpineDepth, ReachableFiles, UnreachedFiles, and XrayTopologyGraph with zero false positives on library exemplars (`INT-2272`, `SUB-3608`).
- **Harden shell lexer near-misses, place-scoped container guards, and config/symlink preflight** - Harden shell lexer near-misses, dangling escaping symlinks, and `corpus_command` trunk pin (`SUB-3529`).
- **Propagate gate sensor execution summaries and orphan fixture checks** - Enforce diff-ratcheted ScanOrphanedFixtures in AntiShimGate and emit ExecutionScope, SensorSummary, and UnindexedExtensions across GateResult, PipelineReport, SARIF, CLI verify output, and ReleaseNotePayload (`INT-2259`, `SUB-3527`).

### Release & Packaging
- **Align Open-Core boundary row with Sovereign Pro, Squad, SLSA DSSE audit, and Air-Gap editions** (`SUB-3666`).
- **Add Glama remote MCP connector backlink in collapsed MCP details** (`SUB-3658`).
- **Surface Topology Spine and Unreached Dust row in TUI xray card** (`SUB-3614`).
- **Close cp/subshell binary-copy TOCTOU on workspace escaping symlinks** - Close cp/subshell binary-copy TOCTOU and derive escaping symlink parent roots (`SUB-3531`).
- **Add Windows Scoop, Winget, Devcontainer, and mise distribution manifests** - Goreleaser check and strict KnownFields tests validate scoops and winget targets (`INT-2256`, `SUB-3523`).
- **Assert closed Smithery manifest remains absent** - Assert Marketplace shield branding in distribution manifest suite (`SUB-3519`).
- **Add pre-commit hooks, Nix flake, and multi-arch GHCR OCI container distribution** - Pre-commit hooks manifest, Nix flake, multi-arch GHCR OCI container config, and GoReleaser contract tests pass all 42 DoD gates (`INT-2252`, `SUB-3517`).

---

## [v4.31.0] - 2026-11-23

> Catch silent JSON `snake_case` wire drift and untyped DTO escapes across Go, TypeScript, and Python; expose Page 0 capability discovery across stdio MCP, npm, PyPI, and `llms.txt`.

### CLI, Distribution & Hooks
- **Align two-tier root help, plugin boundary checks, and README CLI parity** - Default `nomos --help` renders Core Lifecycle and Cognitive Memory commands cleanly with full `README.md` flag parity (`INT-2242`, `SUB-3483`).

### Verification & Quality Gates
- **Catch untyped DTO boundary reads and phantom wire keys in X-Ray and Law 4 verify** - `XrayReport` and `XrayHotspot` surface `untyped_boundary_reads` (`Record<string, any|unknown>`, `dict[str, Any]`, `map[string]any`) and `phantom_wire_keys` (unmatched `snake_case` consumer reads) with JSON Schema parity (`INT-2248`, `SUB-3493`).
- **Scope Law 4 wire-boundary gate to modified worktree files in brownfield repos** - Diff-scoped ratcheting prevents legacy brownfield files outside the active diff from blocking unrelated PRs (`SUB-3495`).
- **Emit canonical `probe_id`, `law`, and `ring` metadata across all 42 `GateResults` and 21 `CellReports`** - Enables deterministic coding-agent self-repair directly from `nomos verify --json` output (`SUB-3509`).

### Release & Packaging
- **Publish Page 0 `CAPABILITIES.md` with 8 skimmable Architectural Engine breakdowns** - Documents Purpose, Mechanics, Formulas, Connections, and bijective TOC anchors across `CAPABILITIES.md`, `README.md`, and `llms.txt` (`SUB-3499`, `SUB-3505`).
- **Expose `nomos://capabilities/catalog` across stdio MCP, npm, PyPI, and `SKILL.md`** - Coding agents discover all 42 AST sensor probes and CLI surfaces in a single MCP resource read (`SUB-3502`).

---

## [v4.30.0] - 2026-11-22

> Upgrade Living Ledger DAG and 4-Layer Compiler to Agent-to-Agent Handoff IR; Scope subdir git ls-files, target Go reverse imports, and emit 1-hop seam hints.

### CLI, Distribution & Hooks
- **Upgrade Living Ledger DAG and 4-Layer Compiler to Agent-to-Agent Handoff IR** - Structured TaskRecord IR fields (`scope_paths`, obligations, `acceptance_criteria`, `verify_cmd`) persist in SQLite while auto-rendering read-only Markdown Description (`INT-2226`, `SUB-3456`).
- **Add hotspot AST symbol outlines and 22-read search circuit breaker** - Append Tree-sitter function line-range outlines on >=500-LOC hotspot reads and pause broad Grep/Glob/list_dir calls at >=22 consecutive zero-edit reads in active worktrees/branches (`INT-2218`, `SUB-3433`).

### Verification & Quality Gates
- **Scope IntentTraceability, IPLeak, and brownfield env secret checks to O(diff)** (`SUB-3428`).
- **Parallelize xray scanner, eliminate O(repo) diff walks, and surface 1-hop seam radar for 1M+ LOC monorepos** - Parallelize multi-million-LOC AST scanning, index git 1-hop impact lookups, and enable branch-mode seam radar (`INT-2214`, `SUB-3424`).

### Release & Packaging
- **Align Sovereign table row in `README.md` with Sophia & Nomos and Sophia Flight Deck** (`SUB-3462`).
- **Lead with text pitch and quickstart above split-terminal graphic** (`SUB-3443`).
- **Add 3.6M-LOC monorepo scaling & 24-episode benchmark receipts** (`SUB-3431`).
- **Scope subdir git ls-files, target Go reverse imports, and emit monorepo 1-hop seam read hints** (`INT-2216`, `SUB-3430`).
- **Harmonize README 6-badge hero Title Case and high-contrast #0284C7 palette** (`SUB-3427`).
- **Swap static Web X-Ray shield in `README.md` to live self-scanning Nomos X-Ray SVG badge** (`SUB-3425`).
- **Tighten README hero badges to single-row high-signal bar and relocate Marketplace and DOI links** (`SUB-3423`).
- **Link sophialabs.ca/system/analytics badge and dogfooding velocity row in `README.md`** (`SUB-3421`).
- **Fix npm publish working directory in CI `sync_registries` job** - Cd into packaging/npm before npm publish in `sync_registries` (`SUB-3414`).
- Full release history for `v4.0.0` through `v4.29.0` is preserved in [`docs/CHANGELOG_ARCHIVE.md`](docs/CHANGELOG_ARCHIVE.md).

---
id: "10"
order: 10
title: Testing, gates, and release
subtitle: Turn "it runs" into "ready to hand over"
duration: 55
level: Beginner
objectives:
- Design three layers of tests (unit / contract / end-to-end) and give a real example from this course for each
- Turn test results into an exit-code gate and explain why logs cannot replace exit codes
- Walk through one repeatable release by bumping the version, writing the changelog entry, and tagging it
example: examples-en/step10_release.py
commands:
- uv run python docs/build/examples-en/step10_release.py
---

## What this step solves

The first nine steps produced a system that "runs." But "runs" is three things away from "ready to hand over":

1. If someone changes one line of code, how do they know nothing else broke?
2. How do you automatically decide "can this version ship?" before merging?
3. How does the released version map to a specific state of the code?

The answers are **layered tests**, an **exit-code gate**, and a **repeatable release**.

## Design: three test layers, each catching a different class of problem

| Layer | What it catches | Example from this course |
|---|---|---|
| Unit | Function behavior at boundaries | `merge` deep merge, `token_weighted` weighting |
| Contract | The external interface stays unchanged | The CLI exit-code contract (0/1/2) |
| End-to-end | It still runs when installed | Run `step03_cli.py train --steps 3` in a subprocess |

The three layers are not "the more the better": unit tests ensure the math is right, contract tests ensure callers do not need to change, and end-to-end tests ensure integration is not broken. With only unit tests, interface changes go unnoticed; with only end-to-end tests, failures cannot be traced to a function.

## Gates: the exit code is the conclusion

```text
all pass → 0
any failure → 1
```

CI, release scripts, and `check.bat` read only the exit code. Logs are for people, exit codes are for machines; you need both, but logs cannot replace exit codes. That would amount to making the machine read human prose to decide.

The gate should also **fail fast**: run cheap static checks first, then slower tests, and build artifacts last.

## Release: three things must happen together

| Artifact | Purpose |
|---|---|
| Version number | Makes "this release" referenceable |
| Changelog entry | Tells people what changed in this release |
| Tag | Pins the version number to a specific commit |

Miss one and history stops lining up: with a version number but no tag, you cannot return to that release; with a tag but no entry, you do not know why it was released. This repository syncs five version locations with one command and registers the changelog entry automatically.

## Implementation

```text
uv run python docs/build/examples-en/step10_release.py
```

The example does four things:

1. Use three layers of tests to check step 3's config merge and CLI behavior;
2. Run the gate and print each result and the exit code;
3. Deliberately add a test that follows "the old contract" and watch the gate block it;
4. Simulate a release: `1.24.3 → 1.24.4`, a changelog entry, and a tag string.

## Acceptance criteria

- [ ] When all three tests pass, the gate exit code is 0;
- [ ] After adding a test that conflicts with the contract, the exit code is 1;
- [ ] The end-to-end test actually launches a subprocess instead of calling a function directly;
- [ ] The release simulation produces all three: a version number, an entry, and a tag.


<figure class="figure">
  <img src="../../diagrams/release-gates.svg" alt="Release gate: three test layers → gate → exit code → five version locations">
  <figcaption>From three test layers to an exit code: stop on any non-zero step; all five version locations must hold the same number, and release should contain no manual steps.</figcaption>
</figure>

## Common mistakes

- **Writing only unit tests.** The interface changes, every caller breaks, and the tests stay green.
- **The gate reads only logs.** Without an exit code, automation cannot plug in.
- **Releasing from memory.** Miss one of version number, entry, and tag, and history no longer lines up.
- **Tests drift from the contract.** The contract changes but tests do not, the gate keeps blocking, and eventually someone bypasses it.

## Self-check

- [ ] I can design one test at each of the three layers for a "login endpoint";
- [ ] I know why the gate must use exit codes;
- [ ] I can name the three release items and explain what breaks when each is missing.

## Exercises

1. For a "config merge" function, what should the unit, contract, and end-to-end tests each cover?
2. Why can tagging not be skipped during release? What is wrong with writing only a CHANGELOG?
3. Run `uv run python docs/build/examples-en/step10_release.py`, change `EXPECTED_NEXT` to `"9.9.9"`, observe which assertion fails, and explain why the gate detects "the release contract was broken" immediately.

<details>
<summary>Reference answer</summary>

1. Unit: given defaults and overridden keys, is the return value correct, and are untouched keys preserved; contract: the function signature, return type, and exception types stay unchanged so callers need no changes; end-to-end: run the CLI once with a real config file and confirm the effective values match expectations.
2. A tag pins a "version number" to a specific commit. With only a CHANGELOG, you know which versions were released but cannot return to that version's code; a tag is the single unambiguous locator (and with `git describe` it also tells you how far you are from the previous release).
3. After changing `EXPECTED_NEXT`, the release-simulation assertion fails immediately (the bumped version does not match expectations) and the gate exit code becomes 1. This shows that the "release contract" can also be pinned by tests: anyone who breaks the version rule is stopped before merging, instead of being discovered at release time.

</details>

# Validation and activation report

## Verified execution evidence

The committed scheduler.js and test.js sources were fetched from this repository and executed in the available JavaScript tool runtime using a minimal compatibility harness for Node's assert module. This is a verified execution of the project source in that runtime, but it is **not** a Node.js execution on the user's computer.

- Dataset: 24 sessions, 12 speakers, 4 rooms, 6 time slots.
- Targeted checks: 20 passed.
- Reproducible randomized cases: 100 passed, 0 failed (LCG seed 20261231).
- Total test cases reported by test.js: 21 passed, 0 failed.
- Independent validator: both complete schedules feasible; no reported violations.

## Strategy comparison

| Strategy | Feasible | Preference score / 100 | Candidate feasibility checks | Elapsed runtime in tool JS runtime |
|---|---:|---:|---:|---:|
| Greedy one-pass | Yes | 95.93 | 360 | 1 ms |
| MRV + backtracking | Yes | 95.93 | 2,124 | 2 ms |

The candidate-check count includes every slot/room candidate tested by each strategy. The timings are a single run in the tool runtime and are illustrative, not a benchmark of the user's PC. Both strategies reached the same preference score. Greedy is selected because it achieved the same score with fewer candidate checks and lower observed elapsed time on this dataset.

## Independent validation checks

The validator checks:
- Missing and duplicated sessions.
- Room collisions.
- Speaker clashes.
- Room capacity violations.
- Speaker availability.
- Unknown rooms and invalid slots.
- Prerequisite presence and strict earlier-slot ordering.

## Test coverage

The suite checks dataset dimensions and unique IDs, both schedulers, missing/duplicate assignments, room collisions, speaker clashes, capacity, unavailable speakers, prerequisite order, unknown prerequisites, cycles, impossible attendance, zero attendance, duplicate room IDs, negative capacity, empty sessions, invalid preferred slots, unknown speakers, and 100 seeded randomized cases.

## Corrections made during validation

1. Initial speaker availability excluded a slot required by the final prerequisite wave. Availability was corrected so every speaker is available for their two assigned waves.
2. Initial MRV selection treated prerequisite-blocked sessions as empty-domain failures. It was corrected to select only prerequisite-ready sessions and forward-check only ready domains.
3. Search effort was normalized to count candidate feasibility checks for both strategies.

The final rerun passed all 21 test cases, including all 100 randomized cases.

## Automated GitHub Actions validation

A GitHub Actions workflow is committed at `.github/workflows/node-test.yml`. It runs on pushes and pull requests targeting `main`, and can also be started manually. The workflow provisions Node.js 20 on an Ubuntu runner, prints the Node.js and npm versions, and executes `node test.js`. The workflow file is published, but no run result was available at the time this report was updated; therefore CI execution is **pending/unverified**.

## Local environment activation status

| Check | Status |
|---|---|
| OS detection | Not verified — no access to user's local OS |
| Shell detection | Not verified — no access to user's local terminal |
| Node.js / npm / Git / Python versions | Not verified on user's computer |
| Package installation / repository clone / server start | Not performed |
| Project source and documentation | Published to this GitHub repository |
| JavaScript implementation and tests | Executed in available tool runtime |
| GitHub publication | Commit results returned for all published files |

To verify the local toolchain without changing anything, run these read-only commands in PowerShell:

    $PSVersionTable.PSVersion
    [System.Runtime.InteropServices.RuntimeInformation]::OSDescription
    node --version
    npm --version
    git --version
    python --version

## Limitations

This is a single-day, fixed one-slot model. It omits duration, setup/teardown, room equipment, tracks, speaker travel, breaks and cross-day scheduling. Backtracking has exponential worst-case complexity. The sample data is synthetic and reproducible, not a real conference programme.

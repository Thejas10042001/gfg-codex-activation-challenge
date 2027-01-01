# GeeksforGeeks Codex Activation Challenge

Dependency-free JavaScript conference scheduler with independent validation.

## Dataset
- 24 sessions, 12 speakers, 4 rooms, 6 ordered time slots.
- Room capacities: Auditorium 120, Hall A 90, Hall B 60, Workshop 40.
- Every session includes attendance, speaker, preferred time and prerequisite.
- Speaker availability is explicit.
- The acyclic prerequisite graph links each session S05–S24 to the session four positions earlier, creating six precedence waves and a feasible baseline.

## Hard constraints
1. Every session exactly once.
2. One session per room per slot.
3. No speaker can present twice in one slot.
4. Attendance must fit room capacity.
5. Speaker must be available.
6. Prerequisites must be in strictly earlier slots.
7. Only declared rooms and slots may be used.

## Preference score
Assignment score = max(0, 80 - 16 × absolute slot distance) + max(0, 20 - 20 × (room capacity - attendance) / room capacity). The schedule score is the mean over sessions, from 0 to 100. Hard constraints cannot be traded for preference points.

## Strategies
- Greedy: one-pass, input-order placement; chooses the best currently legal slot/room and never backtracks.
- MRV backtracking: chooses the unassigned session with the smallest legal domain, orders branches by preference and forward-checks remaining domains.

## Run
Requires Node.js only; no third-party packages:
    node test.js

The runner prints individual test outcomes and a summary.

## Automated CI
GitHub Actions runs `node test.js` on Node.js 20 for pushes and pull requests to `main`. The workflow is defined in `.github/workflows/node-test.yml`.

## Validation and reproducibility
The independent validator checks missing/duplicate sessions, room collisions, speaker clashes, capacity, availability and prerequisite ordering. The suite contains 20 targeted checks, including impossible and boundary inputs, and 100 deterministic randomized cases using seed 20261231.

## Local evidence pack
A small Go CLI is available in [`tools/evidence-pack`](tools/evidence-pack/README.md). It records the local OS, architecture, Go version and UTC timestamp, checks for the Codex binary and reports only non-secret version/login status, then writes a SHA-256 manifest for selected submission files and local test logs. It does not activate Codex or fabricate UI evidence.

## Limitations
Single-day, one-slot sessions; no durations, setup/teardown, travel time, meal breaks, room equipment, track constraints or cross-day scheduling. Backtracking is exponential in the worst case. Runtime measurements depend on the execution environment. GitHub publication does not verify the submitter's local OS, shell or installed tool versions.

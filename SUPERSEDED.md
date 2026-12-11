# ⚠️ SUPERSEDED — DO NOT BUILD FROM THIS BRANCH ⚠️

This branch head (`b17135ad3`, "merge: fork-1.4.0 replay supersedes main") is the
POISONED pass published by an auto-executing kanban worker during a live collision
with the manual replay session (2026-12-11). It is merge-tipped, carries 156 commits
of v1.3.4 history pollution above v1.4.0, and re-applies SUPERSEDED fork rows
(removal rule NOT applied). It must NOT be built or installed.

## Authoritative ref
- TAG **v1.4.0-atm.1** / **BEADS_RANDLEE_FORK_1_4_0_ATM_1** → commit **55d915fd2359**
- Branch **release/v1.4.0-atm.1**
- Release: https://github.com/randlee/beads/releases/tag/BEADS_RANDLEE_FORK_1_4_0_ATM_1
- Asset bd-fork-1.4.0-atm.1-thin sha256 6cfe771535130a88f28b43d68c36f54557611ed16c71fcaf20db43dbad599a4a
- 9 clean linear commits on v1.4.0, removal rule applied, gates green.

This tombstone commit is append-only (history intact); the branch self-describes its
obsolescence. See loki/docs/beads-upstream-pr-tracking.md (hendrix) for the full record.

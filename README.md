# Danpiel/forever: automation

This branch holds the fork's own workflow and nothing of the simulator. It is the default branch because GitHub runs
schedules only from there.

- [`healing`](../../tree/healing) is [wowsims/forever](https://github.com/wowsims/forever) with the healing sims it does
  not have yet. cr.danpiel.net and GearSetImprover's stat weights are built from it.
- `.github/workflows/merge-upstream.yml` merges upstream's `master` into `healing` once a day. A run that fails changes
  nothing: its summary says why, and GitHub mails the failure to the owner.

A conflict is merged by hand in a checkout of `healing`: `git merge upstream/master`, the generated files as the
workflow does it, then a push. The next run goes on from there.

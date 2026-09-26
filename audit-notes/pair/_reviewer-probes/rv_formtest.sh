#!/bin/bash
# Usage: rv_formtest.sh <commit> <run-pattern> [scratch test files...]
# Checks out <commit> in the reviewer worktree, copies the named reviewer
# probes into core/form, runs the matching core/form tests under the shared
# core-form lock, then removes the probes.
set -u
W=/home/user/iridium/.claude/worktrees/agent-afb725b305e42aa55
LOCK=/tmp/claude-0/-home-user-iridium/5ee30398-bb66-5612-947b-e3d4ce48ba82/scratchpad/pair/core-form.lock
commit=$1; pattern=$2; shift 2
cd "$W" || exit 1
git checkout -q -f --detach "$commit" || exit 1
for f in "$@"; do cp "$W/.reviewer-scratch/$f" core/form/; done
TZ=UTC GOWORK=off flock "$LOCK" go test -count=1 -p 1 -gcflags=-c=1 ./core/form/ -v -run "$pattern" 2>&1 |
  grep -E '^(    )?--- |_test.go:[0-9]+:|^ok|^FAIL|panic:|build failed|undefined:|cannot use' | cut -c1-260
rm -f core/form/zz_reviewer_*.go
git status --short | grep -v '^??'

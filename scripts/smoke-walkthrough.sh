#!/usr/bin/env bash
set -euo pipefail

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
repo_root=$(CDPATH= cd -- "$script_dir/.." && pwd)
temp_home=$(mktemp -d)
temp_bin=$(mktemp -d)

cleanup() {
	rm -rf "$temp_home" "$temp_bin"
}
trap cleanup EXIT HUP INT TERM

assert_contains() {
	case "$1" in
		*"$2"*) ;;
		*)
			printf 'expected output to contain: %s\n' "$2" >&2
			exit 1
			;;
	esac
}

(
	cd "$repo_root"
	go build -o "$temp_bin/compass" ./cmd/compass
)

export HOME="$temp_home"
compass="$temp_bin/compass"
mkdir -p "$HOME/.compass/constraints"
cp "$repo_root/examples/walkthrough/policy.json" "$HOME/.compass/constraints/active.json"

ingest_output=$("$compass" ingest --file "$repo_root/examples/walkthrough/transcript.txt")
printf '%s\n' "$ingest_output"
assert_contains "$ingest_output" "Results: 1 new, 0 duplicates skipped"

set -- "$HOME"/.compass/candidates/*.json
if [ ! -f "$1" ] || [ "$#" -ne 1 ]; then
	printf 'expected exactly one ingested candidate\n' >&2
	exit 1
fi
candidate_id=$(basename "$1" .json)

eval_output=$("$compass" eval)
printf '%s\n' "$eval_output"
assert_contains "$eval_output" "Reconciliation complete:"
assert_contains "$eval_output" "Evaluated:    1"

view_output=$("$compass" view "$candidate_id")
printf '%s\n' "$view_output"
assert_contains "$view_output" "Status:  evaluated"

decide_output=$("$compass" decide "$candidate_id" keep "Local-first fit")
printf '%s\n' "$decide_output"
assert_contains "$decide_output" "Decision recorded: [keep]"

view_output=$("$compass" view "$candidate_id")
printf '%s\n' "$view_output"
assert_contains "$view_output" "Status:  decided"
assert_contains "$view_output" "Value: keep"
assert_contains "$view_output" "Note:  Local-first fit"
assert_contains "$view_output" "Date:"

if second_decision=$("$compass" decide "$candidate_id" keep "Replacement" 2>&1); then
	printf 'second decision unexpectedly succeeded\n' >&2
	exit 1
fi
printf '%s\n' "$second_decision"
assert_contains "$second_decision" "decision is immutable"

report_output=$("$compass" report --today)
printf '%s\n' "$report_output"
assert_contains "$report_output" "| Keep     | 1     |"

thread_output=$("$compass" thread create --name "Walkthrough thread" --description "Exercise candidate links")
printf '%s\n' "$thread_output"
assert_contains "$thread_output" "THREAD-01"

link_output=$("$compass" thread link add THREAD-01 candidate "$candidate_id")
printf '%s\n' "$link_output"
assert_contains "$link_output" "Linked candidate $candidate_id to thread THREAD-01"

links_output=$("$compass" thread link list THREAD-01)
printf '%s\n' "$links_output"
assert_contains "$links_output" "candidate"
assert_contains "$links_output" "$candidate_id"

printf 'Compass walkthrough smoke test passed\n'

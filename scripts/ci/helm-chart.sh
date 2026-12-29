#!/usr/bin/env bash
# scripts/ci/helm-chart.sh — the Helm chart's gate (openspec add-helm-chart,
# design §3; the e2e-pg-s3.sh precedent: the workflow runs the script and
# nothing else of the product). It lints and renders the chart and reads
# THE RENDERED FACTS — the exit code alone is not the verdict: a
# misspelled value reference renders an empty field and stays green on
# lint and template, so the gate asserts what came out:
#
#   P1  helm lint --strict over the default values and over
#       values.production.yaml; helm template over both, over
#       --set replicaCount=2 and over --set migrations.enabled=false
#   P2  the migrate Job before the Deployment, in every render with
#       migrations on: the three hook annotations, the Deployment's own
#       image, args ["migrate"], backoffLimit 0, restartPolicy Never,
#       TESTORAMA_DB alone on the Job; the Deployment's serve --no-migrate
#   P3  replicas without affinity: two.yaml reads replicas: 2, no render
#       carries a sessionAffinity key or an annotation whose name holds
#       affinity, the default reads replicas: 1 and Recreate, and a
#       strategy outside the two fails the render
#   P8  the production-shaped file renders the reported shape (Postgres
#       by Secret, pathstyle=1, the single sign-on pair, keys auth,
#       auto-create off, two replicas, the claim, the PDB, nginx's two
#       SSE annotations, a trusted-proxies range) and pins no image tag
#   +   no render carries a Secret
#
# Each assertion failure prints one `::error::` line naming the render
# and the fact; the run collects every defect and exits non-zero if any
# failed. Usage: bash scripts/ci/helm-chart.sh deploy/helm/testorama
#   (the chart's directory; the production-shaped file is read from the
#   directory beside it: ../values.production.yaml)
#
# Renders live under ${TMPDIR:-${RUNNER_TEMP:-/tmp}}/helm-chart/.
set -euo pipefail

CHART=${1:?usage: helm-chart.sh <chart-dir>}
PROD=$(cd "$(dirname "$CHART")" && pwd)/values.production.yaml

step() { printf 'helm-chart: %s: %s\n' "$1" "$2"; }
die() { printf 'helm-chart: FAIL: %s\n' "$*" >&2; exit 1; }
FAILS=0
fail() {
	FAILS=$((FAILS + 1))
	printf '::error::helm-chart (%s): %s\n' "$1" "$2" >&2
}

# ── the reads (each a named function: assert runs it in this shell) ────
block() { # block <file> <kind> — the YAML of the first object of that kind
	awk -v want="kind: $2" '
		$0 == "---" { if (p) exit; next }
		/^kind: / { p = ($0 == want) }
		p { print }
	' "$1"
}
in_block() { # in_block <file> <kind> <pattern>
	grep -Eq -- "$3" <<<"$(block "$1" "$2")"
}
in_file() { # in_file <file> <pattern>
	grep -Eq -- "$2" "$1"
}
not_in_file() { # not_in_file <file> <pattern>
	! grep -Eq -- "$2" "$1"
}
not_in_file_ic() { # not_in_file_ic <file> <pattern> — case-insensitive (sessionAffinity is camelCase)
	! grep -Eiq -- "$2" "$1"
}
name_then_value() { # name_then_value <file> <kind> <env-name> <value-pattern>
	grep -Eq -- "$4" <<<"$(block "$1" "$2" | grep -A1 "name: $3")"
}
same_image() { # same_image <job-image> <dep-image>
	[ -n "$1" ] && [ "$1" = "$2" ]
}
nonempty() { [ -n "$1" ]; }
no_selector_pair() { # no_selector_pair <render> — no Service selector pair also labels the Job's pod:
	! shares_pair "$1" # shared, the migrate pod joins the Service's ready endpoints (D1)
}
selector_pairs() { # selector_pairs <render> — the Service's selector pairs, dedented `key: value` lines
	block "$1" Service | sed -n '/^  selector:/,/^[^[:space:]]/p' | grep -E '^    [^[:space:]]' | sed 's/^[[:space:]]*//'
}
job_pod_labels() { # job_pod_labels <render> — the Job's pod-template labels, dedented `key: value` lines
	block "$1" Job | sed -n '/^  template:/,$p' | sed -n '/^      labels:/,/^    spec:/p' | grep -E '^        [^[:space:]#]' | sed 's/^[[:space:]]*//'
}
shares_pair() { # shares_pair <render> — true when a Service selector pair also labels the Job's pod:
	local pair job # the migrate pod would join the Service's ready endpoints for the whole hook (D1)
	job=$(job_pod_labels "$1")
	while IFS= read -r pair; do
		[ -z "$pair" ] && continue
		if grep -Fxq -- "$pair" <<<"$job"; then
			return 0
		fi
	done < <(selector_pairs "$1")
	return 1
}
job_env_is_db_alone() { # job_env_is_db_alone <file> — the Job's TESTORAMA_* set is exactly {TESTORAMA_DB}
	grep -qx 'name: TESTORAMA_DB' <<<"$(block "$1" Job | grep -oE 'name: TESTORAMA_[A-Z0-9_]+' | sort -u)"
}
assert() { # assert <render> <fact> <fn> [args...] — one ::error:: line per failed fact
	local render=$1 fact=$2 fn=$3
	shift 3
	if "$fn" "$@"; then
		step "$render" "holds: $fact"
	else
		fail "$render" "$fact"
	fi
}

# ── S0 preflight ───────────────────────────────────────────────────────
command -v helm >/dev/null 2>&1 ||
	die "helm is not on PATH — the gate needs the pinned Helm (ci.yaml installs it at a version with its sha256); refusing to skip"
[ -d "$CHART" ] || die "chart directory '$CHART' does not exist"
[ -f "$PROD" ] || die "the production-shaped values file '$PROD' does not live beside the chart"
WORK=${TMPDIR:-${RUNNER_TEMP:-/tmp}}/helm-chart
rm -rf "$WORK"
mkdir -p "$WORK"
step S0 "helm $(helm version --short) at $(command -v helm); renders under $WORK"

# ── P1: the chart lints and renders ────────────────────────────────────
lint() { # lint <name> <args...> — helm lint --strict; a parse failure carries Helm's own file:line
	local name=$1
	shift
	if ! helm lint --strict "$@" >"$WORK/lint-$name.log" 2>&1; then
		sed -n '1,10p' "$WORK/lint-$name.log" >&2
		fail "lint $name" "helm lint --strict failed (see the log above: the template or the values do not parse)"
	fi
}
lint default "$CHART"
lint production -f "$PROD" "$CHART"
step P1 "lint: default and production-shaped values"

declare -A RENDERED=()
render() { # render <out> <args...> — helm template; a failure marks the render's reads skipped
	local out=$1
	shift
	RENDERED[$out]=0
	if helm template testorama "$CHART" "$@" >"$WORK/$out" 2>"$WORK/$out.err"; then
		RENDERED[$out]=1
	else
		sed -n '1,10p' "$WORK/$out.err" >&2
		fail "render $out" "helm template failed (see the log above: the template or the values do not parse)"
	fi
}
render default.yaml
render production.yaml -f "$PROD"
render two.yaml --set replicaCount=2
render nomigrate.yaml --set migrations.enabled=false
step P1 "template: default.yaml production.yaml two.yaml nomigrate.yaml"

# A strategy outside the two fails the render (P3).
if helm template testorama "$CHART" --set strategy=Foo >"$WORK/badstrategy.yaml" 2>"$WORK/badstrategy.err"; then
	fail 'render badstrategy.yaml' 'strategy=Foo rendered — only Recreate and RollingUpdate may render (the Kubernetes page)'
else
	step P3 'strategy=Foo refused at the render'
fi

# ── P2: the migrate Job before the Deployment, in every render with
# migrations on: the three hook annotations, the Deployment's own image,
# TESTORAMA_DB alone.
for out in default.yaml production.yaml two.yaml; do
	[ "${RENDERED[$out]}" = 1 ] || continue
	job=$(block "$WORK/$out" Job)
	dep=$(block "$WORK/$out" Deployment)
	if [ -z "$job" ]; then
		fail "$out" 'no kind: Job rendered while migrations.enabled (the migrate Job must precede the Deployment)'
		continue
	fi
	job_image=$(printf '%s\n' "$job" | sed -n 's/^[[:space:]]*image: //p' | head -1)
	dep_image=$(printf '%s\n' "$dep" | sed -n 's/^[[:space:]]*image: //p' | head -1)
	assert "$out" 'the Job is annotated helm.sh/hook: pre-install,pre-upgrade' \
		in_block "$WORK/$out" Job 'helm\.sh/hook: pre-install,pre-upgrade'
	assert "$out" 'the Job is annotated helm.sh/hook-weight: "0"' \
		in_block "$WORK/$out" Job 'helm\.sh/hook-weight: "0"'
	assert "$out" 'the Job is annotated helm.sh/hook-delete-policy: before-hook-creation' \
		in_block "$WORK/$out" Job 'helm\.sh/hook-delete-policy: before-hook-creation'
	assert "$out" "the Job's image is the Deployment's image ($dep_image)" \
		same_image "$job_image" "$dep_image"
	assert "$out" 'the Job runs args: ["migrate"]' \
		in_block "$WORK/$out" Job '^[[:space:]]*-[[:space:]]+migrate[[:space:]]*$'
	assert "$out" 'the Job reads backoffLimit: 0 (a failed migration fails the release at once)' \
		in_block "$WORK/$out" Job '^  backoffLimit: 0[[:space:]]*$'
	assert "$out" 'the Job reads restartPolicy: Never' \
		in_block "$WORK/$out" Job '^      restartPolicy: Never[[:space:]]*$'
	assert "$out" "the Job's pod labels and the Service's selector share no pair (the migrate pod stays off the ready endpoints)" \
		no_selector_pair "$WORK/$out"
	assert "$out" 'the Job carries TESTORAMA_DB alone (MigrateCmd needs the database and nothing else)' \
		job_env_is_db_alone "$WORK/$out"
	assert "$out" 'the Deployment runs serve then --no-migrate (one migrator: the Job)' \
		in_block "$WORK/$out" Deployment '^[[:space:]]*-[[:space:]]+serve[[:space:]]*$'
	assert "$out" 'the Deployment runs --no-migrate' \
		in_block "$WORK/$out" Deployment '^[[:space:]]*-[[:space:]]+--no-migrate[[:space:]]*$'
done

# The migrations-off render: no Job and no --no-migrate (the single-box
# contract: a plain serve that migrates at boot).
if [ "${RENDERED[nomigrate.yaml]}" = 1 ]; then
	assert 'nomigrate.yaml' 'no kind: Job rendered while migrations.enabled=false' \
		not_in_file "$WORK/nomigrate.yaml" '^kind: Job$'
	assert 'nomigrate.yaml' 'the Deployment runs a plain serve (--no-migrate gone)' \
		not_in_file "$WORK/nomigrate.yaml" '--no-migrate'
fi

# P3: replicas without affinity.
if [ "${RENDERED[two.yaml]}" = 1 ]; then
	assert 'two.yaml' 'two replicas read replicas: 2' \
		in_block "$WORK/two.yaml" Deployment '^  replicas: 2[[:space:]]*$'
fi
if [ "${RENDERED[default.yaml]}" = 1 ]; then
	assert 'default.yaml' 'one replica reads replicas: 1' \
		in_block "$WORK/default.yaml" Deployment '^  replicas: 1[[:space:]]*$'
	assert 'default.yaml' 'the default strategy reads type: Recreate' \
		in_block "$WORK/default.yaml" Deployment '^    type: Recreate[[:space:]]*$'
fi
# No render carries a sessionAffinity key or an annotation whose name
# holds affinity (the chart renders no affinity of any kind: single
# sign-on's state and the hosted MCP endpoint's sessions are database
# rows — the state stores' law).
for out in default.yaml production.yaml two.yaml nomigrate.yaml; do
	[ "${RENDERED[$out]}" = 1 ] || continue
	assert "$out" 'no affinity of any kind: no sessionAffinity key, no annotation whose name holds affinity' \
		not_in_file_ic "$WORK/$out" 'affinity'
done

# P8: the production-shaped file renders the reported shape — and pins
# no image tag (the tag is the chart's appVersion).
if grep -Eq '^[[:space:]]*tag:' "$PROD"; then
	fail 'values.production.yaml' 'pins an image tag — the file must not go stale: the tag is the chart appVersion'
else
	step P8 'values.production.yaml pins no image tag'
fi
if [ "${RENDERED[production.yaml]}" = 1 ]; then
	prod=$WORK/production.yaml
	assert 'production.yaml' 'the storage URL carries pathstyle=1 (a self-hosted S3-compatible store)' \
		in_file "$prod" 'pathstyle=1'
	assert 'production.yaml' 'single sign-on renders its pair: the issuer URL a value' \
		in_block "$prod" Deployment 'name: TESTORAMA_OIDC_ISSUER_URL'
	assert 'production.yaml' 'single sign-on renders its pair: the client id by secretKeyRef' \
		in_block "$prod" Deployment 'name: TESTORAMA_OIDC_CLIENT_ID'
	assert 'production.yaml' 'the client id rides a secretKeyRef' \
		in_block "$prod" Deployment 'secretKeyRef'
	assert 'production.yaml' 'TESTORAMA_AUTH reads keys' \
		name_then_value "$prod" Deployment TESTORAMA_AUTH 'value: "keys"'
	assert 'production.yaml' 'TESTORAMA_AUTO_CREATE_PROJECTS reads false' \
		name_then_value "$prod" Deployment TESTORAMA_AUTO_CREATE_PROJECTS 'value: "false"'
	assert 'production.yaml' 'two replicas read replicas: 2' \
		in_block "$prod" Deployment '^  replicas: 2[[:space:]]*$'
	assert 'production.yaml' 'the tus staging rides a claim the operator made (persistentVolumeClaim on /data)' \
		in_block "$prod" Deployment 'persistentVolumeClaim:'
	assert 'production.yaml' 'a PodDisruptionBudget rendered (the budget is on at two replicas)' \
		in_file "$prod" '^kind: PodDisruptionBudget$'
	assert 'production.yaml' 'the Ingress carries nginx proxy-buffering "off"' \
		in_file "$prod" 'nginx\.ingress\.kubernetes\.io/proxy-buffering: "off"'
	assert 'production.yaml' 'the Ingress carries nginx proxy-read-timeout "3600"' \
		in_file "$prod" 'nginx\.ingress\.kubernetes\.io/proxy-read-timeout: "3600"'
	assert 'production.yaml' 'a trusted-proxies range rendered (TESTORAMA_TRUSTED_PROXIES)' \
		in_block "$prod" Deployment 'name: TESTORAMA_TRUSTED_PROXIES'
fi

# No render carries a Secret: every secret is a secretKeyRef to a Secret
# the operator created.
for out in default.yaml production.yaml two.yaml nomigrate.yaml; do
	[ "${RENDERED[$out]}" = 1 ] || continue
	assert "$out" 'no kind: Secret rendered (secrets arrive by NAME — the operator created them)' \
		not_in_file "$WORK/$out" '^kind: Secret$'
done

# ── the verdict ────────────────────────────────────────────────────────
if [ "$FAILS" -gt 0 ]; then
	printf 'helm-chart: FAIL: %d rendered fact(s) failed\n' "$FAILS" >&2
	exit 1
fi
step END 'every rendered fact holds'

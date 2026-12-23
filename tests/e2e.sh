#!/bin/bash
#
# Tests the provider against a temporary Sensu backend in Docker. It creates every type of resource with the program in
# tests/e2e, checks that a preview and a refresh find no changes, changes a resource outside Pulumi and checks that a
# refresh finds it, and then destroys everything.
#
# Usage: tests/e2e.sh [sensu image]
#
# It needs Docker and the Pulumi CLI, and the provider in bin, from make build.

set -euo pipefail

IMAGE=${1:-sensu/sensu:6.16.0}
CONTAINER=pulumi-sensu-e2e-$$
PASSWORD='E2e-admin-1'
DIR=$(cd "$(dirname "$0")/e2e" && pwd)
STATE=$(mktemp -d)

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

cleanup() {
	(cd "$DIR" && pulumi destroy --yes --non-interactive >/dev/null 2>&1) || true
	docker rm -f "$CONTAINER" >/dev/null 2>&1 || true
	rm -rf "$STATE"
}
trap cleanup EXIT

echo "--> Starting $IMAGE"
docker run -d --name "$CONTAINER" -p 127.0.0.1::8080 -e SENSU_BACKEND_CLUSTER_ADMIN_USERNAME=admin \
	-e "SENSU_BACKEND_CLUSTER_ADMIN_PASSWORD=$PASSWORD" "$IMAGE" \
	sensu-backend start --state-dir /var/lib/sensu/sensu-backend --log-level warn >/dev/null
port=$(docker port "$CONTAINER" 8080/tcp | head -1 | sed 's/.*://')

export SENSU_API_URL=http://127.0.0.1:$port SENSU_USERNAME=admin SENSU_PASSWORD=$PASSWORD
export PULUMI_BACKEND_URL=file://$STATE PULUMI_CONFIG_PASSPHRASE=e2e PULUMI_SKIP_UPDATE_CHECK=1
for _ in $(seq 60); do
	curl -fsS -o /dev/null "$SENSU_API_URL/health" 2>/dev/null && break
	sleep 1
done
curl -fsS -o /dev/null "$SENSU_API_URL/health" || fail "the backend did not start"

cd "$DIR"
pulumi stack init e2e --non-interactive >/dev/null

echo "--> Creating the resources"
pulumi up --yes --non-interactive --skip-preview >/dev/null || fail "pulumi up failed"

echo "--> Checking that a preview finds no changes"
pulumi preview --expect-no-changes --non-interactive >/dev/null || fail "the preview found changes"

echo "--> Checking that a refresh finds no changes"
pulumi refresh --expect-no-changes --yes --non-interactive >/dev/null || fail "the refresh found changes"

echo "--> Checking that a refresh finds a change made outside Pulumi"
check=$(pulumi stack export | python3 -I -c '
import json, sys
for r in json.load(sys.stdin)["deployment"]["resources"]:
    if r["type"] == "sensu:index:Check":
        print(r["id"])')
token=$(curl -fsS -u "admin:$PASSWORD" "$SENSU_API_URL/auth" | python3 -I -c 'import json, sys; print(json.load(sys.stdin)["access_token"])')
curl -fsS -o /dev/null -X PUT -H "Authorization: Bearer $token" -H "Content-Type: application/json" \
	"$SENSU_API_URL/api/core/v2/namespaces/${check%%/*}/checks/${check#*/}" \
	-d "{\"command\":\"changed\",\"interval\":30,\"subscriptions\":[\"linux\"],\"metadata\":{\"name\":\"${check#*/}\",\"namespace\":\"${check%%/*}\"}}"
if pulumi refresh --expect-no-changes --yes --non-interactive >/dev/null 2>&1; then
	fail "the refresh did not find the change"
fi

echo "--> Restoring and destroying the resources"
pulumi up --yes --non-interactive --skip-preview >/dev/null || fail "pulumi up did not restore the check"
pulumi destroy --yes --non-interactive >/dev/null || fail "pulumi destroy failed"

echo "PASS"

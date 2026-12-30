#!/usr/bin/env bash

set -euo pipefail

PROJECT_ROOT=$PWD
E2E_DIR=$(realpath "$(dirname "$0")/..")
LOGGING_NAMESPACE=fluent
IMAGE_TAG=$(date "+%Y-%m-%d-%H-%M-%S")
IMAGE_NAME="ghcr.io/fluent/fluent-operator/fluent-operator"
KIND_CLUSTER="${KIND_CLUSTER:-fluent-operator-test-e2e}"

function build_ginkgo_test() {
  ginkgo build -r e2e/fluentd/
}

function prepare_cluster() {
  kubectl create ns "$LOGGING_NAMESPACE"

  echo "wait the control-plane ready…"
  kubectl wait --for=condition=Ready "node/${KIND_CLUSTER}-control-plane" --timeout=60s
}

function build_image() {
  pushd "$PROJECT_ROOT" >/dev/null
  make build-op-amd64 "FO_IMG=$IMAGE_NAME:$IMAGE_TAG"
  kind load docker-image "$IMAGE_NAME:$IMAGE_TAG" --name "$KIND_CLUSTER"
  popd >/dev/null
}

function start_fluent_operator() {
  pushd "$PROJECT_ROOT" >/dev/null
  helm dependency build charts/fluent-operator/
  helm install --wait --timeout 30s fluent-operator --create-namespace -n "$LOGGING_NAMESPACE" charts/fluent-operator/ --set-string "operator.image.tag=$IMAGE_TAG"
  kubectl -n "$LOGGING_NAMESPACE" wait --for=condition=available deployment/fluent-operator --timeout=60s
  popd >/dev/null
}

trap 'kind delete cluster --name "$KIND_CLUSTER"' EXIT

echo -e "\nBuilding testcases…"
pushd "$E2E_DIR" >/dev/null
build_ginkgo_test
popd >/dev/null

echo -e "\nPreparing cluster…"
prepare_cluster

echo -e "\nBuilding image…"
build_image

echo -e "\nStart fluent operator…"
start_fluent_operator

echo -e "\nRunning test…"
"$E2E_DIR/e2e/fluentd/fluentd.test" "$@"

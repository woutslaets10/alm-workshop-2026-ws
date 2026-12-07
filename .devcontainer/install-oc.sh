#!/usr/bin/env bash
# Installs the latest stable OpenShift CLI (oc) into /usr/local/bin
set -euo pipefail

curl -fsSL https://mirror.openshift.com/pub/openshift-v4/clients/ocp/stable/openshift-client-linux.tar.gz \
  | sudo tar -xz -C /usr/local/bin oc
oc version --client

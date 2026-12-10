#!/bin/sh
# The stage list must pass `stations validate`. Set STATIONS to the binary when it is not on the PATH.
set -eu
here=$(cd "$(dirname "$0")/.." && pwd)
"${STATIONS:-stations}" validate "$here/stations.json"

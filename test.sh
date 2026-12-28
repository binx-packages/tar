#!/bin/sh
# Runs the package's tests with coverage: ./test.sh [binx test arguments]
#
# Every line must run (100%). A minute for a test: some try millions of answers.
set -eu
cd "$(dirname "$0")"

binx test tests --coverage --min 100 --timeout 60000 "$@"

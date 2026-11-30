#!/bin/bash
# 用法: release-rule-set.sh <geosite|geoip> <上游 tag>
# 把 rule-set/<kind> 作为单个提交强推到 rule-set-<kind> 分支，不保留历史

set -euo pipefail

kind=$1
tag=$2

cd "rule-set/$kind"
git init -q
git config --local user.email "41898282+github-actions[bot]@users.noreply.github.com"
git config --local user.name "github-actions[bot]"
git remote add origin "https://x-access-token:${GITHUB_TOKEN}@github.com/${GITHUB_REPOSITORY}.git"
git checkout -q -b "rule-set-$kind"
git add .
git commit -q -m "Update $kind rule-set to $tag"
git push -f origin "rule-set-$kind"

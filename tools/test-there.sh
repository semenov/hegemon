#!/bin/zsh
# The server's tests with -race on GitHub's machines, free for a public repository, instead of on this Mac: tools/test-there.sh (docs/testing.md,
# GitHub). Of what's committed here, and what's committed becomes public by it, as it will with main anyway. It pushes the branch as
# check/<name>, waits, says what failed and removes that branch. Some minutes: run it in the background and go on meanwhile.
cd "${0:A:h}/.." || exit 1
[[ -z $(git status --porcelain) ]] || echo "what isn't committed isn't tried"
sha=$(git rev-parse HEAD) branch=check/$(git branch --show-current | tr -c 'a-zA-Z0-9\n' -)
repo=$(git remote get-url origin | sed -E 's|.*github.com[:/]||; s|\.git$||')
runs() { gh run list -R $repo --workflow server.yml --commit $sha --limit 1 --json databaseId,conclusion -q '.[] | "\(.databaseId) \(.conclusion)"' 2>/dev/null; }
was=$(runs) # of this commit, by a script that was cut off, say
[[ $was = *" success" ]] && { echo "ok: this commit has passed there already"; exit 0; }
git push -q --delete origin $branch 2>/dev/null # left by one cut off
said=$(git push -q --force origin ${sha}:refs/heads/$branch 2>&1) || { echo $said; exit 1; }
trap 'git push -q --delete origin $branch 2>/dev/null' EXIT
trap '[[ -n $id ]] && gh run cancel $id -R $repo >/dev/null 2>&1; exit 130' INT TERM HUP
for i in {1..30}; do
  id=$(runs); id=${id%% *}; [[ -n $id && $id != ${was%% *} ]] && break; id=
  sleep 3
done
[[ -z $id || $id = <-> ]] || { echo "not a run's number: $id"; exit 1; } # asked about, it never ends (hgm-rcut35)
[[ -n $id ]] || { echo "GitHub started nothing for $branch: tools/test.sh -race here instead"; exit 1; }
echo "https://github.com/$repo/actions/runs/$id"
lost=0
for i in {1..120}; do # 20 minutes; one lost answer is no end, a minute of them is
  if now=$(gh run view $id -R $repo --json status,conclusion -q '.status + " " + .conclusion' 2>&1); then
    lost=0
    [[ $now = completed* ]] && break
  else
    echo "GitHub doesn't say how it goes ($((++lost))/6): $now"
    (( lost < 6 )) || { echo "given up; it may still run there, see the link above"; id=; exit 1; }
  fi
  sleep 10
done
[[ $now = "completed success" ]] && { echo ok; exit 0; }
gh run view $id -R $repo --log-failed 2>/dev/null | grep -a ' :: ' | cut -f3- | cut -d' ' -f3- | head -60
echo "failed: ${now:-no answer from GitHub}; all of it: gh run view $id -R $repo --log-failed"
exit 1

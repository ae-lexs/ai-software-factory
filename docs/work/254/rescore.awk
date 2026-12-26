# Scores each run log two ways, with no model run (results.md, "Two measures"):
#   detected  a file that breaks a rule is flagged, under any rule ID
#   named     it is flagged under the right rule ID (what skill-eval scores)
#   clean     a file that breaks no rule is flagged
# "got -" is no verdict: not a flag, and counted in the last pair.
# Each pair is with the skill, then without; "diff" is over the breaking files.
# Usage: awk -f rescore.awk go-run-[1-5].log terraform-run-[1-6].log

function report() {
  b = n["bad", 0]
  printf "%-16s %3d   %3d %3d %+.2f   %3d %3d %+.2f   %2d %2d   %2d %2d\n", run, b, \
    n["det", 0], n["det", 1], (n["det", 0] - n["det", 1]) / b, \
    n["name", 0], n["name", 1], (n["name", 0] - n["name", 1]) / b, \
    n["clean", 0], n["clean", 1], n["none", 0], n["none", 1]
  split("", n)
}

BEGIN { print "run              bad   detected diff   named    diff   clean   no verdict" }

FNR == 1 { if (run != "") report(); run = FILENAME; sub(/\.log$/, "", run) }

$1 == "case" || ($1 == "without" && $2 == "case") {
  a = ($1 == "without")          # 0 with the skill, 1 without
  want = $(4 + a); got = $(6 + a)
  flagged = (got != "none" && got != "-")
  if (got == "-") n["none", a]++
  if (want == "none") { if (flagged) n["clean", a]++; next }
  n["bad", a]++
  if (flagged) n["det", a]++
  if (got == want) n["name", a]++
}

END { report() }

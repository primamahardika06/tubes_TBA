#!/bin/sh
go build -o parsercpp . || exit 1
pass=0; fail=0
for f in tests/*.cpp; do
  name=$(basename "$f")
  case "$name" in
    acc_*) want="Accepted" ;;
    *) want="Syntax Error" ;;
  esac
  got=$(./parsercpp "$f")
  if [ "$got" = "$want" ]; then pass=$((pass+1)); echo "PASS $name -> $got"
  else fail=$((fail+1)); echo "FAIL $name -> $got (want $want)"; fi
done
echo "$pass passed, $fail failed"
rm -f parsercpp
[ $fail -eq 0 ]

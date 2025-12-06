#! /bin/fish

set year $argv[1]
set day $argv[2]

set day_format (printf '%02d' $day)

curl "https://adventofcode.com/$year/day/$day/input" -b "session=$AOC_COOKIE" -o "./input/day$day_format.txt"

mkdir "cmd/day$day_format"
mkdir "internal/day$day_format"
sed "s/00/$day_format/g" template-main.go >"./cmd/day$day_format/main.go"
sed "s/00/$day_format/g" template-solve.go >"./internal/day$day_format/solve.go"
sed "s/00/$day_format/g" template-test.go >"./internal/day$day_format/solve_test.go"

#! /bin/fish

set year $argv[1]
set day $argv[2]

set day_format (printf '%02d' $day)

if not test -e input
    mkdir input
end

curl "https://adventofcode.com/$year/day/$day/input" -b "session=$AOC_COOKIE" -o "./input/day$day_format.txt"

if not test -e "cmd/day$day_format"
    mkdir "cmd/day$day_format"
end
if not test -e "internal/day$day_format"
    mkdir "internal/day$day_format"
end

sed "s/00/$day_format/g" template-main.go >"./cmd/day$day_format/main.go"
sed "s/00/$day_format/g" template-solve.go >"./internal/day$day_format/solve.go"
sed "s/00/$day_format/g" template-test.go >"./internal/day$day_format/solve_test.go"

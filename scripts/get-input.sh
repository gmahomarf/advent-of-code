#!/usr/bin/env bash
# 53616c7465645f5fb443d432059d9a63b3feeba94cb5e33a0a3f91bffbe57bebb2dd02e59e4f5238678ac59d1b9a23825148cadf7079bfcd51abfbc58dc12904

set -eu

declare -r AOC_COOKIE="${AOC_COOKIE:-}"
declare -r INPUT_URL_PATTERN="https://adventofcode.com/__year__/day/__day__/input"
declare INPUT_URL=""
declare YEAR=$1
declare DAY=$(printf '%d' "$2")

cd "$(dirname "$0")/.."

error() {
    echo "$@"
    exit 1
}

usage() {
    echo "get-input.sh <year> <day>"
    exit
}

if [ -z "$AOC_COOKIE" ]; then
    error "AOC_COOKIE not set"
fi

if [ "$#" != 2 ]; then
    usage
fi

INPUT_URL="${INPUT_URL_PATTERN/__year__/$YEAR}"
INPUT_URL="${INPUT_URL/__day__/$DAY}"

declare OUTPUT_DIR="$1/day$(printf '%02d' "$DAY")"

if [ ! -d "$OUTPUT_DIR" ]; then
    error "Invalid year/day: $*, $PWD/$OUTPUT_DIR"
fi

curl -s "$INPUT_URL" -o "${OUTPUT_DIR}/input.txt" -H "Cookie: session=$AOC_COOKIE"

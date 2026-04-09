#!/bin/bash

INTERVIEW=$(grep -r "Church" interviews | grep -o 'interview-[0-9]*' | cut -d'-' -f2)

echo "$INTERVIEW"

cat "interviews/interview-$INTERVIEW"

echo "$MAIN_SUSPECT"
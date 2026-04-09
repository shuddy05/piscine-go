#!/bin/bash
export INTERVIEW=$(grep -r "Church" the-final-cl-test/mystery/interviews/ | grep -o 'interview-[0-9]*' | cut -d'-' -f2)
echo $INTERVIEW
cat the-final-cl-test/mystery/interviews/interview-$INTERVIEW
export MAIN_SUSPECT="Dartey Henv"
echo $MAIN_SUSPECT
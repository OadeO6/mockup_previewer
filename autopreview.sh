#!/bin/env sh

set -e

FHASH=`md5sum $1`
./main -f $1
while true; do
    NHASH=`md5sum $1`
    if [ "$FHASH" != "$NHASH" ]; then
        if ! ./main -f $1; then
            break
        fi
        FHASH=$NHASH
    fi
    sleep 5
done

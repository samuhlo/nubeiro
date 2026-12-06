#!/bin/bash
# Un «yes» por cpu durante un rato; se lanza aparte y acaba solo.
SEGUNDOS={segundos}
nohup timeout "$SEGUNDOS" bash -c 'for i in $(seq "$(nproc)"); do yes > /dev/null & done; wait' >/dev/null 2>&1 &
echo "carga en $(nproc) cpu durante $SEGUNDOS s; acaba sola"

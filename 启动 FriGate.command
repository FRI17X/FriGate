#!/bin/zsh -f
cd "${0:A:h}" || exit 1
url=http://127.0.0.1:17817
if curl -fsS "$url/api/session" 2>/dev/null | grep -q 'authenticated'; then
 open "$url"
 exit 0
fi
(sleep 1; open "$url") &
exec ./frigate

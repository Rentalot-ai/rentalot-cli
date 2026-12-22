def deref($d): if type=="object" and has("$ref") then (.["$ref"]|ltrimstr("#/")|split("/")) as $p | $d|getpath($p)|deref($d) else . end;
. as $d | .paths | with_entries(.value |= with_entries(select(.key|IN("get","post","patch","put","delete")) | .value |= (
  ((.requestBody.content["application/json"].schema // {})|deref($d)) as $b |
  { query: [(.parameters // [])[]|deref($d)|select(.in=="query").name],
    body: ($b.properties // {} | keys), required: ($b.required // []) })))

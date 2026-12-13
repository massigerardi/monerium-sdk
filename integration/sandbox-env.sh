# Loads the Monerium sandbox variables for the integration suite into the
# current shell. Source it, don't run it, or the variables are lost:
#
#   source integration/sandbox-env.sh
#
# Values come from integration/.env.sandbox, which is gitignored. Start from
# integration/.env.sandbox.example. Values are never printed.

_monerium_file="$(git rev-parse --show-toplevel)/integration/.env.sandbox"

if [ ! -f "$_monerium_file" ]; then
  echo "sandbox-env: $_monerium_file not found; copy integration/.env.sandbox.example to it and fill it in" >&2
  unset _monerium_file
  return 1 2>/dev/null || exit 1
fi

set -a
. "$_monerium_file"
set +a

_monerium_missing=""
for _monerium_name in MONERIUM_CLIENT_ID MONERIUM_CLIENT_SECRET MONERIUM_CHAIN \
  MONERIUM_PRIVATE_KEY MONERIUM_REDEEM_IBAN MONERIUM_WEBHOOK_URL MONERIUM_WEBHOOK_LISTEN_ADDR; do
  eval "_monerium_value=\${$_monerium_name:-}"
  [ -n "$_monerium_value" ] || _monerium_missing="$_monerium_missing $_monerium_name"
done

if [ -n "$_monerium_missing" ]; then
  echo "sandbox-env: loaded, but these are empty (their tests will skip):$_monerium_missing" >&2
else
  echo "sandbox-env: all 7 MONERIUM_* variables set"
fi

unset _monerium_file _monerium_missing _monerium_name _monerium_value

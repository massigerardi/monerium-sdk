# Releasing

A maintainer publishes a version by following these steps in order. `vX.Y.Z` stands for the tag being released and `X.Y.Z` for the same version without its `v`. Releases stay on `v0.x` until the API has been used in production.

1. **Start from a clean, green `main`.** Check out `main`, pull it, and confirm `git status` is clean and the latest CI run on `main` is green.

   ```sh
   git checkout main && git pull --ff-only && git status
   ```

2. **Run the validation commands** from [`AGENTS.md`](AGENTS.md) § Validation, for the root module and for `integration/`. All must pass.

3. **Run the live sandbox suite.** Set every variable listed in [`integration/README.md`](integration/README.md) (`MONERIUM_CLIENT_ID`, `MONERIUM_CLIENT_SECRET`, `MONERIUM_CHAIN`, `MONERIUM_PRIVATE_KEY`, `MONERIUM_REDEEM_IBAN`, `MONERIUM_WEBHOOK_URL`, `MONERIUM_WEBHOOK_LISTEN_ADDR`), meet its sandbox preconditions, and run:

   ```sh
   cd integration && go test -count=1 -v ./...
   ```

   Every test must report `PASS` and none may report `SKIP`. Do not tag otherwise.

4. **Raise the SDK version.** `version` in `client.go` is sent in the `User-Agent` header and must equal the tag without its `v` (`X.Y.Z` for `vX.Y.Z`). Raise it to the new version in a reviewed commit on `main` before tagging, then start again from step 1. Once it already matches, continue.

   ```sh
   grep -n 'version = ' client.go
   ```

5. **Check the retractions.** Before creating the tag, confirm both of these:

   - `go.mod` still has every existing `retract` directive. Every release must keep all of them, because the go command reads retractions only from the `go.mod` of the newest version: a release that drops a `retract` line un-retracts those versions.
   - `vX.Y.Z` is above every published version and does not fall inside any retracted version or range. Today `v0.1.0` and `v0.1.1` are retracted, so the next release must be above `v0.1.1`.

   ```sh
   grep -n retract go.mod
   ```

   If either check fails, fix `go.mod` or choose another version in a reviewed commit on `main`, then start again from step 1.

6. **Create and push an annotated tag** on that commit:

   ```sh
   git tag -a vX.Y.Z -m "vX.Y.Z"
   git push origin vX.Y.Z
   ```

7. **Warm the module proxy and pkg.go.dev:**

   ```sh
   GOPROXY=proxy.golang.org go list -m github.com/massigerardi/monerium-sdk@vX.Y.Z
   ```

8. **Publish the GitHub release:**

   ```sh
   gh release create vX.Y.Z --verify-tag --generate-notes
   ```

9. **Recovery.** A pushed tag is immutable in the module proxy and the checksum database, so never move, delete or re-push it. Fix forward: release a new patch version, and in that release add a `retract` directive for the broken version to `go.mod`. Add the new line alongside the existing `retract` lines; never replace or remove them. For example:

   ```
   retract vX.Y.Z // Broken: <reason>.
   ```

   To remove a GitHub release, delete only the release and keep its tag: run `gh release delete vX.Y.Z` without `--cleanup-tag`, and never delete a pushed tag.

10. **The nested `integration/` module is not tagged.** It holds only tests and is not meant to be imported.

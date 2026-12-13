# Releasing

A maintainer publishes a version by following these steps in order. The examples use `v0.1.0`; for a later release, substitute its version everywhere. Releases stay on `v0.x` until the API has been used in production.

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

4. **Check the SDK version.** `version` in `client.go` must equal the tag without its `v` (`0.1.0` for `v0.1.0`). It is sent in the `User-Agent` header. For a later release, change it in a reviewed commit on `main` before tagging, then start again from step 1.

   ```sh
   grep -n 'version = ' client.go
   ```

5. **Create and push an annotated tag** on that commit:

   ```sh
   git tag -a v0.1.0 -m "v0.1.0"
   git push origin v0.1.0
   ```

6. **Warm the module proxy and pkg.go.dev:**

   ```sh
   GOPROXY=proxy.golang.org go list -m github.com/massigerardi/monerium-sdk@v0.1.0
   ```

7. **Publish the GitHub release:**

   ```sh
   gh release create v0.1.0 --verify-tag --generate-notes
   ```

8. **Recovery.** A pushed tag is immutable in the module proxy and the checksum database, so never move, delete or re-push it. Fix forward: release a new patch version, and add a `retract` directive for the broken version to `go.mod` in that release, for example:

   ```
   retract v0.1.0 // Broken: <reason>.
   ```

9. **The nested `integration/` module is not tagged.** It holds only tests and is not meant to be imported.

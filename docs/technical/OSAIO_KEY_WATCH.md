# Watching the Osaio key pair

BombeCam signs its requests to Osaio with two values that are not in this
repository: a server key and an app ID. Release builds get them from the
`OSAIO_SERVER_KEY` and `OSAIO_APP_ID` repository secrets (see
[releasing.md](../releasing.md) or `.github/workflows/release.yml`); a
build without them builds fine and asks for them on its web page instead.

Upstream rotates the pair from time to time. Nothing in either repository
notices when that happens — upstream edits the secrets by hand before a
release. This fork gets the same treatment plus a button that tells you when
the rotation happened.

## The button

Actions → **Osaio key watch** → Run workflow.

The job pulls `ghcr.io/fever-r/bombecam-gateway:latest`, finds the two
values obscured inside the binary, hashes them and compares the hash with
the `OSAIO_KEYS_DIGEST` repository variable.

- Same digest: nothing happens.
- Different: the `OSAIO_KEYS_DIGEST` variable is updated and a single
  `osaio-keys` issue is opened (or commented on) saying the upstream pair
  changed. The issue holds no secret material, only the procedure.
- Variable missing: it is seeded and the run ends quietly.

It cannot rotate the secrets itself: GitHub does not let a workflow write
repository secrets, and we do not want a robotic key swap past the release
checklist anyway.

## Applying a rotation

From a clean checkout:

    docker pull ghcr.io/fever-r/bombecam-gateway:latest
    cid=$(docker create ghcr.io/fever-r/bombecam-gateway:latest)
    docker cp "$cid:/usr/local/bin/bombecam-gateway" ./bombecam-gateway
    docker rm "$cid"
    go run ./tools/osaiokeys -set ./bombecam-gateway

`tools/osaiokeys` decodes the pair, verifies it looks sane and pipes it into
`gh secret set` (needs a token with `repo`, or `repo_secrets`, scope — the
same one used at release time). Then cut the release as usual; `release.yml`
bumps the images and the Home Assistant add-on rebuild inherits the same
secrets. Until then, existing releases keep the previous pair — Osaio has
accepted old pairs for a long time, but that is by their grace, not a
contract.

If you would rather rotate ahead of a release, paste the two values into
the running Home Assistant add-on under Settings → Server key / App ID;
that build uses them immediately and the next fresh install uses the new
secrets.

## Notes

- `-set` never prints the values; it passes them to `gh` directly.
- The watch stores only a SHA-256 of the two blobs in a repo variable, and
  the blobs are visible in the published binary anyway, so no new secret
  material enters the repository.
- The digest compares the obscured blobs, so any upstream change to the
  pair — even a rotation to the same-looking values — is caught.

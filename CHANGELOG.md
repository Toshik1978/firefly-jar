# Changelog

What changed in each `firefly-jar` release and why. Summaries are written by hand; the commit
lists under them are generated with [git-cliff](https://git-cliff.org) via
`task changelog TAG=vX.Y.Z`.

Versions follow [semver](https://semver.org). Commits follow
[Conventional Commits](https://www.conventionalcommits.org).

---

## v1.2.0 — 2026-12-23

A bank can end a consent well before the date Enable Banking reports, and then it expires with no
warning. If one of your banks does this, set the new optional key `consent_max_days` on its entry
under `banks:` to the number of days a consent really lasts. The earlier of the two dates then
drives the expiry warning, the expired check and the date `auth` prints. Once the limit is reached,
the bank's accounts stop being checked until you run `auth` again. Install this version before
adding the key, because older versions reject a config key they do not know.

The digest now ends every "consent expired" and "consent revoked" line with the `auth` command that
fixes it, and renewing a consent that has already ended no longer logs a "previous session not
revoked" warning. No configuration changes are needed.

### Features

- feat(consent): support a per-bank consent limit and hint at re-auth ([6031088](https://github.com/Toshik1978/firefly-jar/commit/603108825a1a1db818b5b41624b9bf798768a40c))

### Bug Fixes

- fix(http): build request URLs from escaped path segments ([93a9a62](https://github.com/Toshik1978/firefly-jar/commit/93a9a626a1b0c21e58da4abeac4fb5f961d9b1b5))
- fix(auth): do not warn when the replaced consent has already ended ([7e24245](https://github.com/Toshik1978/firefly-jar/commit/7e24245d481f1a83295401c4fbb9ed8a92ee2233))

### Others

- ci: group Dependabot security updates ([76a4bb2](https://github.com/Toshik1978/firefly-jar/commit/76a4bb297f098fc0ad7e8b120a2a2aa2804ae38d))
- ci: run CI weekly ([bb3bf8f](https://github.com/Toshik1978/firefly-jar/commit/bb3bf8f924f75e1260c92ca490a3984591a33404))
- ci: limit GITHUB_TOKEN permissions to read-only ([90fe606](https://github.com/Toshik1978/firefly-jar/commit/90fe606638917c9a899454fb308c92b63b35136a))
- ci(dependabot): apply house defaults ([acfe986](https://github.com/Toshik1978/firefly-jar/commit/acfe98631c7a990164a68a356142dfc0c8b340e9))
- ci: add pre-commit file guards, actionlint and gitleaks ([1c25859](https://github.com/Toshik1978/firefly-jar/commit/1c25859232c0d78a126c4cf5012fb7ce58363788))
- ci: scan history for secrets with gitleaks ([e80662c](https://github.com/Toshik1978/firefly-jar/commit/e80662ccbc03326d739536f631dd37270fbaa42b))
- ci: lint commit messages with the pinned pre-commit hook ([8fa55be](https://github.com/Toshik1978/firefly-jar/commit/8fa55be624b057043ef959081dd588245cc4d361))
- ci: install the newest Go patch release instead of a cached one ([606ee6a](https://github.com/Toshik1978/firefly-jar/commit/606ee6ad17f021bc6fafff41c9d3fd8d0a582686))

---

## v1.1.0 — 2026-10-31

The Telegram digest can now go to a forum topic in a supergroup, and arrive without a notification
sound. Two optional keys under `notify.telegram` do this: `thread_id` (the topic's id, a positive
integer) and `silent` (default `false`). If Telegram reports that the topic does not exist, the
digest is still delivered to the group's General topic and the run logs one warning. A closed topic
fails the delivery as before. A `thread_id` that is zero or negative stops the run at startup with
exit status 2. Without the new keys, messages are sent exactly as in v1.0.1, so no configuration
changes are needed.

### Features

- feat(config): add telegram thread_id and silent keys ([18a4973](https://github.com/Toshik1978/firefly-jar/commit/18a4973532183ae3bf849ad2334dc2828c8a3012))
- feat(telegram): send the digest to a forum topic, optionally silent ([834f09d](https://github.com/Toshik1978/firefly-jar/commit/834f09d1dd434ce82eef0b44909851d11459ecd8))
- feat(telegram): fall back to general when the forum topic is missing ([1bb3676](https://github.com/Toshik1978/firefly-jar/commit/1bb3676e69afaf2792f2db64cd74f904c9ce18e4))
- feat(config): reject a non-positive telegram thread_id ([e5646f5](https://github.com/Toshik1978/firefly-jar/commit/e5646f512062b5075c4a48e96e911a98e6e8eeb4))

### Bug Fixes

- fix: drop another project's name from the topic spec and guard default telegram wiring ([8e0e456](https://github.com/Toshik1978/firefly-jar/commit/8e0e4561da43adf56fc420d81ad23f45d06f5885))

### Others

- docs: link new accounts in Enable Banking before re-running auth ([404755f](https://github.com/Toshik1978/firefly-jar/commit/404755fe6fe2e4f09dbf8d1235d56b55fcccccd4))
- docs: document telegram topic delivery and the General fallback ([50303ab](https://github.com/Toshik1978/firefly-jar/commit/50303ab9691a69c5e57d8968820ce68c4fc979cf))

---

## v1.0.1 — 2026-10-04

A bug-fix release. Over a weekend or bank holiday, a bank can date a pending card payment with the
next business day, which is after today. Those entries fell outside the check window and were never
reported, so a purchase you had not entered stayed invisible until the bank booked it. They are now
checked like any other transaction and shown with the date the bank gave them. No configuration
changes are needed.

### Bug Fixes

- fix: check bank entries dated after today ([9d9f2f7](https://github.com/Toshik1978/firefly-jar/commit/9d9f2f75b558df3f6007b2e2b4aaef6c8cd76666))

### Others

- docs: drop the AI attribution rule ([ba155db](https://github.com/Toshik1978/firefly-jar/commit/ba155db38ebfdd6359db5fee292fbbce1d1010ca))

---

## v1.0.0 — 2026-09-23

The first release. `firefly-jar` is a one-shot command that cron runs on a Linux server: it fetches
recent bank transactions through Enable Banking, compares them with a self-hosted Firefly III
instance, and sends a Telegram and/or email digest naming every bank transaction nobody entered. It
is a reminder, not an importer. You still enter every transaction by hand.

**Read-only on both sides, by construction.** The Firefly III client can only send `GET` requests;
its transport rejects any other method before it leaves the process. At the bank it holds
account-information consent only, never calls a payment endpoint, and never claims a person is
present.

**Nothing slips through silently.** Every bank transaction in the window ends up matched, missing,
deduplicated (a pending copy of a booked one) or void, and an account that could not be checked says
why in the digest. A missing transaction that is close to an existing entry carries a hint, so a
mistyped date is easy to tell from a real gap.

**Made for cron.** One invocation is one run. A clean run is silent; exit code 1 means something is
missing and 2 means the run was incomplete. `auth <bank>` connects a bank and the digest warns
before its consent expires; `accounts` shows how each bank account maps to Firefly III, and
`accounts:` overrides cover what IBAN matching cannot.

Prebuilt archives below cover linux and darwin on amd64 and arm64. Start with the README's Install
and Configure sections.

### Features

- feat: add the configuration, state, logging and bank-provider foundations ([867ccf1](https://github.com/Toshik1978/firefly-jar/commit/867ccf1b31e7dac001af131ddcd550350b4c9d14))
- feat: remind about bank transactions missing from Firefly III ([61dc0db](https://github.com/Toshik1978/firefly-jar/commit/61dc0dbec7e362d6dd315a4e9161d614f9abb611))
- feat: connect a bank and warn before its consent expires ([c212520](https://github.com/Toshik1978/firefly-jar/commit/c2125203c87fc8c4539356739a9afc4aaf7aa3b3))
- feat: add account overrides and the read-only accounts command ([5f7c4db](https://github.com/Toshik1978/firefly-jar/commit/5f7c4dbd05b275c62dbdce5b4ab6b4df91c45633))
- feat: report check failures with per-bank isolation, delivery fallback and fail-fast validation ([102e975](https://github.com/Toshik1978/firefly-jar/commit/102e975fd69dde1b6183d04946b8f4e9b0ebf8c3))
- feat: name the Firefly III account in each digest account heading ([2d4ff4e](https://github.com/Toshik1978/firefly-jar/commit/2d4ff4efaee16111bf83f0f117119923a9a1ac6b))

### Others

- docs: specify the missing-transaction reminder with Spec Kit ([d7c13e8](https://github.com/Toshik1978/firefly-jar/commit/d7c13e8b4e1e2912b65e23c5692581e90554ddec))
- refactor: adopt retry-go and httpmock and name packages for what they hold ([c017b06](https://github.com/Toshik1978/firefly-jar/commit/c017b06e91aa2f672027df4dc2de7c69f790ae6c))
- ci: publish coverage and test badges and gate coverage at 90% ([9789fb2](https://github.com/Toshik1978/firefly-jar/commit/9789fb28e7faadf72fc95a173198bd26dc98df0f))

---


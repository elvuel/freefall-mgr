# Product

<!-- impeccable:product-schema 1 -->
中文版：[PRODUCT.zh.md](PRODUCT.zh.md)

## Platform

web

## Users

A single local operator: sitting at the Windows or Mac machine running freefall, watching logs
while controlling brains and tasks. No remote or multi-user scenario.

## Product Purpose

The local control surface for freefall: start and stop multiple brains, switch agent
config profiles, fire one-off tasks or a continuous queue, and collect brain/client
output into the page. Success = one task visible, retryable and stoppable from setup to
its on-disk artefact.

## Positioning

Many brains in parallel plus per-brain logs and control: one surface manages several
brains (own port, own log, own start/stop), which neither the raw freefall CLI nor a
single-brain manager can copy.

## Operating Context

A local browser (127.0.0.1:7878 by default); the brain is a bundled-python serve
process, the client is the native capture/inject exe; tasks run in background mode bound
to one app; logs and queue retries are observed on the same page.

## Capabilities and Constraints

- Single Go binary plus an embedded single-file UI; no external dependencies.
- `.ffpatch` shadows the installed freefall package; clear `__pycache__` after editing.
- Only stops processes it started (by pid/port); a hard-killed manager takes the brains
  down with it via the watchdog.
- API keys live in memory only, injected at spawn, re-entered after a restart.
- The serve port and max turns are start/run parameters, not profile fields.
- The decider follows the provider automatically (structured:<vendor>); an explicit value
  is not overridden.

## Evidence on Hand

Real queue and single-task logs (with GATE/CMD/DENIED traces), on-disk desktop artefacts,
and the `.probe/` regression (api 16 + ui 26 + browser 10). No external evaluation or
marketing material.

## Product Principles

- State visible: every brain's port, handle, log and run state on one screen.
- Parameters in place: port / turns / bound app travel with the start or the task, not
  stuffed into profiles.
- Retryable and stoppable: queue failures retry, any brain's any run stops alone.
- Never touch the install: brain-side fixes go through .ffpatch and graduate on promotion.
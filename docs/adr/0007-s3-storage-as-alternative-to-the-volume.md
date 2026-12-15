---
status: accepted
date: 2026-12-15
---
# Keep originals and exports in an S3 bucket as an alternative to the volume

An installation stores receipts and exports either in the data directory or in one S3-compatible bucket, chosen by configuration and with the same keys in both, so switching is a copy of two directories followed by `spesen verify`. SQLite and the staging files always stay on the volume. Objects are created with `If-None-Match: *` and never replaced.

Startup removes unpublished exports only from the data directory. A bucket can be paired with a new or restored database that does not know its contents, and cleaning up by that database would delete submitted evidence. The cost is that an interrupted submission can leave an unreferenced object in the bucket. Uploads run inside the submission transaction ([ADR 0002](0002-single-connection-sqlite-transactional-submission.md)), so a slow bucket delays other requests while a claim is submitted.

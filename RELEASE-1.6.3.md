# PrintAudit 1.6.3 — Performance test build

Derived from the supplied 1.6.2 source. The UI layout, mobile access permissions, notification settings, branding and agent API remain in place.

## New
- Windows recursive ReadDirectoryChangesW reader separated from audit, HTTP and thumbnail work. A 500 ms capture batch is fsynced to individual disk spool files. Prepared upload batches retain IDs across retries. Queue backlog is reported in the Devices page in batches, not file count.
- Upload up to 200 events per request, bounded by 12 MiB. Older agents remain protocol-compatible. Legacy unsent event and preview queues are migrated without changing IDs.
- Windows watcher failures/overflow produce a monitoring-gap event and a snapshot reconciliation. This recovers known final-state changes, not every intermediate action. NTFS USN Journal replay is NOT implemented. Snapshot checkpoints are 30 seconds; a crash before capture fsync or between checkpoint and restart can lose or repeat logical observations. Server retries of the same event IDs are deduplicated.
- Folder events include indexed descendants; the previous 1,000-entry/128 KiB cap is replaced with an 8 MiB manifest cap. Child events are grouped only when represented by the same folder operation in the same observed burst; long copies/deletions spanning batches can have additional child rows. Details are fetched on demand, preserving mobile operations permission. A moved folder with 10,000 synthetic files was tested.
- Indexed preview reuse and late image lookup; per-second 24-hour statistics; batch append and rollback on write errors; streaming log rewrite. Previews are independently queued and expire after 24 hours if unavailable. No thumbnail can be recovered if the file disappeared before any valid thumbnail could be made.
- Photoshop repeated create/delete patterns are merged only when Windows audit identifies the same Photoshop process and logon within an upload batch. No guarantee of perfect attribution or one-row grouping in every save sequence. OS write notices may coalesce; ten independent edits to the same open file in one second cannot be guaranteed by notification-based tracking alone.

## Validation
- `go test ./...` passed (including existing regression tests and new mapper, persistent queue, and folder detail API tests).
- `node --check web/app.js` passed.
- `PA_LOAD_TEST=1 go test -run '^TestLoad20Agents$' -v -count=1`: local HTTPS benchmark, 20 clients, 20 s at 200 events/s (4,000), 20 s at 400 events/s (8,000), 12,000 persisted and reopened with valid hash chain. No image rendering or physical Windows agents in the benchmark. Benchmark ran before the final small queue/reporting/statistics changes; final regression suite passed.
- Windows amd64 console and GUI binaries cross-compiled successfully. Original NSIS graphical package reassembled with updated payloads; record layout and installer CRC verified. The old installer branding may display 1.6. Windows execution has NOT been tested in this environment.

## Operational limits
This is a pilot build, not production certification for a full shift at 200 events/s. The JSONL store still retains live events in RAM; a multi-million-event dataset requires further storage work and a long Windows benchmark. Disk capacity and OS buffers limit the queue. Always back up ProgramData/PrintAudit first. Upgrade manager, then one agent, validate, then remaining devices. No uninstall required.

# PrintAudit 1.6.4 — High Performance Preview (pilot)

Based on 1.6.3. No change to the agent's event detection, pairing or dashboard layout.
- Changed-file previews use 1–4 native workers (half the logical CPU count, capped at four), a separate single Windows rendering lane with batches up to 16, and a short pause when Go heap usage exceeds 384 MiB. Native image decoding is limited to 24 megapixels per image; larger images use Windows. This is a bounded workload design, not a hard OS-wide memory or CPU cap.
- File-version deduplication and retry cooldown; JPEGs are at most 128 px and 8 KiB. Atomic, synced thumbnail writes and a final file-version check prevent incomplete/stale thumbnails. The durable 1.6.3 event and preview spools are retained. Memory queue saturation is retried from the durable spool, and ready images are uploaded in batches up to 200. The manager returns an error on a late-image disk write failure; preview-only requests cannot resurrect purged events. Missing/unrenderable jobs expire after 24 hours; cached valid thumbnails continue retrying until upload succeeds. Agent cache is not newly capped in the live watcher; monitor free disk space.
- JPG/JPEG/PNG use native decoding, large raster images and TIFF try Windows WIC reduced-size rendering with GDI+/shell fallback; PDF first page uses Windows Runtime and shell fallback. Windows rendering was cross-compiled but cannot be run here. CMYK TIFF, encrypted or damaged PDFs, massive raster images and specific codecs still require actual device tests. No original document is copied to the manager. Source files deleted or overwritten before rendering cannot always be recovered.
- New installations default to 1024 MB original-file limit; existing configured limits remain unchanged (adjust Settings > File previews as appropriate). The Devices view shows pending preview batches alongside event batches, and the file-type tile indicates that the image is pending or unavailable; it does not diagnose a specific per-file failure.

## Validation
- `go test ./...` passed, including a late-image disk write failure/retry regression and prevention of resurrection of missing events.
- `PA_PREVIEW_LOAD=1 go test -run 'TestPreviewPressure164|TestNativePreviewPool164' -v -count=1` passed: 20 virtual HTTPS clients, paced 20 events and 18 pre-rendered JPEGs per client per second for 12 s (4800 events, 4320 images of 7065 bytes); all stored and reopened, no missing images in test. Separate actual native pool: 72 distinct JPG/JPEG/PNG files of 3000x2000 pixels, 2 workers, 7.379 s, 9.76 images/s. Synthetic cached-disk workload, not physical printing PCs or TIFF/PDF workloads. No one-hour soak test performed.
- `node --check web/app.js` passed. Windows amd64 binaries cross-compiled. Original graphical NSIS installer container repacked with new binaries, verified CRC and data records. It may display 1.6 in the setup window. Actual installer and Windows preview execution not tested.

## Deployment
Back up C:\ProgramData\PrintAudit. Update manager and one agent, then other agents after verification. Check that file previews are enabled and configure the original-file size limit. No Python needed. At 180 images/s and 8 KiB each, thumbnails alone can consume up to 5.31 GB/hour (42.47 GB/8-hour shift), excluding metadata, backup, or filesystem overhead. The 1.6.3 active JSONL/in-memory store and watcher limitations still apply. A long benchmark with real print files and machines is required for production capacity certification.

## Notification UI revision (same version and file names)
- Bell popover contains notification history only; sound picker and test notification remain in Settings > Notifications.
- Independent speaker toggle beside bell, with accessible Arabic/English labels and persisted browser preference. It mutes in-app sound, including a sound already playing, without disabling Windows or Telegram notifications.
- No change to Agent, manager APIs, queue, previews or database logic.
- UI script and mocked audio/DOM tests: `node --check web/app.js` and `node test-notifications.cjs`. Windows UI/audio hardware not tested.

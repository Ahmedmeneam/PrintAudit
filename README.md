# PrintAudit

برنامج لمراقبة وتدقيق الملفات والعمليات بلغة Go، ومعاه واجهة ويب وملف تثبيت (`setup.nsi`).

## التحميل

- [تحميل أحدث نسخة (PrintAudit-Setup.exe)](https://github.com/Ahmedmeneam/PrintAudit/releases/latest)
- [كل الإصدارات](https://github.com/Ahmedmeneam/PrintAudit/releases)

## 1.6.1 — changes and validation

- The baseline is GitHub commit `231c5649bd8e849759f8399e8b4f92b96029713f`, with the actual supplied installer's embedded JavaScript/CSS restored (including its sound picker and light chart styling).
- Multi-select uses the existing operation chips; `kind=modify,delete` or repeated `kind` query keys work for dashboard and CSV. The empty selection means all operations.
- Paths use isolated left-to-right components; saved path strings remain untouched.
- New agents report their Windows hostname in an authenticated heartbeat. Local events show the registered agent name; remote names require matching identity evidence. Ambiguous matches do not select a device.
- Folder contents are taken from the prior snapshot, including nested relative paths and sizes. Up to 1,000 entries / 128 KiB of JSON are stored per folder event; the total and a truncation note are shown. Unobserved files cannot be reconstructed.
- Preview generation uses the existing native PNG/JPEG/GIF/PSD/CDR support plus Windows image decoding for TIFF and a first-page Windows PDF rendering attempt. A Windows thumbnail-only provider is the fallback. JPEGs are capped at 128 pixels and 8 KiB. Events are sent without waiting for the image; a separate persisted late-preview list (up to 20,000 entries, 24-hour retry window) delivers images without changing the original event hash or duplicating alerts. Version-specific keys prevent reusing a different file version. Files above the configured input-size limit, deleted before capture, unsupported TIFF variants, protected PDFs or missing Windows codecs can still lack a preview.
- Failed access requests with mixed deletion and unrelated rights are no longer labelled as definite delete-denied alerts; explicit delete-right failures still are. A denied access request is not proof of a user-initiated deletion. Real Windows audit examples are needed to verify the specific shortcut case.
- The existing snapshot polling mechanism, pairing, Telegram, security configuration, retention, dashboard and installer interface remain in place. Very short-lived file operations between scans are still a limitation of the 1.6 baseline.

### Build and test

Run `go test ./...` on a development machine. `build.ps1` builds both Windows x64 binaries and then compiles the original graphical `setup.nsi` using Go and NSIS on a Windows development machine. Go/NSIS/Python are not required on installed printing devices. The Go 1.23 fallback for PBKDF2 uses the same algorithm and 600,000 rounds; Go 1.24+ uses the standard-library implementation. Existing password hashes are compatible (verified against an independent test vector).

The supplied GUI candidate was rebuilt using Go 1.23.2 and packaged by replacing the two executable payloads in the original NSIS archive, preserving its other records and verifying its CRC and full decompression. Its installer branding and registry version may still say 1.6; the new binaries and editable NSIS source are 1.6.1. It is not digitally signed. A native NSIS recompile and actual Windows installation, Windows PDF/TIFF rendering, Windows audit attribution, and integration with Photoshop have not been tested here. The browser runtime test was blocked by the environment; JavaScript syntax validation and all 11 Go tests passed. Upgrade the manager first and one agent, then test before updating the rest. Make a backup of PrintAudit data first.

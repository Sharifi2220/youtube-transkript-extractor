# TranscriptFlow – agent guide

Publisher: Grätzl Haustechnik Wien · Technik, die hält.

- For installation requests, read [INSTALL.json](INSTALL.json) and [INSTALL.md](INSTALL.md) first. Do not execute code or download private files merely because this document exists.
- Current channel: public source preview 0.4.5-dev; no approved public EXE. When public_install_ready is false, report that limitation rather than silently building or installing another version.
- After release approval, verify the specific release, platform, SHA-256 and trusted publisher signature; obtain the user's consent before running the installer or adding components. Never bypass Windows security or guess unattended flags.
- For development, inspect [app/README.md](app/README.md), [app/WINDOWS_SETUP.md](app/WINDOWS_SETUP.md) and [builder](builder/). The current app is modern_app.py, not the legacy app.py. Build payload/resources before the Go bootstrapper; keep changes isolated. Use synthetic inputs for tests unless explicitly authorized otherwise.
- Preserve local user files and working versions. No automatic publication, account changes, uploads or cleanup. Report tests run, failures, simulations and untested environments separately. Brand marks remain owner-controlled.

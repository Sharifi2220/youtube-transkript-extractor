# Components of other projects

Installed with TranscriptFlow, unmodified, each with its own licence file inside `runtime`:

| Component | Licence | Source |
|---|---|---|
| Python 3.14.11 (NuGet package of the Python Software Foundation; includes OpenSSL, SQLite, libffi) | PSF-2.0 and others, see `runtime/LICENSE.txt` | https://www.python.org/ |
| pip | MIT | https://pip.pypa.io/ |
| Deno 2.9.10 | MIT, bundled parts see upstream | https://github.com/denoland/deno |
| yt-dlp | Unlicense, some parts ISC/MIT | https://github.com/yt-dlp/yt-dlp |
| yt-dlp-ejs | Unlicense, MIT, ISC | https://github.com/yt-dlp/ejs |
| pypdf | BSD-3-Clause | https://github.com/py-pdf/pypdf |
| requests | Apache-2.0 | https://github.com/psf/requests |
| urllib3, charset-normalizer, Brotli | MIT | PyPI |
| idna | BSD-3-Clause | PyPI |
| certifi | MPL-2.0 | https://github.com/certifi/python-certifi |

Exact versions and checksums: `COMPONENTS.json`. The optional yt-dlp dependency mutagen (GPL) is deliberately not included.

Loaded only after confirmation, not part of the installer: Faster-Whisper (MIT), CTranslate2 (MIT), PyAV (BSD-3-Clause, contains FFmpeg libraries), ONNX Runtime (MIT), Whisper models converted by Systran and Mobius Labs (MIT according to their model cards), Argos Translate (MIT/CC0) with individually licensed language models.

The MIT licence of TranscriptFlow covers its own code only, not these components, YouTube captions, videos, models or the Grätzl brand.

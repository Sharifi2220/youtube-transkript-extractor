# Prime Discovery Lab

Independent experimental mathematical research, hosted in a dedicated subdirectory alongside the YouTube Transcript Extractor. It is not a feature or dependency of the transcript app. No app files or workflows are modified.

Goal: reduce total computational cost of discovering and rigorously certifying previously unknown large primes. No record prime, world-leading algorithm, novel theorem, or prize eligibility has been established.

Start with [ROADMAP.md](ROADMAP.md), [experiments/gfn_screen.py](experiments/gfn_screen.py) and [tests/test_gfn_screen.py](tests/test_gfn_screen.py). The portable baseline is a fresh, small reimplementation of the exact GFN pre-sieve idea from prototype v4, not the complete historical archive or optimized C implementation. Candidate survivors are not primes. Do not use any generated numbers as cryptographic keys.

Public scope: ordinary original research code and non-sensitive reports only. Keep possible record discoveries and their identifying candidate coordinates private until independent verification, award eligibility checks and owner authorization. No automatic merging into the host application's main branch.

Run from this directory using Python 3.11+:
```sh
python -m unittest discover -s tests -v
python experiments/gfn_screen.py --n 8 --start 2 --count 100 --tmax 100
```

Source code from this independent project is intended for open-source publication under the host's MIT license, subject to owner approval and third-party rights; no external source code is bundled.

## Related tools

[TranscriptFlow public development preview](https://github.com/Sharifi2220/youtube-transkript-extractor/tree/preview/transcriptflow-v0.2.0) and [repository overview](https://github.com/Sharifi2220/youtube-transkript-extractor). These are independent projects; no shared application or mathematical runtime. Only non-sensitive research is public.

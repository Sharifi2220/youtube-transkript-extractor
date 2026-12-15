"""Independent QA contract checks for the public TranscriptFlow preview."""
import ast
import json
from pathlib import Path
import urllib.request

import pytest
from hypothesis import given, settings, strategies as st

from local_translate import chunks, choose_path, validate

APP = Path(__file__).resolve().parents[1] / "app"

@given(st.text(alphabet=st.characters(blacklist_categories=("Cs",), blacklist_characters="\r\n"), min_size=1, max_size=4000).filter(lambda s: bool(s.strip())))
@settings(max_examples=80, deadline=None)
def test_chunk_transport(text):
    parts = list(chunks(text))
    assert "".join("".join(part.split()) for _, part in parts) == "".join(text.split())
    assert all(len(part) <= 900 for kind, part in parts if kind == "text")

@given(st.sampled_from(["fa", "de", "ar", "tr", "en"]))
def test_same_language_rejected(lang):
    with pytest.raises(ValueError):
        validate(lang, lang, "sample")

def test_persian_pivot_contract():
    assert choose_path({("fa", "en"), ("en", "de")}, "fa", "de") == [("fa", "en"), ("en", "de")]

def test_real_model_index_contract():
    # Match the configured constant, rather than substituting a known good URL.
    tree = ast.parse((APP / "local_translate.py").read_text(encoding="utf-8"))
    values = [n.value.value for n in ast.walk(tree)
              if isinstance(n, ast.keyword) and n.arg == "ARGOS_PACKAGE_INDEX"
              and isinstance(n.value, ast.Constant) and isinstance(n.value.value, str)]
    assert len(set(values)) == 1, "Model index configuration changed; review its contract"
    base = values[0]
    assert base.startswith("https://raw.githubusercontent.com/argosopentech/argospm-index/")
    assert base.endswith("/"), f"Argos appends index.json directly: {base}index.json"
    with urllib.request.urlopen(base + "index.json", timeout=20) as response:
        packages = json.load(response)
    pairs = {(p.get("from_code"), p.get("to_code")) for p in packages}
    assert choose_path(pairs, "fa", "en")
    assert choose_path(pairs, "fa", "de")

def test_browser_real_local_import():
    from threading import Thread
    from modern_app import Server
    from playwright.sync_api import sync_playwright, expect
    server = Server()
    thread = Thread(target=server.serve_forever, daemon=True)
    thread.start()
    try:
        with sync_playwright() as p:
            browser = p.chromium.launch()
            page = browser.new_page(viewport={"width": 1280, "height": 800})
            errors = []
            page.on("pageerror", lambda exc: errors.append(str(exc)))
            page.goto(server.origin + "/#" + server.token)
            page.locator("#tab-file").click()
            page.locator("#file").set_input_files({
                "name": "sample.txt", "mimeType": "text/plain",
                "buffer": "سلام دنیا\nHello world".encode("utf-8"),
            })
            expect(page.locator("#output")).to_have_value("سلام دنیا\nHello world", timeout=20000)
            page.locator("#show-translation").click()
            expect(page.locator("#translation-toolbar")).to_be_visible()
            assert not errors, errors
            browser.close()
    finally:
        server.shutdown()
        server.server_close()
        thread.join(timeout=5)

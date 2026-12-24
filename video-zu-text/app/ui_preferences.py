"""Local UI preference and native dialog localization; no user content stored."""
import json, os, tempfile
from pathlib import Path
from functools import lru_cache
LANGUAGES=frozenset(('de','en','fa','ar','tr','es','fr','it','pt','pl','uk','hi','zh','ru','id'))
BASE=Path(__file__).resolve().parent

def location():
    if os.name=='nt':
        base=os.environ.get('LOCALAPPDATA')
        if not base:raise OSError('LOCALAPPDATA missing')
        root=Path(base)/'TranscriptFlow'
    else:
        root=Path(os.environ.get('XDG_CONFIG_HOME') or (Path.home()/'.config'))/'TranscriptFlow'
    for path in (root,root/'ui-language.json'):
        try:
            if path.is_symlink() or getattr(path.lstat(),'st_file_attributes',0)&0x400:raise OSError('Unsafe preference path')
        except FileNotFoundError:pass
    return root/'ui-language.json'

def read_language():
    try:
        path=location()
        if not path.is_file() or path.stat().st_size>256:return None
        value=json.loads(path.read_text(encoding='utf-8')).get('language')
        return value if isinstance(value,str) and value in LANGUAGES else None
    except (OSError,ValueError,TypeError,AttributeError):return None

def save_language(value):
    if not isinstance(value,str) or value not in LANGUAGES:raise ValueError('Invalid interface language')
    path=location();path.parent.mkdir(parents=True,exist_ok=True)
    fd,tmp=tempfile.mkstemp(prefix='tf-language-',dir=path.parent)
    try:
        with os.fdopen(fd,'w',encoding='utf-8') as f:json.dump({'language':value},f)
        os.replace(tmp,path)
    finally:
        if os.path.exists(tmp):os.unlink(tmp)

# Small whitelisted display settings. The random local port makes browser storage forget them.
SETTINGS={'theme':('system','light','dark'),'speech_model':('base','small','turbo'),'caption_preset':('original','youtube','shorts','word'),'frame_rate':('24','25','30','50','60')}

def read_settings():
    try:
        path=location().with_name('ui-settings.json')
        if path.is_symlink() or not path.is_file() or path.stat().st_size>1024:return {}
        value=json.loads(path.read_text(encoding='utf-8'))
        return {k:v for k,v in value.items() if v in SETTINGS.get(k,())}
    except (OSError,ValueError,TypeError,AttributeError):return {}

def save_setting(name,value):
    if not isinstance(name,str) or not isinstance(value,str) or value not in SETTINGS.get(name,()):raise ValueError('Invalid setting')
    path=location().with_name('ui-settings.json');path.parent.mkdir(parents=True,exist_ok=True)
    if path.is_symlink():raise OSError('Unsafe preference path')
    data={**read_settings(),name:value}
    fd,tmp=tempfile.mkstemp(prefix='tf-settings-',dir=path.parent)
    try:
        with os.fdopen(fd,'w',encoding='utf-8') as f:json.dump(data,f)
        os.replace(tmp,path)
    finally:
        if os.path.exists(tmp):os.unlink(tmp)

@lru_cache(maxsize=1)
def catalog():
    try:return json.loads((BASE/'locales.json').read_text(encoding='utf-8'))
    except (OSError,ValueError):return {}

def native_text(key):
    language=os.environ.get('TF_UI_LANG','de')
    if language=='de':return key
    if language not in LANGUAGES:language='en'
    row=catalog().get(key,{})
    return row.get(language) or row.get('en') or key

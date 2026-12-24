"""Local text extraction; no macros, OCR, document upload or invented timestamps."""
import base64, io, zipfile, re
from pathlib import Path
from xml.etree import ElementTree as ET
MAX=8*1024*1024
MAX_TEXT=500_000
NS='{http://schemas.openxmlformats.org/wordprocessingml/2006/main}'

def extract(req):
    name=Path(req['name']).name
    ext=Path(name).suffix.lower(); warning=''
    if ext in ('.txt','.md'):
        text=req.get('raw','')
    elif ext in ('.docx','.pdf'):
        blob=base64.b64decode(req['encoded'],validate=True)
        if len(blob)>MAX:raise ValueError('Datei ist größer als 8 MB.')
        if ext=='.docx':
            with zipfile.ZipFile(io.BytesIO(blob)) as z:
                member=z.getinfo('word/document.xml')
                if member.file_size>16*1024*1024:raise ValueError('Word-Dokument ist zu groß.')
                xml=z.read(member)
                xml_text=xml.decode('utf-16' if xml.startswith((b'\xff\xfe',b'\xfe\xff')) else 'utf-8-sig')
                if re.search(r'<!\s*(?:DOCTYPE|ENTITY)',xml_text,re.I):raise ValueError('Unzulässige XML-Deklaration.')
                root=ET.fromstring(xml_text)
                def paragraph_text(paragraph):
                    parts=[]
                    for n in paragraph.iter():
                        if n.tag==NS+'t':parts.append(n.text or '')
                        elif n.tag==NS+'tab':parts.append('\t')
                        elif n.tag in (NS+'br',NS+'cr'):parts.append('\n')
                    return ''.join(parts)
                text='\n\n'.join(paragraph_text(p) for p in root.iter(NS+'p'))
        else:
            from pypdf import PdfReader
            pdf=PdfReader(io.BytesIO(blob),strict=False)
            if pdf.is_encrypted:raise ValueError('Geschütztes PDF: bitte zuerst entsperren.')
            if len(pdf.pages)>300:raise ValueError('PDF hat mehr als 300 Seiten. Bitte aufteilen.')
            parts=[];total=0;empty=0
            for p in pdf.pages:
                value=p.extract_text() or '';total+=len(value)
                if total>MAX_TEXT:raise ValueError('Dokumenttext zu lang. Bitte aufteilen.')
                if not value.strip():empty+=1
                parts.append(value)
            if empty==len(pdf.pages):raise ValueError('PDF enthält keinen erkennbaren Text. Für Scans ist OCR nötig; derzeit nicht unterstützt.')
            if empty:warning=f'{empty} PDF-Seite(n) ohne extrahierbaren Text. Bitte Original prüfen; OCR wird noch nicht unterstützt.'
            text='\n\n'.join(parts)
    else:raise ValueError('Bitte TXT, Markdown, DOCX oder PDF auswählen.')
    if not isinstance(text,str) or not text.strip():raise ValueError('Das Dokument enthält keinen lesbaren Text.')
    if len(text)>MAX_TEXT:raise ValueError('Dokumenttext zu lang. Bitte aufteilen.')
    return dict(text=text,content=text,title=name,source='Lokales Dokument',tracks=[],selected=0,language='',srt='',vtt='',engine='Lokale Textextraktion',warning=warning)

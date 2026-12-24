"""0.5.0 catalogue entries. German source | English | Persian | Arabic | Turkish."""
import json
from pathlib import Path
F=Path(__file__).parent/'app'/'locales.json'
T='''Aus Sprache werden Text, Untertitel und Kapitel.|Turn speech into text, captions and chapters.|گفتار به متن، زیرنویس و فصل تبدیل می‌شود.|حوّل الكلام إلى نص وترجمات وفصول.|Konuşmayı metne, altyazıya ve bölümlere dönüştür.
Eigene Videos: Lade die Untertitel in YouTube Studio herunter und öffne die Datei hier. Das funktioniert auch bei Abruflimits.|Your own videos: download the captions in YouTube Studio and open the file here. This also works when requests are limited.|ویدیوهای خودتان: زیرنویس را از YouTube Studio دانلود و فایل را اینجا باز کنید. این روش هنگام محدودیت یوتیوب هم کار می‌کند.|فيديوهاتك الخاصة: نزّل الترجمة من YouTube Studio وافتح الملف هنا. يعمل ذلك حتى عند تقييد الطلبات.|Kendi videoların: altyazıyı YouTube Studio'dan indir ve dosyayı burada aç. İstek sınırı olsa da çalışır.
Genauigkeit|Accuracy|دقت|الدقة|Doğruluk
Schnell (148 MB)|Fast (148 MB)|سریع (۱۴۸ مگابایت)|سريع (148 MB)|Hızlı (148 MB)
Genauer (486 MB)|More accurate (486 MB)|دقیق‌تر (۴۸۶ مگابایت)|أدق (486 MB)|Daha doğru (486 MB)
Sehr genau, langsamer (1,6 GB)|Very accurate, slower (1.6 GB)|خیلی دقیق، کندتر (۱٫۶ گیگابایت)|دقيق جدًا، أبطأ (1.6 GB)|Çok doğru, daha yavaş (1,6 GB)
Sprache der Aufnahme|Language of the recording|زبان فایل صوتی یا ویدیو|لغة التسجيل|Kaydın dili
Automatisch erkennen|Detect automatically|تشخیص خودکار|اكتشاف تلقائي|Otomatik algıla
Fehlt Deno, installiere TranscriptFlow neu. YouTube kann den Zugriff auch bei korrekter Installation beschränken.|If Deno is missing, reinstall TranscriptFlow. YouTube may limit access even with a correct installation.|اگر Deno وجود ندارد، TranscriptFlow را دوباره نصب کنید. یوتیوب ممکن است حتی با نصب درست هم دسترسی را محدود کند.|إذا كان Deno مفقودًا فأعد تثبيت TranscriptFlow. قد يقيّد YouTube الوصول حتى مع التثبيت الصحيح.|Deno yoksa TranscriptFlow'u yeniden kur. YouTube doğru kurulumda bile erişimi sınırlayabilir.
YouTube-Modul aktualisieren|Update YouTube module|به‌روزرسانی بخش یوتیوب|تحديث وحدة YouTube|YouTube modülünü güncelle
Klappt der YouTube-Abruf nicht mehr, hilft meist die Aktualisierung des YouTube-Moduls. Dafür ist Internet nötig.|If YouTube retrieval stops working, updating the YouTube module usually helps. This needs internet access.|اگر دریافت از یوتیوب دیگر کار نکرد، معمولاً به‌روزرسانی بخش یوتیوب کمک می‌کند. برای این کار اینترنت لازم است.|إذا توقف الجلب من YouTube فغالبًا يفيد تحديث وحدة YouTube. يلزم اتصال بالإنترنت.|YouTube'dan metin alınamıyorsa genellikle YouTube modülünü güncellemek yardımcı olur. İnternet gerekir.
YouTube-Modul wird aktualisiert …|Updating YouTube module …|بخش یوتیوب به‌روزرسانی می‌شود …|جارٍ تحديث وحدة YouTube …|YouTube modülü güncelleniyor …
YouTube-Modul ist bereits aktuell.|The YouTube module is already up to date.|بخش یوتیوب به‌روز است.|وحدة YouTube محدّثة بالفعل.|YouTube modülü zaten güncel.
YouTube-Modul aktualisiert.|YouTube module updated.|بخش یوتیوب به‌روزرسانی شد.|تم تحديث وحدة YouTube.|YouTube modülü güncellendi.
YouTube-Modul konnte nicht aktualisiert werden. Internetverbindung prüfen; die bisherige Version bleibt aktiv.|The YouTube module could not be updated. Check your internet connection; the previous version stays active.|به‌روزرسانی بخش یوتیوب انجام نشد. اینترنت را بررسی کنید؛ نسخهٔ قبلی فعال می‌ماند.|تعذّر تحديث وحدة YouTube. تحقق من الاتصال؛ يبقى الإصدار السابق فعالًا.|YouTube modülü güncellenemedi. İnternet bağlantını denetle; önceki sürüm etkin kalır.
Für Creator|For creators|برای تولیدکننده‌های محتوا|لصنّاع المحتوى|İçerik üreticileri için
Für Creator ↓|For creators ↓|برای تولیدکننده‌های محتوا ↓|لصنّاع المحتوى ↓|İçerik üreticileri için ↓
Untertitel, Kapitel, Shorts-Ideen und Texte für dein Video. Alles wird auf deinem Computer berechnet.|Captions, chapters, Shorts ideas and texts for your video. Everything is calculated on your computer.|زیرنویس، فصل‌بندی، ایدهٔ شورتس و متن برای ویدیوی شما. همه‌چیز روی کامپیوتر خودتان انجام می‌شود.|ترجمات وفصول وأفكار Shorts ونصوص لفيديوهاتك. تتم كل الحسابات على جهازك.|Videon için altyazı, bölümler, Shorts fikirleri ve metinler. Her şey bilgisayarında hesaplanır.
Dauer|Duration|مدت|المدة|Süre
Wörter pro Minute|Words per minute|کلمه در دقیقه|كلمة في الدقيقة|Dakikada kelime
Fülllaute|Filler sounds|صداهای اضافه|أصوات الحشو|Dolgu sesleri
Längste Pause|Longest pause|بلندترین مکث|أطول توقف|En uzun duraklama
Lesezeit|Reading time|زمان خواندن|وقت القراءة|Okuma süresi
Werkzeug|Tool|ابزار|الأداة|Araç
Untertitel|Captions|زیرنویس|الترجمات|Altyazılar
Kapitel|Chapters|فصل‌ها|الفصول|Bölümler
Shorts-Ideen|Shorts ideas|ایده‌های شورتس|أفكار Shorts|Shorts fikirleri
Beschreibung und Stichwörter|Description and tags|توضیحات و کلیدواژه‌ها|الوصف والكلمات المفتاحية|Açıklama ve etiketler
KI-Vorlagen|AI prompts|متن آماده برای هوش مصنوعی|قوالب للذكاء الاصطناعي|Yapay zekâ şablonları
Lade zuerst ein Transkript. Dann erscheinen hier deine Werkzeuge.|Load a transcript first. Your tools will then appear here.|اول یک متن بارگذاری کنید. بعد ابزارها اینجا ظاهر می‌شوند.|حمّل نصًا أولًا، ثم تظهر أدواتك هنا.|Önce bir metin yükle. Araçların burada görünür.
Suchen|Find|جستجو|بحث|Bul
Ersetzen durch|Replace with|جایگزین با|استبدال بـ|Şununla değiştir
Alle ersetzen|Replace all|جایگزینی همه|استبدال الكل|Tümünü değiştir
Fülllaute entfernen|Remove filler sounds|حذف صداهای اضافه|إزالة أصوات الحشو|Dolgu seslerini kaldır
Rückgängig|Undo|برگرداندن|تراجع|Geri al
Klicke in eine Zeile und verbessere den Text. Änderungen gelten auch für das Transkript und alle Exporte.|Click a line and correct the text. Changes also apply to the transcript and all exports.|روی یک خط کلیک و متن را اصلاح کنید. تغییرات در متن اصلی و همهٔ خروجی‌ها هم اعمال می‌شود.|انقر على سطر وصحّح النص. تنطبق التغييرات على النص وجميع الملفات المصدّرة.|Bir satıra tıkla ve metni düzelt. Değişiklikler metne ve tüm dışa aktarımlara uygulanır.
Untertitelzeilen|Caption lines|خط‌های زیرنویس|أسطر الترجمة|Altyazı satırları
Zurück|Back|قبلی|السابق|Geri
Weiter|Next|بعدی|التالي|İleri
Untertiteldatei|Caption file|فایل زیرنویس|ملف الترجمة|Altyazı dosyası
Aufteilung|Layout|تقسیم‌بندی|التقسيم|Düzen
Wie im Transkript|As in the transcript|مثل متن اصلی|كما في النص|Metindeki gibi
YouTube: 2 Zeilen, je 42 Zeichen|YouTube: 2 lines, 42 characters each|یوتیوب: ۲ خط، هر خط ۴۲ نویسه|YouTube: سطران، 42 حرفًا لكل سطر|YouTube: 2 satır, 42'şer karakter
Shorts, Reels, TikTok: kurze Blöcke|Shorts, Reels, TikTok: short blocks|شورتس، ریلز، تیک‌تاک: تکه‌های کوتاه|Shorts وReels وTikTok: مقاطع قصيرة|Shorts, Reels, TikTok: kısa bloklar
Wort für Wort|Word by word|کلمه به کلمه|كلمة بكلمة|Kelime kelime
Echte Wortzeiten|Real word timing|زمان واقعی کلمه‌ها|توقيت حقيقي للكلمات|Gerçek kelime zamanları
Wortzeiten geschätzt|Estimated word timing|زمان کلمه‌ها تخمینی است|توقيت الكلمات تقديري|Kelime zamanları tahmini
Anzahl|Number|تعداد|العدد|Sayı
Automatisch|Automatic|خودکار|تلقائي|Otomatik
Neu vorschlagen|Suggest again|پیشنهاد دوباره|اقتراح جديد|Yeniden öner
Kapitel hinzufügen|Add chapter|افزودن فصل|إضافة فصل|Bölüm ekle
Vorschläge aus dem Wortschatz deines Textes. Bitte Titel prüfen und anpassen.|Suggestions based on the words in your text. Please check and adjust the titles.|پیشنهادها از کلمه‌های متن شما ساخته شده‌اند. لطفاً عنوان‌ها را بررسی و اصلاح کنید.|اقتراحات مبنية على كلمات نصك. يرجى مراجعة العناوين وتعديلها.|Öneriler metnindeki kelimelerden oluşur. Lütfen başlıkları denetle ve düzenle.
Kapitel kopieren|Copy chapters|کپی فصل‌ها|نسخ الفصول|Bölümleri kopyala
Länge|Length|طول|الطول|Uzunluk
15 bis 30 Sekunden|15 to 30 seconds|۱۵ تا ۳۰ ثانیه|من 15 إلى 30 ثانية|15–30 saniye
20 bis 60 Sekunden|20 to 60 seconds|۲۰ تا ۶۰ ثانیه|من 20 إلى 60 ثانية|20–60 saniye
1 bis 3 Minuten|1 to 3 minutes|۱ تا ۳ دقیقه|من دقيقة إلى 3 دقائق|1–3 dakika
Mögliche Ausschnitte, gefunden über Fragen, Schlüsselwörter, Tempo und Pausen. Du entscheidest, was wirklich passt.|Possible clips, found through questions, key words, pace and pauses. You decide what really fits.|بخش‌های احتمالی که از روی پرسش‌ها، کلیدواژه‌ها، سرعت و مکث‌ها پیدا شده‌اند. تصمیم نهایی با شماست.|مقاطع محتملة وُجدت عبر الأسئلة والكلمات المفتاحية والسرعة والتوقفات. القرار لك.|Sorular, anahtar kelimeler, tempo ve duraklamalarla bulunan olası kesitler. Hangisinin uyduğuna sen karar verirsin.
Schnittmarken|Edit markers|نشانه‌های تدوین|علامات المونتاج|Kurgu işaretleri
Kapitel und Shorts-Ideen als Marken für dein Schnittprogramm.|Chapters and Shorts ideas as markers for your editing software.|فصل‌ها و ایده‌های شورتس به شکل نشانه برای برنامهٔ تدوین.|الفصول وأفكار Shorts كعلامات لبرنامج المونتاج.|Bölümler ve Shorts fikirleri, kurgu programın için işaret olarak.
Bilder pro Sekunde|Frames per second|فریم در ثانیه|إطار في الثانية|Saniyedeki kare
Tabelle (.csv)|Table (.csv)|جدول (.csv)|جدول (.csv)|Tablo (.csv)
Stichwörter für YouTube|Tags for YouTube|کلیدواژه‌ها برای یوتیوب|كلمات مفتاحية لـ YouTube|YouTube etiketleri
Beschreibung|Description|توضیحات|الوصف|Açıklama
Entwurf mit Kapiteln und Hashtags. Ergänze die ersten zwei Zeilen selbst: Sie sind in der Suche sichtbar.|Draft with chapters and hashtags. Write the first two lines yourself: they are visible in search.|پیش‌نویس با فصل‌ها و هشتگ‌ها. دو خط اول را خودتان بنویسید، چون در جستجو دیده می‌شوند.|مسودة بالفصول والوسوم. اكتب أول سطرين بنفسك لأنهما يظهران في البحث.|Bölümler ve etiketlerle taslak. İlk iki satırı kendin yaz: aramada görünür.
Aufgabe|Task|کار|المهمة|Görev
Titelideen|Title ideas|ایدهٔ عنوان|أفكار للعناوين|Başlık fikirleri
Videobeschreibung|Video description|توضیحات ویدیو|وصف الفيديو|Video açıklaması
Drehbuch für Shorts|Script for Shorts|سناریوی شورتس|نص لمقاطع Shorts|Shorts senaryosu
Blogartikel|Blog article|مقالهٔ وبلاگ|مقال مدونة|Blog yazısı
Beiträge für soziale Medien|Social media posts|پست شبکه‌های اجتماعی|منشورات للتواصل الاجتماعي|Sosyal medya gönderileri
Newsletter|Newsletter|خبرنامه|نشرة بريدية|Bülten
Zusammenfassung|Summary|خلاصه|ملخص|Özet
Transkript korrigieren|Correct transcript|اصلاح متن|تصحيح النص|Metni düzelt
Sprache der Antwort|Language of the answer|زبان پاسخ|لغة الإجابة|Yanıtın dili
Zielgruppe (freiwillig)|Audience (optional)|مخاطب (اختیاری)|الجمهور (اختياري)|Hedef kitle (isteğe bağlı)
Vorlage|Prompt|متن آماده|القالب|Şablon
Vorlage kopieren|Copy prompt|کپی متن آماده|نسخ القالب|Şablonu kopyala
Füge die Vorlage in ChatGPT, Claude oder Gemini ein. TranscriptFlow sendet nichts. Erst beim Einfügen verlässt der Text deinen Computer.|Paste the prompt into ChatGPT, Claude or Gemini. TranscriptFlow sends nothing. The text leaves your computer only when you paste it.|متن آماده را در ChatGPT، Claude یا Gemini جای‌گذاری کنید. TranscriptFlow چیزی ارسال نمی‌کند. متن فقط وقتی خودتان آن را جای‌گذاری کنید از کامپیوتر خارج می‌شود.|ألصق القالب في ChatGPT أو Claude أو Gemini. لا يرسل TranscriptFlow شيئًا. لا يغادر النص جهازك إلا عند لصقه.|Şablonu ChatGPT, Claude veya Gemini'ye yapıştır. TranscriptFlow hiçbir şey göndermez. Metin ancak yapıştırdığında bilgisayarından çıkar.
Ein kostenloses Werkzeug von Grätzl Haustechnik Wien.|A free tool by Grätzl Haustechnik Vienna.|ابزاری رایگان از Grätzl Haustechnik وین.|أداة مجانية من Grätzl Haustechnik فيينا.|Grätzl Haustechnik Viyana'dan ücretsiz bir araç.
TranscriptFlow · Automatisch erzeugte Texte können Fehler enthalten.|TranscriptFlow · Automatically generated texts may contain errors.|TranscriptFlow · متن‌های خودکار ممکن است خطا داشته باشند.|TranscriptFlow · قد تحتوي النصوص الآلية على أخطاء.|TranscriptFlow · Otomatik metinler hata içerebilir.
Dieser Text hat keine Zeitmarken.|This text has no timestamps.|این متن زمان‌بندی ندارد.|لا يحتوي هذا النص على توقيت.|Bu metinde zaman bilgisi yok.
Beginnt bei|Starts at|شروع از|يبدأ عند|Başlangıç
Stelle auf YouTube öffnen|Open this moment on YouTube|باز کردن این لحظه در یوتیوب|فتح هذا الموضع على YouTube|Bu anı YouTube'da aç
Untertitel bei|Caption at|زیرنویس در|ترجمة عند|Altyazı:
An der Schreibmarke teilen|Split at the cursor|تقسیم از جای نشانگر|تقسيم عند المؤشر|İmleçten böl
Mit nächster Zeile verbinden|Join with next line|اتصال به خط بعدی|دمج مع السطر التالي|Sonraki satırla birleştir
Zeile löschen|Delete line|حذف خط|حذف السطر|Satırı sil
Setze die Schreibmarke zuerst zwischen zwei Wörter.|First place the cursor between two words.|اول نشانگر را بین دو کلمه بگذارید.|ضع المؤشر أولًا بين كلمتين.|Önce imleci iki kelimenin arasına getir.
Keine passende Zeile gefunden.|No matching line found.|خطی پیدا نشد.|لم يُعثر على سطر مطابق.|Eşleşen satır bulunamadı.
ersetzt|replaced|جایگزین شد|تم الاستبدال|değiştirildi
Fülllaute entfernt. Rückgängig ist möglich.|filler sounds removed. You can undo this.|صدای اضافه حذف شد. می‌توانید برگردانید.|من أصوات الحشو أُزيلت. يمكنك التراجع.|dolgu sesi kaldırıldı. Geri alabilirsin.
Änderung übernommen.|Change applied.|تغییر اعمال شد.|تم تطبيق التغيير.|Değişiklik uygulandı.
Rückgängig gemacht.|Undone.|برگردانده شد.|تم التراجع.|Geri alındı.
Das Original wurde geändert. Übersetzung bei Bedarf neu erstellen.|The original was changed. Translate again if needed.|متن اصلی تغییر کرد. در صورت نیاز دوباره ترجمه کنید.|تم تغيير الأصل. أعد الترجمة عند الحاجة.|Özgün metin değişti. Gerekirse yeniden çevir.
Einleitung|Introduction|مقدمه|مقدمة|Giriş
Für Kapitel ist dieses Video zu kurz (mindestens 30 Sekunden).|This video is too short for chapters (at least 30 seconds).|این ویدیو برای فصل‌بندی کوتاه است (حداقل ۳۰ ثانیه).|هذا الفيديو قصير جدًا للفصول (30 ثانية على الأقل).|Bu video bölümler için çok kısa (en az 30 saniye).
Die Kapitel erfüllen die Vorgaben von YouTube.|The chapters meet the YouTube requirements.|فصل‌ها با قواعد یوتیوب هماهنگ‌اند.|تستوفي الفصول متطلبات YouTube.|Bölümler YouTube kurallarına uygun.
Kapitel löschen|Delete chapter|حذف فصل|حذف الفصل|Bölümü sil
Beginn|Start|شروع|البداية|Başlangıç
Titel|Title|عنوان|العنوان|Başlık
Bitte eine Zeit im Format 01:30 eingeben.|Please enter a time such as 01:30.|لطفاً زمان را به شکل 01:30 وارد کنید.|يرجى إدخال وقت مثل 01:30.|Lütfen 01:30 biçiminde bir süre gir.
Deine geänderten Kapitel durch neue Vorschläge ersetzen?|Replace your edited chapters with new suggestions?|فصل‌های ویرایش‌شده با پیشنهادهای جدید جایگزین شوند؟|هل تريد استبدال فصولك المعدّلة باقتراحات جديدة؟|Düzenlediğin bölümler yeni önerilerle değiştirilsin mi?
Kein passender Ausschnitt in dieser Länge gefunden.|No suitable clip of this length found.|بخش مناسبی با این طول پیدا نشد.|لم يُعثر على مقطع مناسب بهذا الطول.|Bu uzunlukta uygun kesit bulunamadı.
Auf YouTube ansehen|Watch on YouTube|دیدن در یوتیوب|مشاهدة على YouTube|YouTube'da izle
Untertitel für den Ausschnitt (.srt)|Captions for this clip (.srt)|زیرنویس این بخش (.srt)|ترجمة هذا المقطع (.srt)|Bu kesitin altyazısı (.srt)
Text kopieren|Copy text|کپی متن|نسخ النص|Metni kopyala
[Worum geht es? Was hat man davon?]|[What is it about? What is the benefit?]|[موضوع چیست؟ چه فایده‌ای دارد؟]|[ما الموضوع؟ وما الفائدة؟]|[Konu ne? Ne faydası var?]
Zeichen|characters|نویسه|حرف|karakter
Sehr lang: Manche KI-Dienste kürzen den Text.|Very long: some AI services shorten the text.|خیلی طولانی: بعضی سرویس‌های هوش مصنوعی متن را کوتاه می‌کنند.|طويل جدًا: قد تقتطع بعض خدمات الذكاء الاصطناعي النص.|Çok uzun: bazı yapay zekâ hizmetleri metni kısaltır.
Audio und Video bitte über die Schaltfläche auswählen.|Please choose audio and video with the button.|لطفاً صدا و ویدیو را با دکمه انتخاب کنید.|يرجى اختيار الصوت والفيديو عبر الزر.|Ses ve videoyu lütfen düğmeyle seç.
Beginnt mit einer Frage|Starts with a question|با پرسش شروع می‌شود|يبدأ بسؤال|Soruyla başlıyor
Starker Einstieg|Strong opening|شروع قوی|بداية قوية|Güçlü giriş
Konkrete Zahl|Concrete number|عدد مشخص|رقم محدد|Somut sayı
Trifft das Hauptthema|On the main topic|دربارهٔ موضوع اصلی|ضمن الموضوع الرئيسي|Ana konuyla ilgili
Hohes Tempo|Fast pace|سرعت بالا|إيقاع سريع|Yüksek tempo
Klares Ende|Clear ending|پایان روشن|نهاية واضحة|Net bitiş
YouTube braucht mindestens drei Kapitel.|YouTube needs at least three chapters.|یوتیوب حداقل سه فصل لازم دارد.|يتطلب YouTube ثلاثة فصول على الأقل.|YouTube en az üç bölüm ister.
Das erste Kapitel muss bei 00:00 beginnen.|The first chapter must start at 00:00.|فصل اول باید از 00:00 شروع شود.|يجب أن يبدأ الفصل الأول عند 00:00.|İlk bölüm 00:00'da başlamalı.
Die Zeiten müssen aufsteigend sein.|The times must be ascending.|زمان‌ها باید صعودی باشند.|يجب أن تكون الأوقات تصاعدية.|Zamanlar artan sırada olmalı.
Jedes Kapitel muss mindestens 10 Sekunden dauern.|Each chapter must last at least 10 seconds.|هر فصل باید حداقل ۱۰ ثانیه باشد.|يجب ألا يقل كل فصل عن 10 ثوانٍ.|Her bölüm en az 10 saniye sürmeli.
Ein Kapitel hat noch keinen Titel.|One chapter has no title yet.|یک فصل هنوز عنوان ندارد.|أحد الفصول بلا عنوان.|Bir bölümün başlığı yok.'''
# Main labels for the other interface languages; remaining texts fall back to English as before.
L='es fr it pt pl uk hi zh ru id'.split()
M={'Für Creator':'Para creadores|Pour les créateurs|Per i creator|Para criadores|Dla twórców|Для авторів|क्रिएटर के लिए|创作者工具|Для авторов|Untuk kreator',
'Untertitel':'Subtítulos|Sous-titres|Sottotitoli|Legendas|Napisy|Субтитри|उपशीर्षक|字幕|Субтитры|Takarir','Kapitel':'Capítulos|Chapitres|Capitoli|Capítulos|Rozdziały|Розділи|अध्याय|章节|Главы|Bab',
'Shorts-Ideen':'Ideas para Shorts|Idées de Shorts|Idee per Shorts|Ideias para Shorts|Pomysły na Shorts|Ідеї для Shorts|Shorts के विचार|Shorts 创意|Идеи для Shorts|Ide Shorts',
'Beschreibung und Stichwörter':'Descripción y etiquetas|Description et mots-clés|Descrizione e tag|Descrição e etiquetas|Opis i tagi|Опис і теги|विवरण और टैग|简介与标签|Описание и теги|Deskripsi dan tag',
'KI-Vorlagen':'Plantillas de IA|Modèles pour l’IA|Modelli per l’IA|Modelos para IA|Szablony AI|Шаблони для ШІ|AI प्रॉम्प्ट|AI 提示词|Шаблоны для ИИ|Prompt AI',
'Suchen':'Buscar|Rechercher|Cerca|Procurar|Szukaj|Знайти|खोजें|查找|Найти|Cari','Ersetzen durch':'Reemplazar por|Remplacer par|Sostituisci con|Substituir por|Zamień na|Замінити на|इससे बदलें|替换为|Заменить на|Ganti dengan',
'Alle ersetzen':'Reemplazar todo|Tout remplacer|Sostituisci tutto|Substituir tudo|Zamień wszystko|Замінити все|सभी बदलें|全部替换|Заменить все|Ganti semua','Rückgängig':'Deshacer|Annuler|Annulla|Anular|Cofnij|Скасувати|पूर्ववत करें|撤销|Отменить|Urungkan',
'Fülllaute entfernen':'Quitar muletillas|Supprimer les hésitations|Rimuovi intercalari|Remover hesitações|Usuń wtrącenia|Прибрати звуки-паразити|भराव ध्वनियाँ हटाएँ|删除语气词|Убрать звуки-паразиты|Hapus bunyi pengisi',
'Fülllaute':'Muletillas|Hésitations|Intercalari|Hesitações|Wtrącenia|Звуки-паразити|भराव ध्वनियाँ|语气词|Звуки-паразиты|Bunyi pengisi',
'Dauer':'Duración|Durée|Durata|Duração|Czas trwania|Тривалість|अवधि|时长|Длительность|Durasi','Wörter pro Minute':'Palabras por minuto|Mots par minute|Parole al minuto|Palavras por minuto|Słowa na minutę|Слів за хвилину|शब्द प्रति मिनट|每分钟字词|Слов в минуту|Kata per menit',
'Längste Pause':'Pausa más larga|Plus longue pause|Pausa più lunga|Maior pausa|Najdłuższa pauza|Найдовша пауза|सबसे लंबा विराम|最长停顿|Самая долгая пауза|Jeda terpanjang','Lesezeit':'Tiempo de lectura|Temps de lecture|Tempo di lettura|Tempo de leitura|Czas czytania|Час читання|पढ़ने का समय|阅读时间|Время чтения|Waktu baca',
'Untertiteldatei':'Archivo de subtítulos|Fichier de sous-titres|File dei sottotitoli|Ficheiro de legendas|Plik napisów|Файл субтитрів|उपशीर्षक फ़ाइल|字幕文件|Файл субтитров|Berkas takarir','Aufteilung':'Distribución|Découpage|Suddivisione|Divisão|Podział|Поділ|विभाजन|分段|Разбивка|Tata letak',
'Kapitel kopieren':'Copiar capítulos|Copier les chapitres|Copia capitoli|Copiar capítulos|Kopiuj rozdziały|Копіювати розділи|अध्याय कॉपी करें|复制章节|Копировать главы|Salin bab','Kapitel hinzufügen':'Añadir capítulo|Ajouter un chapitre|Aggiungi capitolo|Adicionar capítulo|Dodaj rozdział|Додати розділ|अध्याय जोड़ें|添加章节|Добавить главу|Tambah bab',
'Vorlage kopieren':'Copiar plantilla|Copier le modèle|Copia modello|Copiar modelo|Kopiuj szablon|Копіювати шаблон|प्रॉम्प्ट कॉपी करें|复制提示词|Копировать шаблон|Salin prompt',
'Genauigkeit':'Precisión|Précision|Precisione|Precisão|Dokładność|Точність|सटीकता|准确度|Точность|Akurasi','Sprache der Aufnahme':'Idioma de la grabación|Langue de l’enregistrement|Lingua della registrazione|Idioma da gravação|Język nagrania|Мова запису|रिकॉर्डिंग की भाषा|录音语言|Язык записи|Bahasa rekaman',
'YouTube-Modul aktualisieren':'Actualizar módulo de YouTube|Mettre à jour le module YouTube|Aggiorna modulo YouTube|Atualizar módulo do YouTube|Zaktualizuj moduł YouTube|Оновити модуль YouTube|YouTube मॉड्यूल अपडेट करें|更新 YouTube 模块|Обновить модуль YouTube|Perbarui modul YouTube',
'Ein kostenloses Werkzeug von Grätzl Haustechnik Wien.':'Una herramienta gratuita de Grätzl Haustechnik Viena.|Un outil gratuit de Grätzl Haustechnik Vienne.|Uno strumento gratuito di Grätzl Haustechnik Vienna.|Uma ferramenta gratuita da Grätzl Haustechnik Viena.|Bezpłatne narzędzie Grätzl Haustechnik Wiedeń.|Безкоштовний інструмент Grätzl Haustechnik, Відень.|Grätzl Haustechnik वियना का निःशुल्क टूल।|Grätzl Haustechnik 维也纳提供的免费工具。|Бесплатный инструмент Grätzl Haustechnik, Вена.|Alat gratis dari Grätzl Haustechnik Wina.'}
d=json.loads(F.read_text(encoding='utf-8'))
for line in T.splitlines():
    k,*v=line.split('|'); assert len(v)==4,(len(v),line); d[k]=dict(zip(('en','fa','ar','tr'),v))
for k,v in M.items():
    v=v.split('|'); assert len(v)==10,(k,len(v)); d[k].update(zip(L,v))
F.write_text(json.dumps(d,ensure_ascii=False,separators=(',',':')),encoding='utf-8'); print(len(d))

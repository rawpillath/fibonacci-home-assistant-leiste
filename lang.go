package main

var locales = []struct{ code, name string }{{"de", "Deutsch"}, {"en", "English"}, {"tr", "Türkçe"}, {"ar", "العربية"}, {"ru", "Русский"}}
var translations = map[string][4]string{
	"Geräte sortieren und auswählen": {"Choose & sort devices", "Cihazları seç ve sırala", "اختيار الأجهزة وترتيبها", "Выбор и сортировка"},
	"Geräte sortieren":               {"Sort devices", "Cihazları sırala", "ترتيب الأجهزة", "Сортировка устройств"},
	"Mit ↑ und ↓ oder Ziehen sortieren. Name: ein- oder ausblenden.": {"Use ↑ and ↓ or drag to sort. Click a name to show or hide.", "↑ ve ↓ veya sürükleyerek sırala. Ada tıklayıp göster veya gizle.", "رتّب بالسهمين أو بالسحب. اضغط على الاسم للإظهار أو الإخفاء.", "Стрелки или перетаскивание: порядок. Имя: показать или скрыть."},
	"Farben anpassen":           {"Customize colors", "Renkleri özelleştir", "تخصيص الألوان", "Настройка цветов"},
	"Standardfarben":            {"Reset colors", "Varsayılan renkler", "الألوان الافتراضية", "Сбросить цвета"},
	"Kachel: An":                {"Tile: On", "Karo: Açık", "البلاطة: تشغيل", "Плитка: вкл."},
	"Kachel: Aus":               {"Tile: Off", "Karo: Kapalı", "البلاطة: إيقاف", "Плитка: выкл."},
	"Rollo-Füllung":             {"Shutter fill", "Perde dolgusu", "تعبئة الستارة", "Заполнение шторы"},
	"Kacheltext":                {"Tile text", "Karo metni", "نص البلاطة", "Текст плитки"},
	"Hintergrund":               {"Background", "Arka plan", "الخلفية", "Фон"},
	"Menüflächen":               {"Menu panels", "Menü panelleri", "لوحات القائمة", "Панели меню"},
	"Menübuttons":               {"Menu buttons", "Menü düğmeleri", "أزرار القائمة", "Кнопки меню"},
	"Haupttext":                 {"Primary text", "Ana metin", "النص الأساسي", "Основной текст"},
	"Nebentext":                 {"Secondary text", "İkincil metin", "النص الثانوي", "Вторичный текст"},
	"Akzent":                    {"Accent", "Vurgu", "اللون البارز", "Акцент"},
	"Aktiv-Markierung":          {"Active marker", "Etkin işareti", "علامة التفعيل", "Активная метка"},
	"Warnungen":                 {"Warnings", "Uyarılar", "التحذيرات", "Предупреждения"},
	"Layout und Breite":         {"Layout and width", "Düzen ve genişlik", "التخطيط والعرض", "Расположение и ширина"},
	"Ausrichtung":               {"Orientation", "Yön", "الاتجاه", "Ориентация"},
	"Vertikal":                  {"Vertical", "Dikey", "عمودي", "Вертикально"},
	"Horizontal":                {"Horizontal", "Yatay", "أفقي", "Горизонтально"},
	"Breite":                    {"Width", "Genişlik", "العرض", "Ширина"},
	"Schmaler":                  {"Narrower", "Daha dar", "أضيق", "Уже"},
	"Breiter":                   {"Wider", "Daha geniş", "أوسع", "Шире"},
	"Standard wiederherstellen": {"Restore defaults", "Varsayılana dön", "استعادة الإعدادات الافتراضية", "Сбросить настройки"},

	"Geräte festhalten und ziehen. Ein Tipp blendet ein oder aus.": {"Drag devices to reorder. Click to show or hide.", "Sıralamak için sürükle, göstermek veya gizlemek için tıkla.", "اسحب الأجهزة لإعادة ترتيبها. اضغط لإظهارها أو إخفائها.", "Перетащите для сортировки. Нажмите, чтобы показать или скрыть."},
	"Eingeblendete nach oben":                                {"Move visible devices to top", "Görünen cihazları üste taşı", "انقل الأجهزة المعروضة إلى الأعلى", "Видимые устройства вверх"},
	"Windows konnte die Fixierung nicht ändern.":             {"Windows could not change the pin setting.", "Windows sabitlemeyi değiştiremedi.", "تعذر على ويندوز تغيير التثبيت.", "Windows не удалось изменить закрепление."},
	"Name antippen zum Einblenden. Mit ↑ und ↓ verschieben.": {"Tap the name to show or hide. Use ↑ and ↓ to reorder.", "Göster veya gizle: ada dokun. ↑ ve ↓ ile sırala.", "اضغط على الاسم للإظهار أو الإخفاء. غيّر الترتيب بالسهمين ↑ و↓.", "Нажмите на имя для показа или скрытия. Меняйте порядок стрелками ↑ и ↓."},
	"Zuhause":                   {"Home", "Ev", "المنزل", "Дом"},
	"Geräte":                    {"Devices", "Cihazlar", "الأجهزة", "Устройства"},
	"Menü":                      {"Menu", "Menü", "القائمة", "Меню"},
	"Sprache":                   {"Language", "Dil", "اللغة", "Язык"},
	"Hilfe":                     {"Help", "Yardım", "مساعدة", "Помощь"},
	"Zurück":                    {"Back", "Geri", "رجوع", "Назад"},
	"Schließen":                 {"Close", "Kapat", "إغلاق", "Закрыть"},
	"Verbinden":                 {"Connect", "Bağlan", "اتصال", "Подключить"},
	"Verbindung läuft …":        {"Connecting…", "Bağlanıyor…", "جارٍ الاتصال…", "Подключение…"},
	"Demo ansehen":              {"Try demo", "Demoyu aç", "عرض تجريبي", "Открыть демо"},
	"Home-Assistant-Adresse":    {"Home Assistant address", "Home Assistant adresi", "عنوان Home Assistant", "Адрес Home Assistant"},
	"Langlebiger Zugriffstoken": {"Long-lived access token", "Uzun ömürlü erişim anahtarı", "رمز وصول طويل الأمد", "Долгосрочный токен доступа"},
	"Wenn die Adresse nicht funktioniert, bitte die IP deines Home Assistant eingeben.": {"If the address does not work, enter your Home Assistant IP address.", "Adres çalışmıyorsa Home Assistant IP adresini gir.", "إذا لم يعمل العنوان، أدخل عنوان IP الخاص بـ Home Assistant.", "Если адрес не работает, введите IP-адрес Home Assistant."},
	"Beispiel: 192.168.1.25 oder http://192.168.1.25:8123":                              {"Example: 192.168.1.25 or http://192.168.1.25:8123", "Örnek: 192.168.1.25 veya http://192.168.1.25:8123", "مثال: 192.168.1.25 أو http://192.168.1.25:8123", "Пример: 192.168.1.25 или http://192.168.1.25:8123"},
	"Token erstellen: Hilfe öffnen":                                                     {"Create a token: open Help", "Anahtar oluştur: Yardımı aç", "إنشاء رمز: افتح المساعدة", "Создать токен: открыть справку"},
	"Der Token wird verschlüsselt auf diesem PC gespeichert.":                           {"Your token is encrypted and saved on this PC.", "Anahtar bu bilgisayarda şifreli saklanır.", "يُحفظ الرمز مشفرًا على هذا الكمبيوتر.", "Токен хранится на этом ПК в зашифрованном виде."},
	"Sichtbare Geräte": {"Visible devices", "Görünen cihazlar", "الأجهزة المعروضة", "Видимые устройства"},
	"Geräte antippen, um sie ein- oder auszublenden.": {"Tap devices to show or hide them.", "Göstermek veya gizlemek için cihaza dokun.", "اضغط على الجهاز لإظهاره أو إخفائه.", "Нажмите на устройство, чтобы показать или скрыть его."},
	"Alle":                     {"All", "Tümü", "الكل", "Все"},
	"Keine":                    {"None", "Hiçbiri", "لا شيء", "Ничего"},
	"Keine Geräte ausgewählt.": {"No devices selected.", "Cihaz seçilmedi.", "لم تُحدّد أجهزة.", "Устройства не выбраны."},
	"Keine Geräte gefunden.":   {"No devices found.", "Cihaz bulunamadı.", "لم يُعثر على أجهزة.", "Устройства не найдены."},
	"Rollo: Fehler":            {"Cover error", "Perde hatası", "خطأ الستارة", "Ошибка шторы"},
	"Rollos: Kachel nach links oder rechts ziehen. Leer ist offen, voll ist zu. Loslassen zum Fahren.": {"Blinds: drag left or right. Empty is open; full is closed. Release to move.", "Perdeler: sola veya sağa sürükle. Boş açık, dolu kapalı. Hareket için bırak.", "الستائر: اسحب يمينًا أو يسارًا. فارغ مفتوح وممتلئ مغلق. ارفع إصبعك للتحريك.", "Шторы: тяните влево или вправо. Пусто — открыто, полно — закрыто. Отпустите для движения."},
	"Ein":                          {"On", "Açık", "تشغيل", "Вкл."},
	"Aus":                          {"Off", "Kapalı", "إيقاف", "Выкл."},
	"Offline":                      {"Offline", "Çevrimdışı", "غير متصل", "Нет сети"},
	"Live":                         {"Live", "Canlı", "مباشر", "В реальном времени"},
	"Verbunden":                    {"Connected", "Bağlı", "متصل", "Подключено"},
	"Demo":                         {"Demo", "Demo", "تجريبي", "Демо"},
	"Oben fixieren":                {"Keep on top", "Üstte tut", "التثبيت في الأعلى", "Поверх окон"},
	"Fixierung lösen":              {"Unpin", "Üstten kaldır", "إلغاء التثبيت", "Снять закрепление"},
	"Durchsichtig":                 {"Translucent", "Yarı saydam", "شبه شفاف", "Полупрозрачно"},
	"Deckend":                      {"Opaque", "Opak", "معتم", "Непрозрачно"},
	"Aktualisieren":                {"Refresh", "Yenile", "تحديث", "Обновить"},
	"Login":                        {"Login", "Oturum", "تسجيل الدخول", "Вход"},
	"Sie sind bereits eingeloggt.": {"You are already signed in.", "Zaten oturum açtınız.", "لقد سجلت الدخول بالفعل.", "Вы уже вошли в систему."},
	"Anmeldung gespeichert.":       {"Sign-in saved.", "Oturum kaydedildi.", "تم حفظ تسجيل الدخول.", "Данные входа сохранены."},
	"Der aktuelle Login bleibt erhalten, bis eine neue Verbindung funktioniert.": {"Your current sign-in stays until a new connection succeeds.", "Yeni bağlantı başarılı olana kadar mevcut oturum korunur.", "يبقى تسجيل الدخول الحالي حتى ينجح الاتصال الجديد.", "Текущий вход сохранится, пока не заработает новое подключение."},
	"Verbindung ändern":       {"Change connection", "Bağlantıyı değiştir", "تغيير الاتصال", "Изменить подключение"},
	"Kein Konto verbunden.":   {"No account connected.", "Bağlı hesap yok.", "لا يوجد حساب متصل.", "Нет подключённого аккаунта."},
	"Einrichtung öffnen":      {"Open setup", "Kurulumu aç", "فتح الإعداد", "Открыть настройку"},
	"IP und Token einrichten": {"Set up IP and token", "IP ve anahtarı ayarla", "إعداد عنوان IP والرمز", "Настроить IP и токен"},
	"1. Öffne Home Assistant im Browser. Falls .local nicht funktioniert, nutze die IP aus deinem Router oder die Adresse, die du sonst verwendest.": {"1. Open Home Assistant in your browser. If .local fails, use the IP shown in your router or the address you normally use.", "1. Home Assistant’ı tarayıcıda aç. .local çalışmazsa modemindeki IP’yi veya her zamanki adresi kullan.", "1. افتح Home Assistant في المتصفح. إذا لم يعمل ‎.local‎ فاستخدم عنوان IP من جهاز التوجيه أو عنوانك المعتاد.", "1. Откройте Home Assistant в браузере. Если .local не работает, возьмите IP из роутера или используйте привычный адрес."},
	"2. Klicke unten links auf dein Profil, dann auf Sicherheit. Scrolle zu Langlebige Zugriffstoken.":                                               {"2. Open your profile at the lower left, then Security. Scroll down to Long-lived access tokens.", "2. Sol alttan profilini, sonra Güvenlik’i aç. Uzun ömürlü erişim anahtarlarına git.", "2. افتح ملفك الشخصي أسفل اليسار ثم الأمان. مرّر إلى رموز الوصول طويلة الأمد.", "2. Откройте профиль слева внизу, затем «Безопасность». Найдите долгосрочные токены доступа."},
	"3. Erstelle einen Token, z. B. „Quick Bar“. Kopiere ihn direkt in dieses Programm. Der Token wird nur einmal angezeigt.":                        {"3. Create a token, e.g. “Quick Bar”. Paste it directly into this app. It is shown only once.", "3. Örneğin “Quick Bar” adında bir anahtar oluştur. Doğrudan bu uygulamaya yapıştır. Anahtar yalnızca bir kez gösterilir.", "3. أنشئ رمزًا باسم مثل «Quick Bar» والصقه في هذا التطبيق مباشرة. سيظهر الرمز مرة واحدة فقط.", "3. Создайте токен, например «Quick Bar». Вставьте его прямо в приложение. Токен показывается один раз."},
	"Token wie ein Passwort behandeln und nicht teilen.":                                                                                             {"Treat the token like a password. Do not share it.", "Anahtarı parola gibi sakla ve paylaşma.", "تعامل مع الرمز ككلمة مرور ولا تشاركه.", "Храните токен как пароль и никому не передавайте."},
	"Bitte einen gültigen Zugriffstoken einfügen.":                                                                                                   {"Paste a valid access token.", "Geçerli bir erişim anahtarı yapıştır.", "ألصق رمز وصول صالحًا.", "Вставьте действительный токен доступа."},
	"Login wurde nicht gespeichert.":                                    {"Sign-in could not be saved.", "Oturum kaydedilemedi.", "تعذر حفظ تسجيل الدخول.", "Не удалось сохранить данные входа."},
	"Einstellungen konnten nicht gespeichert werden.":                   {"Settings could not be saved.", "Ayarlar kaydedilemedi.", "تعذر حفظ الإعدادات.", "Не удалось сохранить настройки."},
	"Adresse mit http:// oder https:// eingeben.":                       {"Enter an address starting with http:// or https://.", "Adresi http:// veya https:// ile gir.", "أدخل عنوانًا يبدأ بـ http:// أو https://.", "Введите адрес с http:// или https://."},
	"Für externe Adressen bitte HTTPS verwenden.":                       {"Use HTTPS for external addresses.", "Dış adresler için HTTPS kullan.", "استخدم HTTPS للعناوين الخارجية.", "Для внешних адресов используйте HTTPS."},
	"Ungültige Adresse.":                                                {"Invalid address.", "Geçersiz adres.", "العنوان غير صالح.", "Неверный адрес."},
	"Home Assistant nicht erreichbar. Adresse, WLAN oder HTTPS prüfen.": {"Cannot reach Home Assistant. Check address, Wi-Fi or HTTPS.", "Home Assistant’a ulaşılamıyor. Adresi, Wi-Fi veya HTTPS’yi kontrol et.", "تعذر الوصول إلى Home Assistant. تحقق من العنوان أو Wi-Fi أو HTTPS.", "Home Assistant недоступен. Проверьте адрес, Wi-Fi или HTTPS."},
	"Zugriff verweigert. Token und Berechtigungen prüfen.":              {"Access denied. Check your token and permissions.", "Erişim reddedildi. Anahtarı ve izinleri kontrol et.", "تم رفض الوصول. تحقق من الرمز والأذونات.", "Доступ запрещён. Проверьте токен и разрешения."},
	"Weiterleitung erkannt. Bitte die endgültige HA-Adresse verwenden.": {"Redirect detected. Use the final Home Assistant address.", "Yönlendirme algılandı. Son Home Assistant adresini kullan.", "تم اكتشاف إعادة توجيه. استخدم عنوان Home Assistant النهائي.", "Обнаружено перенаправление. Используйте конечный адрес Home Assistant."},
	"Antwort konnte nicht gelesen werden.":                              {"Could not read the response.", "Yanıt okunamadı.", "تعذرت قراءة الرد.", "Не удалось прочитать ответ."},
	"Keine gültige Home-Assistant-Antwort.":                             {"No valid Home Assistant response.", "Geçerli Home Assistant yanıtı yok.", "لم يصل رد صالح من Home Assistant.", "Не получен корректный ответ Home Assistant."},
	"Dieser Schalter ist gerade nicht verfügbar.":                       {"This switch is unavailable.", "Bu anahtar şu anda kullanılamıyor.", "هذا المفتاح غير متاح حاليًا.", "Выключатель сейчас недоступен."},
}

func tr(lang, k string) string {
	for i, v := range locales {
		if i > 0 && lang == v.code {
			if p, ok := translations[k]; ok && p[i-1] != "" {
				return p[i-1]
			}
		}
	}
	return k
}

func hasLanguage(lang string) bool {
	for _, l := range locales {
		if l.code == lang {
			return true
		}
	}
	return false
}
func effectiveLanguage(lang string) string {
	if hasLanguage(lang) {
		return lang
	}
	return "en"
}

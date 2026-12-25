"use strict";
const $ = id => document.getElementById(id);
const el = (t, x, a) => { const e = document.createElement(t); if (x != null) e.textContent = x; for (const k in a || {}) e.setAttribute(k, a[k]); return e };
const TR = {
ar: { appName: "مراقبة الملفات", help: "المساعدة", preview: "معاينة", probable: "مرجّح", filtersBtn: "الفلاتر", close: "إغلاق", pvNote: "لا توجد صورة مصغرة لهذا الملف.",
notifTitle: "إدارة الإشعارات", notifHint: "لكل عملية اختر: إشعار على Windows، إشعار على Telegram، أو الاثنين، أو لا شيء. العملية التي بلا إشعار تُحفظ فقط وتظهر في اللوحة.", colWin: "إشعار Windows", colTg: "Telegram", saveOnly: "حفظ فقط",
retTitle: "الحفظ والمسح", archAfter: "نقل العمليات الأقدم من (يوم) إلى الأرشيف", purgeAuto: "مسح تلقائي للعمليات الأقدم من (يوم) — 0 = لا تمسح أبدًا", purgeAutoNote: "الأرشيف يحفظ العمليات القديمة في ملفات شهرية. المسح التلقائي يحذف نهائيًا (من اللوحة والأرشيف) ما هو أقدم من المدة.", usage: "المساحة المستخدمة", usageTxt: "%E عملية في اللوحة · الأرشيف %A · المعاينات %T (%N صورة)",
purgeManual: "مسح يدوي", purgeOlderLbl: "مسح العمليات الأقدم من (يوم)", purgeAllLbl: "مسح كل العمليات", purgeBtn: "مسح الآن", purgeConfirm: "ستُمسح العمليات نهائيًا ولا يمكن استرجاعها. هل أنت متأكد؟", purgeDone: "تم مسح %N عملية", purgePw: "كلمة السر للتأكيد", exportFirst: "نصيحة: صدّر ملف CSV من لوحة المراقبة قبل المسح.",
prevTitle: "معاينة الملفات", prevOn: "التقاط صورة مصغرة لكل ملف", prevMax: "أقصى حجم للملف الأصلي (ميجا). الصورة المصغرة نفسها بضعة كيلوبايت", prevNote: "تُجهز المعاينات في طابور مستقل عن تسجيل العمليات. تظهر تلقائيًا عند وصولها. يدعم البرنامج PNG وJPG وJPEG وTIFF وPDF؛ وقد يتأخر العرض حسب حجم الملف والضغط ودعم Windows. إذا اختفى الملف قبل قراءة محتواه، فقد تتعذر المعاينة.",
helpIntro: "اقرأ هذه الصفحة مرة واحدة وستعرف كل شيء.", now: "الآن", notif: "الإشعارات", notifEmpty: "لا توجد تنبيهات بعد", soundLbl: "صوت التنبيه", winLine: "إشعار Windows: يظهر أسفل الشاشة على هذا الكمبيوتر ويُحفظ في مركز الإشعارات (لا يظهر مع «عدم الإزعاج»).", tgOn: "Telegram: مفعّل، يصل للموبايل في أي مكان.", tgOff: "Telegram: غير مفعّل. فعّله من الإعدادات لتصلك الإشعارات على الموبايل.", sndLine: "الصوت: داخل البرنامج والنافذة مفتوحة.", testNotify: "إرسال إشعار تجريبي", testSent: "سيصلك الإشعار خلال 10 ثوانٍ", readonly: "عرض فقط", remoteManage: "السماح بالإدارة من الموبايل", remoteManageNote: "الموبايل يعرض اللوحة والعمليات فقط. فعّل هذا الخيار لو أردت إضافة الأجهزة وتغيير الإعدادات من الموبايل أيضًا (غير مستحسن لو ضاع الموبايل).", e_read_only: "الإدارة من الموبايل غير مفعّلة", whereTitle: "كيف تصلك التنبيهات", notif: "الإشعارات", notifEmpty: "لا توجد تنبيهات بعد", soundLbl: "الصوت", whereTitle: "كيف تصلك التنبيهات", whereWin: "إشعار Windows أسفل الشاشة على هذا الكمبيوتر (لن يظهر لو وضع «عدم الإزعاج» شغّال)", whereTg: "Telegram على الموبايل: مفعّل", whereTgOff: "Telegram على الموبايل: غير مفعّل (من الإعدادات)", whereSound: "صوت داخل البرنامج، والنافذة مفتوحة", testNotif: "إرسال إشعار تجريبي", testSent: "تم، سيصل خلال 10 ثوانٍ تقريبًا", readonly: "عرض فقط", remoteManage: "السماح بإدارة الأجهزة والإعدادات من الموبايل", remoteNote: "الموبايل افتراضيًا للعرض فقط: يرى العمليات والأجهزة لكن لا يضيف ولا يحذف ولا يغيّر الإعدادات. فعّل هذا الخيار فقط لو أردت غير ذلك، وهو لا يتغير إلا من نافذة الكمبيوتر.", viewOnlyNote: "هذه الجلسة للعرض فقط. الإدارة من نافذة الكمبيوتر.", e_read_only: "الإدارة من الموبايل غير مفعّلة", emptyTitle: "لا توجد أجهزة بعد", emptyText: "أضف أول جهاز مراقَب وستظهر عملياته هنا.", addFirst: "إضافة جهاز", cancel: "إلغاء", confirm: "تأكيد", show: "إظهار", hide: "إخفاء", dash: "لوحة المراقبة", devices: "الأجهزة", security: "الأمان", settings: "الإعدادات", out: "خروج", sound: "الصوت",
devs: "الأجهزة المسجلة", online: "متصل الآن", offline: "غير متصل", ops24: "عمليات آخر 24 ساعة", del24: "حذف آخر 24 ساعة",
search: "بحث باسم الملف", device: "الجهاز", op: "العملية", date: "التاريخ", reset: "إعادة ضبط", allDev: "كل الأجهزة", allOps: "كل العمليات", alertsOnly: "العمليات المنبَّه عنها", exportCsv: "تصدير CSV",
time: "الوقت", file: "الملف", source: "المصدر", certainty: "اليقين", verified: "مؤكد", unverified: "غير مؤكد", unknownSrc: "غير معروف", thisDev: "هذا الجهاز", noEv: "لا توجد عمليات مطابقة", opsN: "عملية", onl: "متصل", offl: "غير متصل", noDevs: "لا توجد أجهزة بعد. أضف جهازاً من تبويب «الأجهزة».", history: "اضغط لعرض سجل هذا الملف",
"k.create": "إنشاء", "k.modify": "تعديل", "k.replace": "استبدال", "k.delete": "حذف", "k.rename": "إعادة تسمية", "k.move": "نقل", "k.denied": "محاولة حذف مرفوضة", "k.tamper": "العبث بسجل الأمان", "k.gap":"انقطاع الرصد",
addDev: "إضافة جهاز", devName: "اسم الجهاز", color: "اللون", addBtn: "إضافة وإنشاء كود", added: "تم إنشاء الكود. اكتبه في برنامج التسطيب على الجهاز.", addHint: "على الجهاز الآخر: شغّل برنامج التسطيب، اختر «جهاز مراقَب»، واكتب العنوان %A والكود كما هو. الكود صالح 15 دقيقة ويُستخدم مرة واحدة، ويتضمن بصمة شهادة المدير للتحقق من الاتصال.",
pending: "في انتظار التسطيب", active: "نشط", archived: "مؤرشف", save: "حفظ", saved: "تم الحفظ", archive: "أرشفة", restore: "استعادة", remove: "حذف الجهاز", confirmRm: "حذف الجهاز؟ سيتوقف عن الإرسال وتبقى سجلاته محفوظة.", newCode: "كود جديد", expIn: "ينتهي بعد %N دقيقة", expired: "انتهى الكود", lastSeen: "آخر اتصال: ", never: "لم يتصل بعد", copy: "نسخ", name: "الاسم",
colorsAlerts: "ألوان العمليات والتنبيهات", colorsHint: "اختر لون كل عملية، وحدد العمليات التي يصلك عنها تنبيه على الكمبيوتر وTelegram.", alert: "تنبيه", offAlert: "تنبيه عند انقطاع جهاز أكثر من 5 دقائق",
retention: "أرشفة العمليات الأقدم من (يوم)", tg: "Telegram Bot Token", tgChat: "Telegram Chat ID", tgNote: "الإشعار على الموبايل يمر عبر خوادم Telegram وفيه اسم الملف. الأرشيف ملفات شهرية في مجلد archive ولا يُحذف.", archTg: "الأرشفة وإشعارات الموبايل",
pass: "كلمة السر", curPass: "كلمة السر الحالية", newPass: "كلمة السر الجديدة (10+)", newRec: "مفتاح استرجاع جديد (علّم ثم اضغط حفظ)", recShown: "مفتاح الاسترجاع الجديد (يظهر مرة واحدة، احتفظ به): ", saveSet: "حفظ الإعدادات",
phone: "فتح اللوحة من الموبايل", phoneLan: "على نفس الواي فاي افتح:", phoneAway: "من أي مكان (بيانات الموبايل): ثبّت Tailscale على هذا الكمبيوتر وعلى الموبايل بنفس الحساب، ثم افتح العنوان الذي يبدأ بـ 100.", phoneNone: "لم يتم العثور على عنوان شبكة.", phoneCert: "المتصفح سيحذّر من الشهادة أول مرة: اقبل المتابعة، الاتصال مشفّر. يجب أن يكون هذا الكمبيوتر شغالًا.",
brand: "اسم المكان والشعار", brandHint: "اضغط على الاسم أو الشعار في أعلى الصفحة لتغييره، أو من هنا.", logo: "الشعار", rmLogo: "إزالة الشعار", brandName: "اسم المكان",
secTitle: "سجل الأمان", intOk: "سلسلة سجل العمليات سليمة.", intBad: "تحذير: سجل العمليات تم تعديله أو حذف جزء منه (", when: "الوقت", ip: "العنوان", action: "الحدث", detail: "التفاصيل",
"a.login_ok": "دخول ناجح", "a.login_fail": "محاولة دخول فاشلة", "a.logout": "خروج", "a.password_reset": "إعادة تعيين كلمة السر", "a.password_change": "تغيير كلمة السر", "a.recovery_key_renewed": "مفتاح استرجاع جديد", "a.pair_ok": "ربط جهاز", "a.pair_fail": "كود ربط خاطئ", "a.bad_token": "توكن جهاز مرفوض", "a.settings": "تغيير الإعدادات", "a.brand_change": "تغيير الاسم/الشعار", "a.integrity_fail": "فشل فحص سلامة السجل", "a.device_add": "إضافة جهاز", "a.device_edit": "تعديل جهاز", "a.device_archive": "أرشفة جهاز", "a.device_restore": "استعادة جهاز", "a.device_remove": "حذف جهاز", "a.device_newcode": "كود جديد لجهاز",
e_too_many: "محاولات كثيرة، انتظر قليلًا", e_bad_credentials: "بيانات غير صحيحة", e_short_password: "كلمة السر 10 أحرف على الأقل", e_name_color: "اكتب الاسم واختر اللون", e_bad_password: "كلمة السر الحالية غير صحيحة", e_bad_logo: "ملف الشعار غير صالح", e_fail: "فشلت العملية",
login: "دخول", forgot: "نسيت كلمة السر؟", doReset: "تغيير كلمة السر", back: "رجوع", recKey: "مفتاح الاسترجاع", np10: "كلمة سر جديدة (10 أحرف على الأقل)", keepKey: "تم. احتفظ بمفتاح الاسترجاع الجديد: ", cont: "متابعة" },
en: { appName: "File Monitor", help: "Help", preview: "Preview", probable: "Probable", filtersBtn: "Filters", close: "Close", pvNote: "There is no picture for this file.",
notifTitle: "Notification management", notifHint: "For each operation choose a Windows notification, a Telegram notification, both, or neither. An operation without notification is only saved and shown on the dashboard.", colWin: "Windows notification", colTg: "Telegram", saveOnly: "Saved only",
retTitle: "Retention and deletion", archAfter: "Move operations older than (days) to the archive", purgeAuto: "Automatically delete operations older than (days) — 0 = never", purgeAutoNote: "The archive keeps old operations in monthly files. Automatic deletion permanently removes (from the dashboard and the archive) anything older than that.", usage: "Space used", usageTxt: "%E operations on the dashboard · archive %A · previews %T (%N pictures)",
purgeManual: "Manual deletion", purgeOlderLbl: "Delete operations older than (days)", purgeAllLbl: "Delete all operations", purgeBtn: "Delete now", purgeConfirm: "The operations will be permanently deleted and cannot be restored. Are you sure?", purgeDone: "%N operations deleted", purgePw: "Password to confirm", exportFirst: "Tip: export a CSV from the dashboard before deleting.",
prevTitle: "File previews", prevOn: "Take a small picture of every file", prevMax: "Largest original file (MB). The picture itself is a few KB", prevNote: "Previews use an independent queue and appear automatically when ready. PNG, JPG, JPEG, TIFF and PDF are supported, subject to file size, load and Windows codec support. If a file disappears before it can be read, a preview may be unavailable.",
helpIntro: "Read this page once and you will know everything.", now: "now", notif: "Notifications", notifEmpty: "No alerts yet", soundLbl: "Alert sound", winLine: "Windows notification: appears at the bottom of the screen on this computer and is kept in the notification centre (hidden by Do Not Disturb).", tgOn: "Telegram: on, reaches your phone anywhere.", tgOff: "Telegram: off. Turn it on in Settings to get alerts on your phone.", sndLine: "Sound: inside the program while its window is open.", testNotify: "Send a test notification", testSent: "The notification arrives within 10 seconds", readonly: "View only", remoteManage: "Allow management from the phone", remoteManageNote: "The phone shows the dashboard and operations only. Turn this on to add devices and change settings from the phone too (not advised if the phone gets lost).", e_read_only: "Management from the phone is off", whereTitle: "How alerts reach you", notif: "Notifications", notifEmpty: "No alerts yet", soundLbl: "Sound", whereTitle: "How alerts reach you", whereWin: "Windows notification at the bottom of the screen on this computer (hidden if Do Not Disturb is on)", whereTg: "Telegram on your phone: on", whereTgOff: "Telegram on your phone: off (set it up in Settings)", whereSound: "Sound inside the app while the window is open", testNotif: "Send a test notification", testSent: "Sent, it should arrive within about 10 seconds", readonly: "View only", remoteManage: "Allow managing devices and settings from the phone", remoteNote: "By default the phone is view-only: it can see operations and devices but cannot add, remove or change settings. Turn this on only if you need otherwise; it can only be changed from the computer window.", viewOnlyNote: "This session is view-only. Manage from the computer window.", e_read_only: "Management from the phone is off", emptyTitle: "No devices yet", emptyText: "Add your first monitored device and its operations will appear here.", addFirst: "Add a device", cancel: "Cancel", confirm: "Confirm", show: "Show", hide: "Hide", dash: "Dashboard", devices: "Devices", security: "Security", settings: "Settings", out: "Sign out", sound: "Sound",
devs: "Registered devices", online: "Online now", offline: "Offline", ops24: "Operations, last 24h", del24: "Deletions, last 24h",
search: "Search file name", device: "Device", op: "Operation", date: "Date", reset: "Reset", allDev: "All devices", allOps: "All operations", alertsOnly: "Alerting operations", exportCsv: "Export CSV",
time: "Time", file: "File", source: "Source", certainty: "Certainty", verified: "Verified", unverified: "Unverified", unknownSrc: "Unknown", thisDev: "This device", noEv: "No matching operations", opsN: "operations", onl: "online", offl: "offline", noDevs: "No devices yet. Add one from the Devices tab.", history: "Click to see this file's history",
"k.create": "Created", "k.modify": "Modified", "k.replace": "Replaced", "k.delete": "Deleted", "k.rename": "Renamed", "k.move": "Moved", "k.denied": "Delete denied", "k.tamper": "Security log tampering", "k.gap":"Monitoring gap",
addDev: "Add a device", devName: "Device name", color: "Colour", addBtn: "Add and create code", added: "Code created. Enter it in the setup program on that device.", addHint: "On the other computer: run the setup, choose “Monitored device”, enter the address %A and the code exactly as shown. The code is valid for 15 minutes, works once, and includes the manager's certificate fingerprint to verify the connection.",
pending: "Waiting for setup", active: "Active", archived: "Archived", save: "Save", saved: "Saved", archive: "Archive", restore: "Restore", remove: "Remove device", confirmRm: "Remove this device? It stops reporting; its records stay saved.", newCode: "New code", expIn: "Expires in %N min", expired: "Code expired", lastSeen: "Last seen: ", never: "Never connected", copy: "Copy", name: "Name",
colorsAlerts: "Operation colours and alerts", colorsHint: "Pick a colour for each operation and choose which ones alert you on the computer and Telegram.", alert: "Alert", offAlert: "Alert when a device is offline for over 5 minutes",
retention: "Archive operations older than (days)", tg: "Telegram Bot Token", tgChat: "Telegram Chat ID", tgNote: "Phone notifications go through Telegram's servers and include the file name. The archive is monthly files in the archive folder and is never deleted.", archTg: "Archive and phone notifications",
pass: "Password", curPass: "Current password", newPass: "New password (10+)", newRec: "New recovery key (tick, then Save)", recShown: "New recovery key (shown once, keep it): ", saveSet: "Save settings",
phone: "Open from your phone", phoneLan: "On the same Wi-Fi open:", phoneAway: "From anywhere (mobile data): install Tailscale on this computer and on the phone with the same account, then open the address starting with 100.", phoneNone: "No network address found.", phoneCert: "The browser warns about the certificate the first time: continue, the connection is encrypted. This computer must be on.",
brand: "Place name and logo", brandHint: "Click the name or logo at the top of the page to change it, or edit here.", logo: "Logo", rmLogo: "Remove logo", brandName: "Place name",
secTitle: "Security log", intOk: "The operations log chain is intact.", intBad: "Warning: the operations log was edited or partly removed (", when: "Time", ip: "Address", action: "Event", detail: "Details",
"a.login_ok": "Signed in", "a.login_fail": "Failed sign-in", "a.logout": "Signed out", "a.password_reset": "Password reset", "a.password_change": "Password changed", "a.recovery_key_renewed": "New recovery key", "a.pair_ok": "Device paired", "a.pair_fail": "Wrong pairing code", "a.bad_token": "Device token rejected", "a.settings": "Settings changed", "a.brand_change": "Name/logo changed", "a.integrity_fail": "Log integrity check failed", "a.device_add": "Device added", "a.device_edit": "Device edited", "a.device_archive": "Device archived", "a.device_restore": "Device restored", "a.device_remove": "Device removed", "a.device_newcode": "New device code",
e_too_many: "Too many attempts, wait a moment", e_bad_credentials: "Wrong details", e_short_password: "Password must be at least 10 characters", e_name_color: "Enter a name and choose a colour", e_bad_password: "Current password is wrong", e_bad_logo: "Invalid logo file", e_fail: "The action failed",
login: "Sign in", forgot: "Forgot password?", doReset: "Change password", back: "Back", recKey: "Recovery key", np10: "New password (10+ characters)", keepKey: "Done. Keep your new recovery key: ", cont: "Continue" } };
let LANG = localStorage.getItem("pa-lang") || (navigator.language.startsWith("ar") ? "ar" : "en"), THEME = localStorage.getItem("pa-theme") || "dark", BRAND = { name: "", logo: false, v: 0 };
const t = k => TR[LANG][k] ?? k, err = k => t("e_" + k) === "e_" + k ? t("e_fail") : t("e_" + k);
async function api(path, body) {
const r = await fetch(path, body === undefined ? {} : { method: "POST", headers: { "Content-Type": "application/json", "X-PA": "1" }, body: JSON.stringify(body) });
if (r.status === 401 && !path.includes("login") && !path.includes("brand")) location.href = "/login";
let j = null; try { j = await r.json() } catch (_) {}
return { ok: r.ok, status: r.status, j: j || {} };
}
function paintBase() {
document.documentElement.lang = LANG; document.documentElement.dir = LANG === "ar" ? "rtl" : "ltr"; document.documentElement.dataset.theme = THEME;
$("lang").textContent = LANG === "ar" ? "EN" : "عربي"; $("theme").textContent = THEME === "dark" ? "☀" : "☾";
let favicon=document.querySelector('link[rel="icon"]');if(!favicon){favicon=el("link",null,{rel:"icon"});document.head.append(favicon)}favicon.href="/icon-192.png?v="+BRAND.v;const apple=document.querySelector('link[rel="apple-touch-icon"]');if(apple)apple.href=favicon.href;
const n = BRAND.name || t("appName"); $("brand").textContent = n; document.title = n;
$("logo").hidden = !BRAND.logo; $("logoPh").hidden = BRAND.logo; if (BRAND.logo) $("logo").src = "/logo?v=" + BRAND.v;
if ($("f")) { // full-screen backdrop: the chosen picture, else the logo blown up and softened
const b = document.body; b.classList.toggle("has-bg", !!BRAND.bg); b.classList.toggle("has-logo", !BRAND.bg && !!BRAND.logo);
b.style.setProperty("--art", BRAND.bg ? `url("/bg?v=${BRAND.bg}")` : BRAND.logo ? `url("/logo?v=${BRAND.v}")` : "none");
}
}
async function loadBrand() { const r = await api("/api/brand"); if (r.ok) BRAND = r.j; paintBase() }
$("lang").onclick = () => { LANG = LANG === "ar" ? "en" : "ar"; localStorage.setItem("pa-lang", LANG); paintBase(); onLang() };
$("theme").onclick = () => { THEME = THEME === "dark" ? "light" : "dark"; localStorage.setItem("pa-theme", THEME); paintBase() };
let onLang = () => {};
const HELP = {
ar: [
["💡 ما هو PrintAudit؟", ["يسجّل كل ما يحدث لملفات أجهزة المطبعة: إنشاء، تعديل، حذف، إعادة تسمية، نقل. ويقول أي جهاز فعلها، ويرسل لك تنبيهًا عن العمليات المهمة. لا يغيّر ولا يقفل أي ملف."]],
["🧭 الصفحات", ["لوحة المراقبة: رسم نشاط 24 ساعة وعدّادات وقائمة بكل العمليات. اضغط على جهاز أو نوع عملية لتعرضه وحده.", "الأجهزة: إضافة جهاز وتعديل اسمه ولونه وأرشفته.", "الأمان: سجل الدخول وتغيير الإعدادات وفحص سلامة السجل.", "الإعدادات: أربعة أقسام: الإشعارات، الحفظ والمسح، الألوان والاسم، الموبايل وكلمة السر."]],
["💻 إضافة جهاز مراقَب", ["1) في «الأجهزة» اكتب اسم الجهاز واختر لونه واضغط إضافة، فيظهر كود.", "2) على الجهاز الآخر شغّل برنامج التسطيب (Setup) واختر «Monitored device».", "3) اكتب عنوان المدير الظاهر هناك والكود كما هو والفولدر أو القرص.", "4) خلال ثوانٍ يصبح الجهاز «نشط». الكود صالح 15 دقيقة ومرة واحدة."]],
["📋 قراءة الجدول", ["المعاينة: صورة مصغرة للملف أو بطاقة بنوعه. اضغط عليها لتكبيرها.", "العملية بلونها، والملف (اضغط على اسمه لترى كل ما حدث له).", "المصدر: اسم الجهاز الذي أجرى العملية، أو «هذا الجهاز» لو من نفس الكمبيوتر.", "اليقين: «مؤكد» = سجل Windows ذكر الملف نفسه. «مرجّح» = ذكر مجلده أو كان جهاز واحد فقط نشطًا. «غير معروف» = لم يثبت، ولا نخمّن."]],
["👁️ معاينة الملفات", ["تظهر صورة مصغرة (بضعة كيلوبايت) بجانب كل عملية: إنشاء وتعديل وإعادة تسمية ونقل وحذف.", "الصور وملفات PSD وCDR الحديثة تُقرأ مباشرة، وباقي الأنواع حسب ما يقدر Windows يعرضه، وإلا تظهر أيقونة أو نوع الملف.", "مع ضغط عمليات كبير قد تصل بعض العمليات بدون صورة، لكن العملية نفسها تُسجَّل."]],
["🎨 برامج التصميم", ["الملفات المؤقتة التي يصنعها فوتوشوب وأمثاله (~ و .tmp و Backup_of) لا تُسجَّل.", "أول حفظ لملف جديد = إنشاء. كل حفظ بعده = تعديل. تغيير الاسم = إعادة تسمية.", "الجهاز يفحص المجلد كل 3 ثوانٍ: الحفظ المتكرر للملف نفسه خلال ثوانٍ يُسجَّل مرة واحدة، والملف الذي يُنشأ ويُحذف خلال ثوانٍ لا يُسجَّل."]],
["📴 لو كمبيوتر المدير مقفول", ["الجهاز المراقَب يستمر في التسجيل ويحفظ العمليات عنده.", "عند فتح المدير تُرسل كلها بالترتيب وبوقتها الأصلي، غالبًا خلال أقل من دقيقة من رجوع الاتصال."]],
["🔔 التنبيهات", ["الجرس أعلى الصفحة يعرض آخر التنبيهات فقط. زر السماعة بجواره لتشغيل الصوت أو كتمه. اختيار النغمة والتجربة من الإعدادات ثم الإشعارات.", "إشعار Windows يظهر أسفل الشاشة. وTelegram يصل للموبايل في أي مكان.", "من الإعدادات ثم إدارة الإشعارات اختر لكل عملية: Windows أو Telegram أو الاثنين أو حفظ فقط."]],
["📱 توصيل الموبايل (نفس الواي فاي)", ["كمبيوتر المدير لازم يكون شغّال، والموبايل على نفس شبكة الواي فاي (وليس بيانات الموبايل).", "على الكمبيوتر افتح الإعدادات ثم «الموبايل»، وستجد العنوان، شكله: https://192.168.1.10:8080", "اكتبه في Chrome أو Safari على الموبايل كاملًا بما فيه https و :8080", "أول مرة يظهر تحذير أن الاتصال غير خاص، لأن الشهادة من البرنامج نفسه. في Chrome: خيارات متقدمة ثم المتابعة. في Safari: عرض التفاصيل ثم زيارة الموقع.", "اكتب كلمة سر البرنامج.", "لعمل أيقونة: في Chrome قائمة ⋮ ثم «إضافة إلى الشاشة الرئيسية»، وفي Safari زر المشاركة ثم نفس الاختيار.", "لو لم تفتح الصفحة: تأكد أن العنوان لم يتغير، وأن الموبايل ليس على شبكة الضيوف."]],
["🌍 الموبايل من خارج المكان", ["نزّل Tailscale (مجاني) على كمبيوتر المدير من tailscale.com وسجّل دخول.", "نزّل تطبيق Tailscale على الموبايل من المتجر وسجّل بنفس الحساب وشغّله.", "ارجع للإعدادات ثم «الموبايل»: سيظهر عنوان يبدأ بـ 100 ، افتحه على الموبايل.", "اترك Tailscale شغّالًا على الموبايل وقت الاستخدام."]],
["🔐 ماذا يستطيع الموبايل", ["في الوضع العادي: مشاهدة العمليات والمعاينة والبحث والتصدير فقط.", "للتحكم من الموبايل: من الكمبيوتر، الإعدادات ثم «الموبايل»، فعّل السماح بالإدارة ثم اضغط حفظ.", "إعادة ضبط المصنع لا تعمل من الموبايل أبدًا.", "لو ضاع الموبايل: الإعدادات ثم «كلمة السر»، أخرج كل الأجهزة الأخرى وغيّر كلمة السر."]],
["✈️ إشعارات Telegram خطوة بخطوة", ["على الموبايل افتح Telegram وابحث عن BotFather ذي العلامة الزرقاء واضغط Start.", "أرسل /newbot ثم اكتب اسمًا للبوت (مثل: مطبعة النور)، ثم اسم مستخدم بالإنجليزية ينتهي بـ bot.", "سيرسل لك BotFather توكن طويلًا. انسخه، ولا تعطه لأحد.", "في البرنامج: الإعدادات ثم «الإشعارات» ثم بطاقة Telegram، والصق التوكن.", "افتح البوت الذي أنشأته واضغط Start وأرسل أي رسالة، مثل: مرحبا.", "اضغط «ابحث عن حسابي» ثم «اربط». ستصلك رسالة تأكيد على Telegram.", "من جدول «إدارة الإشعارات» علّم في عمود Telegram العمليات التي تريدها، ثم اضغط حفظ الإعدادات.", "الإشعارات تُجمع كل 10 ثوانٍ: رسالة بآخر عملية وعدد الباقي. يلزم أن يكون كمبيوتر المدير شغّالًا ومتصلًا بالإنترنت.", "لو لم تصل: تأكد من الإنترنت، وأنك ضغطت Start في البوت، وأن العملية معلّمة في عمود Telegram."]],
["🔑 كلمة السر وإعادة الضبط", ["البرنامج يطلب كلمة السر كل مرة تغلق نافذته وتفتحها.", "تغييرها من الإعدادات ثم «كلمة السر». ولو نسيتها استخدم مفتاح الاسترجاع من شاشة الدخول.", "إعادة ضبط المصنع في نفس الصفحة، من كمبيوتر المدير فقط، وتحتاج كلمة السر الحالية وكلمة جديدة وعبارة تأكيد.", "إعادة الضبط تمسح كل شيء ولا يمكن التراجع عنها. صدّر CSV أولًا."]],
["🖼️ شعار المكان وخلفية الدخول", ["من الإعدادات ثم «الألوان والاسم»: اكتب اسم المكان وارفع الشعار.", "للخلفية: صورة JPG أو PNG بالعرض، أقل مقاس 1280×720 والأفضل 1920×1080.", "بدون خلفية تظهر ألوان الشعار ممتدة على الشاشة كلها."]],
["🗂️ الحفظ والمسح", ["الأرشفة تنقل القديم لملفات شهرية دون حذف. المسح يحذف نهائيًا، تلقائيًا بعد مدة تحددها أو يدويًا بكلمة السر.", "نصيحة: صدّر CSV قبل أي مسح."]],
["⬆️ التحديث", ["شغّل ملف التسطيب الجديد على أي جهاز عليه نسخة قديمة: يتعرف عليها ويحدّثها تلقائيًا مع الاحتفاظ بالإعدادات والأجهزة والسجلات، ولا حاجة لحذف القديم."]],
["🔐 مفتاح الاسترجاع", ["تستخدمه لو نسيت كلمة السر: من شاشة الدخول اضغط «نسيت كلمة السر» واكتب المفتاح وكلمة سر جديدة.", "لعمل مفتاح جديد: من الإعدادات علّم على «مفتاح استرجاع جديد» ثم اضغط حفظ. انسخه واحفظه بره الكمبيوتر، والقديم يتلغي."]], ["🛠️ حل المشاكل", ["جهاز «غير متصل»: تأكد أنه شغّال وعلى نفس الشبكة وأن المدير شغّال.", "المصدر «غير معروف»: يحدث لو كان أكثر من جهاز يعمل في اللحظة نفسها، أو أُوقف تدقيق Windows. افحص تبويب الأمان.", "نسيت كلمة السر: من شاشة الدخول «نسيت كلمة السر» ومعك مفتاح الاسترجاع.", "لا تظهر المعاينة: الملف لم يُلتقط له صورة قبل الحذف، أو نوعه لا يعرضه Windows عندك."]]
],
en: [
["💡 What is PrintAudit?", ["It records everything that happens to the files on your print-shop computers: created, modified, replaced (saving from design software), deleted, renamed, moved. It tells you which computer did it and alerts you about the important operations. It never changes or locks a file."]],
["🧭 The pages", ["Dashboard: a 24-hour activity chart, counters and one list of all operations. Pick a device or an operation type to see it alone.", "Devices: add a device, rename, recolour or archive it.", "Security: sign-ins, settings changes and the log integrity check.", "Settings: four parts: notifications, retention, colours and name, phone and password."]],
["💻 Adding a monitored device", ["1) In Devices type the device name, pick its colour and press Add: a code appears.", "2) On the other computer run the Setup and choose “Monitored device”.", "3) Enter the manager address shown there, the code exactly as is, and the folder or drive.", "4) Within seconds the device becomes “Active”. The code is valid for 15 minutes, once."]],
["📋 Reading the table", ["Preview: a thumbnail of the file or a file-type card. Click it to enlarge.", "The operation in its colour, and the file (click its name to see everything that happened to it).", "Source: the computer that did it, or “This computer” if it was done locally.", "Certainty: “Verified” = the Windows log named the file itself. “Probable” = it named its folder, or only one computer was active. “Unknown” = not proven, and we never guess."]],
["👁️ File previews", ["A small picture (a few KB) appears beside every operation.", "Images, PSD and newer CDR files are read directly; other types depend on what Windows can display.", "Under heavy load some operations may arrive without a picture, but the operation is still recorded."]],
["🎨 Design software", ["Temporary files made by Photoshop and similar (~, .tmp, Backup_of) are not recorded.", "First save of a new file = Created. Each later save = Modified. New name = Renamed.", "The folder is checked every 3 seconds: repeated saves of one file within seconds count once, and a file created and deleted within seconds is not recorded."]],
["📴 When the manager PC is off", ["Monitored computers keep recording and keep the operations locally.", "When the manager is back they are all sent in order with their original times, usually within a minute."]],
["🔔 Notifications", ["The bell shows recent alerts only. Use the speaker button beside it to turn sound on or off. Choose or test a tone in Settings, Notifications.", "The Windows notification appears at the bottom of the screen. Telegram reaches your phone anywhere.", "In Settings, Notification management, choose for each operation: Windows, Telegram, both, or saved only."]],
["📱 Phone on the same Wi-Fi", ["Keep the manager PC on, and put the phone on the same Wi-Fi (not mobile data).", "Settings, Phone shows the address, like https://192.168.1.10:8080", "Type it in full, with https and :8080, in Chrome or Safari.", "The first time a privacy warning appears because the program signs its own certificate: choose Advanced, then continue.", "Sign in, then use Add to Home screen for an icon."]],
["🌍 Phone from outside", ["Install Tailscale (free) on the manager PC and on the phone, same account.", "Settings, Phone then shows an address starting with 100: open it on the phone."]],
["🔐 What the phone can do", ["Create a separate mobile access code in Settings, Phone.", "Set permissions separately for each phone on the manager PC.", "Factory reset never works from a phone.", "Lost phone: Settings, Password, sign out all others and change the password."]],
["✈️ Telegram alerts step by step", ["In Telegram open BotFather (blue tick) and press Start.", "Send /newbot, give a name, then a username ending in bot.", "Copy the token it sends. Keep it private.", "In Settings, Notifications, Telegram card, paste the token.", "Open your new bot, press Start and send any message.", "Press Find my chat, then Connect. A confirmation arrives.", "Tick the operations in the Telegram column and press Save.", "The manager PC must be on and online. Alerts are grouped every 10 seconds."]],
["🔑 Password and reset", ["The password is asked every time the window is reopened.", "Change it in Settings, Password. Forgotten: use the recovery key.", "Factory reset is on the same page, manager PC only, and cannot be undone."]],
["🖼️ Logo and sign-in background", ["Settings, Look and name: set the name, logo and background.", "Background: landscape JPG or PNG, at least 1280×720."]],
["🗂️ Retention and deletion", ["Archiving moves old operations to monthly files without deleting. Deletion is permanent, automatic after a period you choose or manual with your password.", "Tip: export a CSV before any deletion."]],
["⬆️ Updating", ["Run the new Setup on any computer that has an old version: it recognises it and updates it automatically, keeping settings, devices and records. There is no need to remove the old one."]],
["🛠️ Troubleshooting", ["Device “Offline”: make sure it is on, on the same network, and the manager is running.", "Source “Unknown”: happens when more than one computer worked at the same moment, or Windows auditing was switched off. Check the Security tab.", "Forgot the password: on the sign-in screen use “Forgot password?” with your recovery key.", "No preview: the file had no picture taken before deletion, or Windows cannot display its type on your computer."]]
]};
let sound = (document.cookie.match(/pa-sound=(\w+)/)||[0,localStorage.getItem("pa-sound")])[1] !== "off";
if ($("f")) { // ---------- login page
const L2 = (ar, en) => LANG === "ar" ? ar : en;
let rec = false, doneKey = false; const mobileLogin=location.protocol==="https:"; let pairing = false;
if (location.hostname === "localhost" && !sessionStorage.getItem("pa-max")) { sessionStorage.setItem("pa-max", "1"); try { moveTo(0, 0); resizeTo(screen.availWidth, screen.availHeight) } catch (_) { } } // open filling the screen
const texts = () => { $("eye").textContent = t($("pw").type === "password" ? "show" : "hide"); $("pw").placeholder = !mobileLogin ? t("pass") : pairing ? L2("كود الربط من كمبيوتر المدير","Pairing code from the manager PC") : L2("باسورد الموبايل","Phone password"); $("p1").placeholder = L2("باسورد جديد (6 على الأقل)","New password (6+)"); $("p2").placeholder = L2("اكتب الباسورد تاني","Repeat the password"); $("key").placeholder = t("recKey"); $("np").placeholder = t("np10"); $("go").textContent = doneKey ? t("cont") : rec ? t("doReset") : t("login"); $("sw").textContent = mobileLogin ? (pairing ? L2("عندي باسورد بالفعل","I already have a password") : L2("معايا كود جديد","I have a new code")) : rec ? t("back") : t("forgot") };
const pairMode = on => { pairing = on; $("setpw").hidden = !on; $("pw").value = ""; $("err").textContent = on ? "" : L2("نسيت الباسورد؟ اطلب من المدير كود جديد.","Forgot it? Ask the manager for a new code."); texts() };
onLang = texts; texts(); loadBrand();
if (mobileLogin) api("/api/login").then(r => pairMode(!(r.ok && r.j.paired)));
$("eye").onclick = e => { e.preventDefault(); $("pw").type = $("pw").type === "password" ? "text" : "password"; texts() };
$("sw").onclick = () => { if (mobileLogin) return pairMode(!pairing); rec = !rec; $("login").hidden = rec; $("rec").hidden = !rec; $("err").textContent = ""; texts() };
$("f").onsubmit = async e => {
e.preventDefault(); if (doneKey) { location.href = "/"; return }
if (pairing && ($("p1").value.length < 6 || $("p1").value !== $("p2").value)) { $("err").textContent = L2("الباسورد لازم 6 على الأقل ويكون متطابق في الخانتين.", "Use 6+ characters and type it the same twice."); return }
const r = await api("/api/login", rec ? { key: $("key").value, new: $("np").value } : pairing ? { password: $("pw").value, new: $("p1").value } : { password: $("pw").value });
if (!r.ok) { $("err").textContent = mobileLogin && ["phone_code","phone_bound"].includes(r.j.error) ? (pairing ? L2("الكود غير صالح. اطلب كود جديد من المدير.","Invalid code. Ask the manager for a new one.") : L2("الباسورد غلط، أو المدير أنهى الربط.","Wrong password, or the manager ended the pairing.")) : err(r.j.error); return }
sessionStorage.setItem("pa-live", "1"); // lasts only while this window stays open
if (r.j.newKey) { doneKey = true; $("rec").hidden = true; $("err").textContent = t("keepKey") + r.j.newKey; $("err").style.userSelect = "all"; texts() } else location.href = "/";
};
} else {
if (!sessionStorage.getItem("pa-live")) api("/api/logout", {}).finally(() => location.replace("/login")); // a reopened window asks for the password again
const PALETTE = ["#6aa7d8", "#9b8fd6", "#e0a070", "#5fb5a8", "#d98fb0", "#d6b85a", "#7f8fd0", "#9cbf6a", "#d98a8a", "#6cbfd0", "#c58bd0", "#9aa5b4", "#c9b28a"];
const IC = { dash: '<path d="M4 4h7v7H4zM13 4h7v4h-7zM13 10h7v10h-7zM4 13h7v7H4z"/>', devices: '<rect x="3" y="4" width="18" height="12" rx="2"/><path d="M8 20h8M12 16v4"/>',
security: '<path d="M12 3l7 3v5c0 5-3 8-7 10-4-2-7-5-7-10V6z"/><path d="M9 12l2 2 4-4"/>', settings: '<circle cx="12" cy="12" r="3"/><path d="M12 3v3M12 18v3M3 12h3M18 12h3M5.6 5.6l2.1 2.1M16.3 16.3l2.1 2.1M18.4 5.6l-2.1 2.1M7.7 16.3l-2.1 2.1"/>',
out: '<path d="M9 4H5v16h4M16 8l4 4-4 4M20 12H9"/>', help: '<circle cx="12" cy="12" r="9"/><path d="M9.5 9.5a2.5 2.5 0 115 0c0 1.5-2.5 2-2.5 3.5M12 17h.01"/>', bell: '<path d="M6 16V11a6 6 0 0112 0v5l2 2H4zM10 20a2 2 0 004 0"/>', speaker: '<path d="M11 5 6 9H3v6h3l5 4zM15 9a4 4 0 0 1 0 6M18 6a8 8 0 0 1 0 12"/>', muted: '<path d="M11 5 6 9H3v6h3l5 4zM16 9l5 6m0-6-5 6"/>' };
const icon = (k, z = 18) => { const s = el("span", null, { class: "ic" }); s.innerHTML = '<svg viewBox="0 0 24 24" width="' + z + '" height="' + z + '" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">' + IC[k] + "</svg>"; return s };
let D = null, view = "dash", lastSeen = null, openD = {}, sig = {}, UI = {}, readTs = +localStorage.getItem("pa-read") || 0, popRead = 0, setG = 0;
if (!readTs) { readTs = Math.floor(Date.now() / 1000); localStorage.setItem("pa-read", readTs) }
const filters = { q: "", device: "", kind: "", day: "" };
const loc = () => LANG === "ar" ? "ar-EG" : "en-GB", fmt = s => new Date(s * 1000).toLocaleString(loc());
const rel = s => { const d = D ? D.now - s : 0; if (d < 45) return t("now"); if (d > 86400) return fmt(s); const f = new Intl.RelativeTimeFormat(loc(), { numeric: "auto" }); return d < 3600 ? f.format(-Math.round(d / 60), "minute") : f.format(-Math.round(d / 3600), "hour") };
const flash = (x, bad) => { const m = $("msg"); m.textContent = x; m.hidden = false; m.style.borderColor = bad ? "var(--bad)" : "var(--ok)"; clearTimeout(m.t); m.t = setTimeout(() => m.hidden = true, 5000) };
const raf = window.requestAnimationFrame ? f => window.requestAnimationFrame(f) : f => setTimeout(() => f(Date.now()), 16);
const animNum = (n, to) => { const from = parseInt(n.textContent, 10); if (isNaN(from) || from === to || typeof to !== "number") { n.textContent = to; return } const t0 = Date.now(); const step = () => { const k = Math.min(1, (Date.now() - t0) / 450); n.textContent = Math.round(from + (to - from) * (1 - Math.pow(1 - k, 3))); if (k < 1) raf(step) }; raf(step) };
const ask = msg => new Promise(res => { const o = el("div", null, { class: "modal", tabindex: "-1" }), b = el("div", null, { class: "panel enter", role: "dialog" }), r = el("div", null, { class: "row" }), y = el("button", t("confirm"), { class: "primary" }), n = el("button", t("cancel"));
const done = v => { o.remove(); res(v) }; y.onclick = () => done(true); n.onclick = () => done(false); o.onclick = e => { if (e.target === o) done(false) }; o.onkeydown = e => { if (e.key === "Escape") done(false) };
r.append(y, n); b.append(el("p", msg), r); o.append(b); document.body.append(o); n.focus() });
const TABS = ["dash", "devices", "security", "settings", "help"], ro = () => !!(D && D.readonly), allow = k => !!(D && (D.local || D.permissions?.[k]));
const paintSound = () => { const b = $("soundToggle"), label = LANG === "ar" ? (sound ? "كتم الصوت" : "تشغيل الصوت") : (sound ? "Mute sound" : "Unmute sound"); b.replaceChildren(icon(sound ? "speaker" : "muted")); b.title = label; b.setAttribute("aria-label", label); b.setAttribute("aria-pressed", String(sound)); };
$("soundToggle").onclick = e => { e.stopPropagation(); sound = !sound; keep("pa-sound", sound ? "on" : "off"); if (sound) { if (ctx) ctx.resume().catch(() => {}); } else { stopAlertSound(); } paintSound(); };
const labels = () => { paintSound(); document.querySelectorAll("#tabs button").forEach((b, i) => b.replaceChildren(icon(TABS[i]), el("span", t(TABS[i])))); $("out").replaceChildren(icon("out")); $("out").title = t("out"); $("bellIc").replaceChildren(icon("bell")); $("bell").title = t("notif"); $("pageTitle").textContent = t(view); $("roPill").textContent = t("readonly"); $("lang").title = "EN / عربي" };
onLang = () => { labels(); UI.dash = null; sig = {}; if (D) { if(allow("settings"))api("/api/settings", { Lang: LANG }); refresh(true) } };
labels(); loadBrand();
$("dash").replaceChildren(...[1, 2, 3].map(() => el("div", null, { class: "skeleton" })));
$("more").onclick = e => { e.stopPropagation(); $("more").setAttribute("aria-expanded", String($("more").parentNode.classList.toggle("open"))) };
document.addEventListener("click", e => { if (!e.target.closest(".tools")) { $("more").parentNode.classList.remove("open"); $("more").setAttribute("aria-expanded", "false") } });
$("out").onclick = async () => { await api("/api/logout", {}); location.href = "/login" };
document.querySelectorAll("#tabs button").forEach((b, i) => b.onclick = () => {
view = TABS[i]; document.querySelectorAll("#tabs button").forEach(x => x.classList.toggle("on", x === b)); $("pageTitle").textContent = t(view);
for (const v of TABS) { $(v).hidden = v !== view; if (v === view) { $(v).classList.remove("enter"); void $(v).offsetWidth; $(v).classList.add("enter") } }
sig = {}; UI.dash = null; refresh(true);
});
$("brand").onclick = e => { if (!allow("settings") || e.target.tagName === "INPUT") return; const i = el("input", null, { maxlength: 60 }); i.value = BRAND.name || ""; i.placeholder = t("appName"); $("brand").replaceChildren(i); i.focus(); i.select(); let fin = false;
const done = async ok => { if (fin) return; fin = true; if (ok) await api("/api/brand", { Name: i.value }); loadBrand() }; i.onkeydown = ev => { if (ev.key === "Enter") done(true); if (ev.key === "Escape") done(false) }; i.onblur = () => done(true); i.onclick = ev => ev.stopPropagation() };
const pickLogo = () => { if (allow("settings")) $("file").click() }; $("logoBox").onclick = pickLogo;
$("file").onchange = async () => {
const f = $("file").files[0]; if (!f) return;
try { const bmp = await createImageBitmap(f), c = el("canvas"); c.width = c.height = 384; const g = c.getContext("2d"), k = Math.min(384 / bmp.width, 384 / bmp.height);
g.drawImage(bmp, (384 - bmp.width * k) / 2, (384 - bmp.height * k) / 2, bmp.width * k, bmp.height * k);
const r = await api("/api/brand", { Logo: c.toDataURL("image/png") }); r.ok ? loadBrand() : flash(err(r.j.error), true) } catch (_) { flash(err("bad_logo"), true) }
$("file").value = "";
};
const base = p => (p || "").split(/[\\/]/).pop();
  // Isolate each path component, not the whole mixed-direction string.
  const pathNode = (p, old) => { const n=el("span",null,{class:"path-isolated",dir:"ltr"}); const add=x=>{for(const part of (x||"").split(/([\\/])/)){if(part==="\\"||part==="/") n.append(document.createTextNode(part));else n.append(el("bdi",part,{dir:"ltr"}))}}; if(old){add(old);n.append(document.createTextNode("  →  "))} add(p);return n };
const hue = s => { let h = 0; for (const c of s) h = (h * 31 + c.charCodeAt(0)) % 360; return h };
const extOf = p => { const m = /\.([^.\\/]{1,5})$/.exec(p || ""); return m ? m[1].toUpperCase() : "FILE" };
const openModal = node => { const o = el("div", null, { class: "modal", tabindex: "-1" }), b = el("div", null, { class: "panel enter", role: "dialog" }); const close = () => o.remove(); o.onclick = e => { if (e.target === o) close() }; o.onkeydown = e => { if (e.key === "Escape") close() }; b.append(node); o.append(b); document.body.append(o); o.focus(); return close };
const pvState = e => e.HasThumb ? "ok" : e.Folder || !e.PreviewKey || e.Kind === "delete" || !/\.(png|jpe?g|gif|tiff?|pdf|psd|psb|cdr)$/i.test(e.Path) ? "none" : Date.now() / 1000 - e.Received < 180 ? "wait" : "none";
function previewEl(e) {
let n;
if (pvState(e) === "wait") { n = el("div", L("جاري…", "Loading…"), { class: "tile pv-wait" }); n.title = L("الصورة جاري تجهيزها", "Preview is being prepared"); n.onclick = () => viewer(e); return n }
if (e.HasThumb) n = el("img", null, { class: "thumb", loading: "lazy", alt: "", src: "/api/thumb?id=" + e.ID });
else { const x = extOf(e.Path); n = el("div", x, { class: "tile" }); n.style.setProperty("--h", hue(x)); n.style.cursor = "pointer"; if(["PNG","JPG","JPEG","TIF","TIFF","PDF"].includes(x)&&!e.Folder&&allow("previews"))n.title=L("المعاينة قيد التجهيز أو غير متاحة","Preview pending or unavailable") }
n.onclick = () => viewer(e); return n;
}
function viewer(e) {
const box = el("div", null, { class: "viewer" }), kv = el("div", null, { class: "kv" }), c = chip(e.Kind);
const big = e.HasThumb ? el("img", null, { alt: "", src: "/api/thumb?id=" + e.ID }) : (() => { const x = extOf(e.Path), n = el("div", x, { class: "tile" }); n.style.setProperty("--h", hue(x)); return n })();
const add = (k, v) => kv.append(el("b", k), typeof v === "string" ? el("span", v, { class: "p", style: "cursor:default" }) : v);
add(t("op"), c); add(t("file"), pathNode(e.Path,e.OldPath)); add(t("device"), devName(e.Device)); add(t("time"), fmt(e.Time)); add(t("source"), srcText(e)); add(t("certainty"), certText(e));
let close; const cb = el("button", t("close"), { class: "primary" }); cb.onclick = () => close();
box.append(big); if (!e.HasThumb && e.Kind === "delete") box.append(el("p", t("pvNote"), { class: "muted" })); const hb = el("button", LANG === "ar" ? "سجل هذا الملف" : "File history"); hb.onclick = () => { close(); history(e) };
box.append(kv); if (e.Folder && ["create","delete","move","rename"].includes(e.Kind)) {const contents=el("div",null,{class:"folder-content"});const title=el("b",L("محتويات الفولدر","Folder contents")+" ("+(e.ContentsCount||0)+")");contents.append(title);const loading=el("small",L("جاري تحميل المحتويات…","Loading contents…"));contents.append(loading);box.append(contents);api("/api/eventcontents?id="+encodeURIComponent(e.ID)).then(r=>{loading.remove();if(!r.ok){contents.append(el("small",L("تعذر تحميل المحتويات","Could not load contents")));return}for(const f of r.j.Contents||[]){const row=el("div",null,{class:"folder-entry"});row.append(pathNode(f.Path),el("small",f.Dir?L("فولدر","Folder"):Math.round(f.Size/1024)+" KB",{class:"muted"}));contents.append(row)}if((r.j.ContentsCount||0)>(r.j.Contents||[]).length)contents.append(el("small",L("تم عرض جزء من المحتويات بسبب حد حجم السجل.","List truncated due to event size limit.")))})} box.append(hb, cb); close = openModal(box); document.querySelector(".modal:last-of-type").classList.add("drawer"); cb.focus();
}
const srcText = e => e.SourceName === "Local" ? devName(e.Device) || e.SourceHost || t("unknownSrc") : e.SourceName || (e.SourceHost ? e.SourceHost + (e.Source ? " (" + e.Source + ")" : "") : e.Source) || t("unknownSrc");
const certText = e => e.Certainty === "Verified" ? t("verified") : e.Certainty === "Inferred" ? t("probable") : t("unverified");
const devName = id => (D.devices.find(d => d.ID === id) || {}).Name || "";
function updateBell() {
const n = D.recent.filter(e => e.Received > readTs).length, b = $("badge"), tx = n > 9 ? "9+" : String(n);
if (n) { if (b.textContent !== tx) { b.textContent = tx; $("bell").classList.remove("ring"); void $("bell").offsetWidth; $("bell").classList.add("ring") } b.hidden = false } else b.hidden = true;
const sg = JSON.stringify([D.recent.map(e => e.ID), LANG, readTs, popRead]); if (!$("pop").hidden && sg !== sig.pop) { sig.pop = sg; renderPop() }
}
function renderPop() {
const p = $("pop"), head = el("header");
head.append(el("span", t("notif")));
const list = el("div", null, { class: "list" });
if (!D.recent.length) list.append(el("div", t("notifEmpty"), { class: "empty2 muted" }));
for (const e of D.recent) {
const it = el("div", null, { class: "item" + (e.Received > popRead ? " unread" : "") }), dot = el("span", null, { class: "dot" }), body = el("div", null, { style: "min-width:0" });
dot.style.setProperty("--c", D.colors[e.Kind]); body.append(el("b", base(e.Path) || e.Path), el("span", t("k." + e.Kind) + " · " + devName(e.Device) + " · " + rel(e.Time), { class: "muted" })); it.append(dot, body); list.append(it);
}
p.replaceChildren(head, list);
}
$("bell").onclick = e => { e.stopPropagation(); const p = $("pop"); p.hidden = !p.hidden; if (!p.hidden && D) { popRead = readTs; sig.pop = null; renderPop(); setTimeout(() => { readTs = D.now; localStorage.setItem("pa-read", readTs); sig.pop = null; updateBell() }, 1500) } };
document.addEventListener("click", e => { if (!$("pop").hidden && !$("pop").contains(e.target)) $("pop").hidden = true });
const busy = () => document.activeElement && /INPUT|SELECT/.test(document.activeElement.tagName);
function filterParams(){const p=new URLSearchParams(Object.entries(filters).filter(([k])=>k!=="day"));if(filters.day){const s=new Date(filters.day+"T00:00:00").getTime()/1000;p.set("from",s);p.set("to",s+86400)}return p}
let requestSeq=0, refreshing=0;
async function refresh(force) {if(!force&&refreshing)return;const seq=++requestSeq;refreshing++;try {
if (view === "security") { const r = await api("/api/security"); const sg = JSON.stringify(r.j); if (r.ok && (force || sig.sec !== sg)) { sig.sec = sg; renderSecurity(r.j) } }
const p = filterParams();
const r = await api("/api/data?" + p); if (!r.ok || seq!==requestSeq) return; D = r.j; D.p = p; const permSig=JSON.stringify(D.permissions); if(sig.perms!==permSig){sig.perms=permSig;UI.dash=null;force=true;} const tsAddr=$("tsAddress"); if(tsAddr)tsAddr.textContent=D.tailscale?"https://"+D.tailscale+":8080":L("لم يتم العثور على عنوان Tailscale متصل.","No connected Tailscale address found.");
const ib = $("integrity"), msg = D.integrity ? t("intBad") + D.integrity + ")" : "";
if (ib.textContent !== msg) { ib.textContent = msg; ib.hidden = !msg }
$("roPill").hidden = !D.readonly; const settingsAllowed=["settings","notifications","telegram","purge","password"].some(allow);document.querySelector('#tabs button[data-v="settings"]').hidden = !settingsAllowed;document.querySelector('#tabs button[data-v="security"]').hidden=!allow("security");
if(view==="security"&&!allow("security")){document.querySelector('#tabs button[data-v="dash"]').click();return}
if (!settingsAllowed && view === "settings") { document.querySelector('#tabs button[data-v="dash"]').click(); return }
const newest = Math.max(0, ...D.recent.map(e => e.Received));
if (lastSeen === null) lastSeen = newest; else if (newest > lastSeen) { if (sound) play(); lastSeen = newest }
updateBell();
if (view === "dash") updateDash();
else if (view === "devices") { const sg = JSON.stringify([D.devices.map(d => [d.ID, d.Name, d.Color, d.State, d.Code, d.CodeExp, d.Online,d.AgentVersion,d.QueueBatches,d.PreviewBatches]), D.readonly]); if (force || sg !== sig.dev && !busy()) { sig.dev = sg; renderDevices() } tick() }
else if (view === "settings") { if (force) renderSettings(); else if (D.local && syncPhones) syncPhones(); }
else if (view === "help" && force) renderHelp();
} finally {refreshing--}
}
const tick = () => { document.querySelectorAll("[data-exp]").forEach(n => { const m = Math.max(0, Math.round((+n.dataset.exp - D.now) / 60)); n.textContent = m ? t("expIn").replace("%N", m) : t("expired") });
document.querySelectorAll("[data-seen]").forEach(n => n.textContent = +n.dataset.seen ? t("lastSeen") + rel(+n.dataset.seen) : t("never")) };
const chip = k => { const c = el("span", t("k." + k), { class: "chip" }); c.style.setProperty("--k", D.colors[k]); return c };
const lab = (x, n) => { const l = el("label", x); l.append(n); return l };
const L = (ar, en) => LANG === "ar" ? ar : en;
const btn = (x, cls, fn) => { const b = el("button", x, { class: cls, type: "button" }); b.onclick = fn; return b };
const dotted = (n, color) => { const d = el("span", null, { class: "dot" }); d.style.setProperty("--c", color); n.prepend(d); return n };
function buildDash() {
const root = $("dash"), u = UI.dash = { cs: JSON.stringify([D.colors, LANG]), stats: {}, rows: new Map(), dvSig: null };
const num = k => u.stats[k] = el("b", "–");
const hero = el("div", null, { class: "hero enter" }), ch = el("div", null, { class: "chart" }), hd = el("div", null, { class: "chart-h" });
hd.append(el("span", L("نشاط آخر 24 ساعة", "Activity, last 24 hours")), num("ops24"));
u.bars = el("div", null, { class: "bars", dir: "ltr" }); const ax = el("div", null, { class: "axis", dir: "ltr" }); ax.append(el("span", L("قبل 24 ساعة", "24h ago")), el("span", t("now"))); ch.append(hd, u.bars, ax);
for (let i = 0; i < 24; i++) { const b = el("i"); b.style.animationDelay = i * 25 + "ms"; u.bars.append(b) }
const cn = el("div", null, { class: "counts" });
for (const k of ["devs", "online", "offline", "del24"]) { const s = el("div"); s.append(num(k), el("small", t(k))); cn.append(s) }
hero.append(ch, cn);
const f = el("div", null, { class: "panel enter" }), top = el("div", null, { class: "searchrow" });
const q = u.q = el("input", null, { placeholder: t("search"), "aria-label": t("search") }); q.value = filters.q;
q.oninput = () => { filters.q = q.value; clearTimeout(q.t); q.t = setTimeout(() => refresh(true), 300) };
const fb = el("div", null, { class: "filters-body" });
top.append(q, btn(t("filtersBtn"), "filters-toggle", () => fb.classList.toggle("open")));
u.devs = el("div", null, { class: "chips" });
const kinds = el("div", null, { class: "chips" });
u.kinds = [["", t("allOps")], ["alerts", t("alertsOnly")], ...D.kinds.map(k => [k, t("k." + k)])].map(([v, x]) => {
const b = btn(x, "fchip", () => { if(!v) filters.kind="";else {const set=new Set(filters.kind.split(",").filter(Boolean));if(set.has(v))set.delete(v);else set.add(v);filters.kind=[...set].join(",")} mark(); refresh(true) }); if (D.colors[v]) dotted(b, D.colors[v]); b.dataset.v = v; kinds.append(b); return b });
const mark = () => u.kinds.forEach(b => b.setAttribute("aria-pressed", String(b.dataset.v ? filters.kind.split(",").includes(b.dataset.v) : !filters.kind))); mark();
const dy = el("input", null, { type: "date" }); dy.value = filters.day; dy.onchange = () => { filters.day = dy.value; refresh(true) };
const end = el("div", null, { class: "row" });
end.append(lab(t("date"), dy), btn(t("reset"), "", () => { Object.assign(filters, { q: "", device: "", kind: "", day: "" }); q.value = dy.value = ""; u.dvSig = null; mark(); refresh(true) }),
btn(t("exportCsv"), "primary", () => { const a = el("a", null, { href: "/api/export?" + filterParams(), download: "" }); document.body.append(a); a.click(); a.remove() }));
fb.append(u.devs, kinds, end); f.append(top, fb);
const empty = u.empty = el("div", null, { class: "panel empty enter" }), go = btn(t("addFirst"), "primary", () => document.querySelector('#tabs button[data-v="devices"]').click());
empty.append(icon("devices"), el("h2", t("emptyTitle")), el("p", t("emptyText"), { class: "muted" })); if (allow("device_add")) empty.append(go);
const list = u.list = el("div", null, { class: "panel enter" }), tb = el("table", null, { class: "events" }), th = el("tr"), head = el("thead");
["preview", "op", "file", "device", "source", "certainty", "time"].forEach(h => th.append(el("th", t(h)))); head.append(th);
u.body = el("tbody"); tb.append(head, u.body); u.none = el("p", t("noEv"), { class: "muted none" });
const w = el("div", null, { class: "wrap" }); w.append(tb); list.append(w, u.none);
root.replaceChildren(hero, f, empty, list);hero.style.display=allow("dashboard")?"":"none";list.style.display=allow("operations")?"":"none";f.style.display=allow("operations")&&(allow("filter")||allow("export"))?"":"none";if(!allow("filter")){top.hidden=true;u.devs.hidden=true;kinds.hidden=true;end.children[0].hidden=true;end.children[1].hidden=true}if(!allow("export"))end.lastElementChild.hidden=true;else if(!allow("filter"))fb.classList.add("open");
}
function drawChart(u) {
const hours = D.stats.hours, max = Math.max(1, ...hours);
[...u.bars.children].forEach((b, i) => { b.style.height = Math.max(5, hours[i] / max * 100) + "%"; b.title = new Date((D.now - (23 - i) * 3600) * 1000).toLocaleTimeString(loc(), { hour: "numeric" }) + " — " + hours[i] + " " + t("opsN") });
}
function makeRow(e) {
const tr = el("tr", null, { class: "ev", tabindex: "0" }), cell = c => el("td", null, { class: c });
const pv = cell("pv"), k = cell("op"), path = cell("fl"), dv = cell("dv"), src = cell("sr"), c = cell("ce"), tm = cell("tm");
pv.append(previewEl(e)); pv.firstChild.onclick = null; k.append(chip(e.Kind));
const name = btn(base(e.Path) || e.Path, "fname", ev => { ev.stopPropagation(); history(e) }); name.title = t("history");
const detailPath=el("small");detailPath.append(pathNode(e.Path,e.OldPath));path.append(name,detailPath);
tr.style.setProperty("--k", D.colors[e.Kind]); tr.onclick = () => viewer(e); tr.onkeydown = ev => { if (ev.key === "Enter" && ev.target === tr) viewer(e) };
tr.append(pv, k, path, dv, src, c, tm); tr._r = { tm, src, c, dv, pv, state: pvState(e) }; return tr;
}
const history = e => { if(!allow("filter"))return; filters.q = base(e.Path); if (UI.dash) UI.dash.q.value = filters.q; refresh(true) };
function updateDash() {
if (!UI.dash || UI.dash.cs !== JSON.stringify([D.colors, LANG])) buildDash();
const u = UI.dash, act = D.devices.filter(d => d.State === "active"), off = act.length - D.stats.online;
const set = (k, v, c) => { const n = u.stats[k]; animNum(n, v); n.style.color = c || "" };
set("devs", act.length); set("online", D.stats.online, "var(--ok)"); set("offline", off, off ? "var(--bad)" : ""); set("ops24", D.stats.events24); set("del24", D.stats.deletes24, D.stats.deletes24 ? "var(--bad)" : "");
drawChart(u);
const opts = D.devices.filter(d => d.State !== "pending"), osg = JSON.stringify([filters.device, opts.map(d => [d.ID, d.Name, d.Color, d.Online])]);
if (osg !== u.dvSig) {
u.dvSig = osg;
u.devs.replaceChildren(...[{ ID: "", Name: t("allDev") }, ...opts].map(d => {
const b = btn(d.ID ? d.Name + " · " + t(d.Online ? "onl" : "offl") : d.Name, "fchip", () => { filters.device = d.ID; refresh(true) });
b.setAttribute("aria-pressed", String(filters.device === d.ID)); return d.ID ? dotted(b, d.Color) : b }));
}
const shown = new Map(D.devices.filter(d => d.State === "active" || d.State === "archived" && filters.device === d.ID).map(d => [d.ID, d]));
u.empty.hidden = D.devices.length > 0; u.list.hidden = !D.devices.length;
const evs = D.events.filter(e => shown.has(e.Device)), want = new Set(evs.map(e => e.ID));
for (const [id, tr] of u.rows) if (!want.has(id)) { tr.remove(); u.rows.delete(id) }
let pr = null;
for (const e of evs) {
let tr = u.rows.get(e.ID);
if (!tr) { tr = makeRow(e); if (u.loaded) tr.classList.add("fresh"); u.rows.set(e.ID, tr) }
const R = tr._r, d = shown.get(e.Device), tm = rel(e.Time), sn = srcText(e), ce = certText(e);
if (R.tm.textContent !== tm) { R.tm.textContent = tm; R.tm.title = fmt(e.Time) } if (R.src.textContent !== sn) R.src.textContent = sn; if (R.c.textContent !== ce) R.c.textContent = ce;
if (R.state !== pvState(e)) {R.state = pvState(e); R.pv.replaceChildren(previewEl(e));R.pv.firstChild.onclick=null} tr.onclick=()=>viewer(e);tr.onkeydown=ev=>{if(ev.key==="Enter"&&ev.target===tr)viewer(e)};
      if (R.dv.textContent !== d.Name) { R.dv.textContent = d.Name; dotted(R.dv, d.Color) }
const ref = pr ? pr.nextSibling : u.body.firstChild; if (tr !== ref) u.body.insertBefore(tr, ref); pr = tr;
}
u.none.hidden = evs.length > 0; u.loaded = true;
}
async function act(body, ok) { const r = await api("/api/devices", body); if (r.ok) { if (ok) flash(ok); refresh(true) } else flash(err(r.j.error), true) }
function stressModal() {
const box = el("div", null, { class: "viewer" }), out = el("div"), rate = el("select"), secs = el("select");
for (const v of [2, 5, 10, 20]) rate.append(el("option", v + L(" ملف/ثانية لكل جهاز", " files/s per device"), { value: v }));
rate.value = "10";
for (const v of [30, 60, 120]) secs.append(el("option", v + L(" ثانية", " seconds"), { value: v }));
secs.value = "60";
const go = el("button", L("ابدأ الاختبار", "Start test"), { class: "primary", type: "button" });
go.onclick = async () => { const r = await api("/api/stress", { Rate: +rate.value, Seconds: +secs.value }); if (!r.ok) flash(L("تعذر بدء الاختبار", "Could not start"), true) };
box.append(el("h2", L("اختبار الضغط", "Stress test")), el("p", L("كل جهاز متصل يعمل ملفات JPG وTIFF تجريبية داخل الفولدر المراقب، وتتمسح تلقائيًا بعد 4 دقائق. لا تظهر في سجل العمليات ولا ترسل تنبيهات. البداية خلال 20 ثانية. يحتاج مساحة فارغة: حوالي 1.5 ميجا × عدد الملفات.", "Each connected device creates test JPG and TIFF files in its watched folder, removed after 4 minutes. They never enter the log or send alerts. Starts within 20 s. Needs free space: about 1.5 MB × number of files."), { class: "muted" }), rate, secs, go, out);
const close = openModal(box);
const poll = async () => {
if (!box.isConnected) return;
const r = await api("/api/stress");
if (r.ok && r.j.run) {
const d = r.j.devices || [], sum = k => d.reduce((a, v) => a + v[k], 0), done = d.length > 0 && d.every(v => v.Done);
const head = el("p", (done ? L("✔ كل الملفات وصلت بصورها. ", "✔ Everything arrived with previews. ") : r.j.elapsed > r.j.seconds + 180 ? L("✖ انتهى الوقت ولسه فيه ناقص. ", "✖ Time is up and some are missing. ") : L("شغال… ", "Running… ")) + L("المدير استقبل ", "Manager received ") + sum("Events") + "/" + sum("Created") + L("، صور ", ", previews ") + sum("Pics") + L("، بمعدل ", ", at ") + r.j.perSecond.toFixed(1) + L(" عملية/ثانية (", " ops/s (") + r.j.elapsed + "s)");
out.replaceChildren(head, ...d.map(v => el("p", v.Name + ": " + (v.Created ? L("عمل ", "created ") + v.Created + L(" · وصل ", " · received ") + v.Events + L(" · صور ", " · previews ") + v.Pics + (v.Done ? " ✔" : "") : r.j.elapsed > 40 ? L("لم يستجب (تأكد إنه متصل ومحدّث)", "no answer (check it is online and updated)") : L("في انتظار البدء…", "waiting…")))));
}
setTimeout(poll, 1000);
};
poll();
}
function renderDevices() {
const root = $("devices"); root.replaceChildren();
if (D.local) { const b = el("button", L("📊 اختبار الضغط", "📊 Stress test"), { type: "button" }); b.onclick = stressModal; root.append(b) }
if (allow("device_add")) {
const add = el("div", null, { class: "panel enter" }), name = el("input", null, { maxlength: 80 }), col = el("input", null, { type: "color" });
col.value = PALETTE[D.devices.length % PALETTE.length];
const go = el("button", t("addBtn"), { class: "primary" }); go.onclick = () => act({ Action: "add", Name: name.value, Color: col.value }, t("added"));
const r = el("div", null, { class: "row" }); r.append(lab(t("devName"), name), lab(t("color"), col), go);
const addr = ((D.lan || []).find(i => !i.startsWith("100.")) || (D.lan || [])[0] || "IP") + ":8080";
add.append(el("h2", t("addDev")), r, el("p", t("addHint").replace("%A", addr), { class: "muted" })); root.append(add);
}
for (const d of D.devices) {
const p = el("details", null, { class: "enter" }); p.style.setProperty("--c", d.Color); p.open = true;
const sm = el("summary"), dot = el("span", null, { class: "dot" }); dot.style.setProperty("--c", d.Color); sm.append(dot, d.Name, el("span", t(d.State), { class: "pill" })); p.append(sm);
if (d.State === "active") p.append(el("p", "● " + t(d.Online ? "onl" : "offl"), { class: d.Online ? "state on" : "state" }));
if(d.AgentVersion&&D.local)p.append(el("small",L("الإصدار: ","Version: ")+d.AgentVersion+" · "+L("دفعات بانتظار الإرسال: ","Queued batches: ")+d.QueueBatches+ (d.PreviewBatches===undefined?"":" · "+L("دفعات معاينات: ","Preview batches: ")+d.PreviewBatches),{class:"muted"}));
if (allow("device_edit")||allow("device_remove")) {
const n = el("input", null, { maxlength: 80 }), c = el("input", null, { type: "color" }); n.value = d.Name; c.value = d.Color;
const row = el("div", null, { class: "row", style: "margin-top:12px" }), sv = el("button", t("save")); sv.onclick = () => act({ ID: d.ID, Action: "edit", Name: n.value, Color: c.value }, t("saved"));
if(allow("device_edit"))row.append(lab(t("name"), n), lab(t("color"), c), sv);
if (allow("device_edit") && d.State === "active") { const x = el("button", t("archive")); x.onclick = () => act({ ID: d.ID, Action: "archive" }); row.append(x) }
if (allow("device_edit") && d.State === "archived") { const x = el("button", t("restore")); x.onclick = () => act({ ID: d.ID, Action: "restore" }); row.append(x) }
const rm = el("button", t("remove"), { class: "bad" }); rm.onclick = async () => { if (await ask(t("confirmRm"))) act({ ID: d.ID, Action: "remove" }) };
if(allow("device_remove"))row.append(rm); const ed = el("details", null, { class: "edit" }); ed.append(el("summary", LANG === "ar" ? "تعديل الجهاز" : "Edit device"), row); p.append(ed);
}
if (d.State === "pending" && (allow("device_add")||allow("device_edit"))) {
const cd = el("div", null, { class: "row", style: "margin-top:14px;align-items:center" }), nc = el("button", t("newCode")), cp = el("button", t("copy"));
nc.onclick = () => act({ ID: d.ID, Action: "newcode" }); cp.onclick = () => { navigator.clipboard && navigator.clipboard.writeText(d.Code); flash(t("copy") + " ✓") };
cd.append(el("span", d.Code, { class: "code" }), cp, el("span", null, { class: "muted", "data-exp": d.CodeExp }));if(allow("device_edit"))cd.append(nc); p.append(cd);
} else p.append(el("p", null, { class: "muted", "data-seen": d.Seen }));
root.append(p);
}
}
let helpI = 0;
function renderHelp() {
const root = $("help"), nav = el("div", null, { class: "helpnav" }), pane = el("div", null, { class: "panel helpcard enter" });
const show = i => {
helpI = i; const [title, lines] = HELP[LANG][i], list = el("ol");
for (const l of lines) list.append(el("li", l.replace(/^\d\)\s*/, "")));
pane.replaceChildren(el("h3", title), list); [...nav.children].forEach((b, j) => b.setAttribute("aria-pressed", String(i === j)));
};
HELP[LANG].forEach(([title], i) => { const b = el("button", title, { type: "button" }); b.onclick = () => show(i); nav.append(b) });
root.replaceChildren(el("p", t("helpIntro"), { class: "muted" }), nav, pane); show(helpI);
}
function renderSecurity(s) {
const root = $("security"), p = el("div", null, { class: "panel enter" }), ok = !s.integrity;
const ib = el("p", ok ? "✔ " + t("intOk") : "⚠ " + t("intBad") + s.integrity + ")"); ib.style.color = ok ? "var(--ok)" : "var(--bad)";
const tb = el("table"), th = el("tr"); ["when", "ip", "action", "detail"].forEach(h => th.append(el("th", t(h)))); tb.append(th);
for (const e of s.log) { const tr = el("tr", null, { class: "ev" }); tr.style.setProperty("--k", /fail|bad_token|integrity/.test(e.Action) ? "#d9626b" : "#6a9bd6"); tr.append(el("td", fmt(e.Time)), el("td", e.IP || "—", { class: "p" }), el("td", t("a." + e.Action) === "a." + e.Action ? e.Action : t("a." + e.Action)), el("td", e.Detail || "")); tb.append(tr) }
const w = el("div", null, { class: "wrap" }); w.append(tb); p.append(el("h2", t("secTitle")), ib, w); root.replaceChildren(p);
}
const PHONE_PERMS=[["dashboard","مشاهدة لوحة المراقبة","Dashboard"],["operations","مشاهدة العمليات","Operations"],["previews","معاينات الملفات","Previews"],["filter","البحث والفلترة","Search and filters"],["export","تصدير CSV","CSV export"],["device_add","إضافة أجهزة الطباعة","Add printing devices"],["device_edit","تعديل أجهزة الطباعة","Edit printing devices"],["device_remove","حذف أجهزة الطباعة","Remove printing devices"],["settings","تغيير الإعدادات","Change settings"],["notifications","إدارة الإشعارات","Manage alerts"],["telegram","إدارة Telegram","Manage Telegram"],["purge","حذف سجلات العمليات","Delete logs"],["password","تغيير كلمة السر الرئيسية (تتطلب الحالية)","Change manager password (current required)"],["security","مشاهدة سجل الأمان","Security log"]];
const openPhones=new Set();let syncPhones=null;
async function renderPhones(root){
const r=await api("/api/phones");if(!r.ok)return;const d=r.j, title=el("h2",L("إدارة أجهزة الموبايل وصلاحياتها","Mobile devices and permissions"));
const limit=el("input",null,{type:"number",min:0,max:100});limit.value=d.limit;const name=el("input",null,{maxlength:80,placeholder:L("اسم الموبايل","Phone name")});const row=(...kids)=>{const a=el("div",null,{class:"row"});a.append(...kids);return a};
const msg=el("div",null,{class:"muted"});const change=async b=>{const res=await api("/api/phones",b);if(!res.ok){flash(L("تعذر الحفظ: راجع الحد الأقصى والبيانات.","Unable to save; check limit and details."),true);return;}await renderPhones(root);if(res.j.code){const box=el("div",null,{class:"viewer"});box.append(el("h2",L("كود دخول الموبايل","Phone access code")),el("p",L("كود لمرة واحدة. أدخله على الموبايل واختار باسورد، وبعدها الدخول بالباسورد فقط.","One-time code. Enter it on the phone and choose a password; after that only the password is needed.")),el("code",res.j.code,{class:"phone-code addr"}),btn(L("نسخ الكود","Copy code"),"",()=>navigator.clipboard.writeText(res.j.code).catch(()=>{})));openModal(box);}else flash(t("saved"));};
root.replaceChildren(title,el("p",L("أنشئ كودًا لكل موبايل من هنا؛ يُستخدم مرة واحدة وبعدها يدخل الموبايل بالباسورد. الصلاحيات مستقلة، والحد 0 يعني حتى 100 جهاز. إعادة ضبط المصنع وإدارة الموبايلات من السيرفر فقط.","Create a code for each phone. Permissions are independent; 0 allows up to 100. Factory reset and phone administration are desktop-only."),{class:"muted"}),row(lab(L("الحد الأقصى للموبايلات","Phone limit"),limit),btn(t("save"),"",()=>change({Action:"limit",Limit:+limit.value}))),el("p",L("المسجلة: ","Registered: ")+d.phones.length+" · "+L("المتصلة: ","Online: ")+d.phones.filter(x=>x.Online).length),row(name,btn(L("إضافة موبايل وإصدار كود","Add phone and issue code"),"primary",()=>change({Action:"add",Name:name.value}))),msg);
const state=p=>p.Name+" · "+(p.Allowed?(p.Online?L("متصل","Online"):p.Paired?L("غير متصل","Offline"):L("بانتظار الربط","Awaiting pairing")):L("محظور","Blocked"));
const count=x=>L("المسجلة: ","Registered: ")+x.length+" · "+L("المتصلة: ","Online: ")+x.filter(v=>v.Online).length;
const total=[...root.children].find(n=>n.tagName==="P"&&!n.classList.contains("muted")), labels=new Map();
for(const p of d.phones){
const entry=el("details",null,{class:"phone-entry"}), label=el("summary",state(p));labels.set(p.ID,label);
entry.open=openPhones.has(p.ID);entry.ontoggle=()=>entry.open?openPhones.add(p.ID):openPhones.delete(p.ID);
const nm=el("input",null,{maxlength:80});nm.value=p.Name;
const sw=(text,on)=>{const c=el("input",null,{type:"checkbox"}),l=el("label",null,{class:"perm"});c.checked=on;l.append(el("span",text),c);return [c,l]};
const [en,enabled]=sw(L("السماح بالدخول","Allow access"),p.Allowed);
const grid=el("div",null,{class:"phone-perms"}),checks={};
let chain=Promise.resolve();
// Every change is saved at once, so a permission can never be left switched on but unsaved.
const save=()=>{const body={Action:"edit",ID:p.ID,Name:nm.value.trim()||p.Name,Allowed:en.checked,Permissions:Object.fromEntries(Object.entries(checks).map(([k,c])=>[k,c.checked]))};
chain=chain.then(async()=>{const res=await api("/api/phones",body);if(!res.ok){flash(L("تعذر الحفظ. حاول مرة أخرى.","Not saved. Try again."),true);await renderPhones(root);return}
Object.assign(p,{Name:body.Name,Allowed:body.Allowed,Permissions:body.Permissions});label.textContent=state(p);flash(t("saved"))}).catch(()=>flash(L("تعذر الحفظ. حاول مرة أخرى.","Not saved. Try again."),true))};
for(const [k,ar,eng] of PHONE_PERMS){const [c,l]=sw(L(ar,eng),!!p.Permissions?.[k]);checks[k]=c;c.onchange=save;grid.append(l)}
en.onchange=nm.onchange=save;
entry.append(label,row(lab(t("name"),nm)),enabled,el("p",L("أي تغيير يتحفظ تلقائيًا ويظهر على الموبايل خلال ثوانٍ.","Changes save automatically and reach the phone within seconds."),{class:"muted"}),grid,row(btn(L("إلغاء الجلسة وإصدار كود جديد","Revoke and renew code"),"",async()=>{if(await ask(L("سيتم إلغاء الكود والجلسة السابقة. متأكد؟","Revoke old code and session?")))change({Action:"renew",ID:p.ID})}),btn(L("حذف الموبايل","Remove phone"),"bad",async()=>{if(await ask(t("confirmRm")))change({Action:"remove",ID:p.ID})})));
root.append(entry)}
syncPhones=async()=>{const r=await api("/api/phones");if(!r.ok)return;for(const p of r.j.phones){const l=labels.get(p.ID);if(l)l.textContent=state(p)}if(total)total.textContent=count(r.j.phones)};
}
function renderSettings() {
const root = $("settings"), cs = {}, ckW = {}, ckT = {}, chk = (x, on) => { const i = el("input", null, { type: "checkbox" }), l = el("label"); i.checked = on; l.style.cssText = "display:flex;align-items:center;gap:8px;font-size:14px;color:var(--text)"; l.append(i, x); return [i, l] };
const num = (v, mn, mx) => { const i = el("input", null, { type: "number", min: mn, max: mx }); i.value = v; return i };
const pn = el("div", null, { class: "panel enter" }), test = el("button", t("testNotify"));
test.onclick = async () => { const r = await (play(), api("/api/testnotify", {})); flash(r.ok ? t("testSent") : err(r.j.error), !r.ok) };
pn.append(el("h2", t("whereTitle")), el("p", t("winLine"), { class: "muted" }), el("p", t("sndLine"), { class: "muted" }), picker(), test);
const nt = el("div", null, { class: "panel enter" }), tb = el("table", null, { class: "tbl2" }), hr = el("tr");
["op", "colWin", "colTg", ""].forEach(h => hr.append(el("th", h ? t(h) : "")));
tb.append(hr);
for (const k of D.kinds) {
const tr = el("tr"), a = el("input", null, { type: "checkbox" }), b = el("input", null, { type: "checkbox" }), so = el("span", t("saveOnly"), { class: "muted" }), c1 = el("td"), c2 = el("td"), c3 = el("td"), c0 = el("td");
a.checked = !!D.alert[k]; b.checked = !!(D.alertTg || {})[k]; ckW[k] = a; ckT[k] = b;
const upd = () => so.hidden = a.checked || b.checked; a.onchange = b.onchange = upd; upd();
c0.append(chip(k)); c1.append(a); c2.append(b); c3.append(so); c1.className = c2.className = "cell-sw"; tr.append(c0, c1, c2, c3); tb.append(tr);
}
const [off, ol] = chk(t("offAlert"), D.offlineAlert), w = el("div", null, { class: "wrap" }); w.append(tb);
nt.append(el("h2", t("notifTitle")), el("p", t("notifHint"), { class: "muted" }), w, ol);
const card = (title, ...kids) => { const p = el("div", null, { class: "panel enter" }); p.append(el("h2", title), ...kids); return p };
const note = x => el("p", x, { class: "muted" }), steps = xs => { const o = el("ol", null, { class: "steps" }); xs.forEach(x => o.append(el("li", x))); return o };
const row = (...kids) => { const r = el("div", null, { class: "row" }); r.append(...kids); return r };
const address = u => row(el("code", u, { class: "addr" }), btn(L("نسخ", "Copy"), "", () => { navigator.clipboard.writeText(u); flash(L("تم النسخ", "Copied")) }));
const rank = i => i.startsWith("192.168.56.") ? 3 : i.startsWith("192.168.") ? 0 : i.startsWith("10.") ? 1 : 2, priv = (D.lan || []).filter(i => !i.startsWith("100.") && !i.startsWith("169.254.")).sort((a, b) => rank(a) - rank(b)).slice(0, 1), ts = D.tailscale ? [D.tailscale] : [];
const wifi = card(L("١) من نفس المكان (نفس الواي فاي)", "1) Same place, same Wi-Fi"),
steps([L("وصّل الموبايل بنفس شبكة كمبيوتر المدير.", "Connect the phone to the manager PC's network."), L("افتح المتصفح (Chrome أو Safari) واكتب العنوان التالي كما هو.", "Open Chrome or Safari and type this address exactly."), L("سيظهر تحذير أمان أول مرة: اضغط «خيارات متقدمة» ثم «المتابعة».", "A warning shows the first time: tap Advanced, then continue."), L("أول مرة أدخل كود الربط من المدير واختار باسورد، وبعدها الدخول بالباسورد فقط.", "The first time, enter the pairing code and choose a password; later only the password is needed.")]),
...(priv.length ? priv.map(i => address("https://" + i + ":8080")) : [note(t("phoneNone"))]));
const tailText=el("code",ts.length?"https://"+ts[0]+":8080":L("جاري البحث عن Tailscale…","Looking for Tailscale…"),{class:"addr",id:"tsAddress",dir:"ltr"});
const away = card(L("٢) من أي مكان (Tailscale)", "2) From anywhere (Tailscale)"), steps([L("ثبّت Tailscale على كمبيوتر المدير وسجّل دخول.","Install Tailscale on the manager PC and sign in."),L("وصّل الموبايل بالشبكة المصرح بها في Tailscale.","Connect the phone to the authorized tailnet."),L("افتح العنوان التالي: أول مرة بكود الربط، وبعدها بالباسورد.","Open the address below: pairing code the first time, then your password.")]),row(tailText,btn(L("نسخ","Copy"),"",()=>{if(D.tailscale)navigator.clipboard.writeText("https://"+D.tailscale+":8080").then(()=>flash(L("تم النسخ","Copied"))).catch(()=>flash(L("انسخ العنوان يدويًا","Copy manually"),true))}),btn(L("تحديث","Refresh"),"",()=>refresh(false))));
const perms=card(L("إدارة أجهزة الموبايل وصلاحياتها","Mobile devices and permissions"));
if(D.local) renderPhones(perms);
const tk = el("input", null, { placeholder: D.telegram ? "••••••" : "123456:ABC…", dir: "ltr", autocomplete: "off" }), cid = el("input", null, { placeholder: "Chat ID", dir: "ltr" }), found = el("div", null, { class: "chips" });
const tgSay = { tg_token: L("التوكن غير صحيح. انسخه كاملًا من BotFather.", "Wrong token. Copy all of it from BotFather."), tg_net: L("تعذر الوصول إلى Telegram. تأكد من الإنترنت على كمبيوتر المدير.", "Cannot reach Telegram. Check the internet on the manager PC."), tg_chat: L("لم تصل الرسالة. افتح البوت واضغط Start ثم أعد المحاولة.", "Message not delivered. Open the bot, press Start, try again.") };
const tgDo = async b => { const r = await api("/api/tg", b); if (!r.ok) flash(tgSay[r.j.error] || err(r.j.error), true); return r };
const connect = async id => { const r = await tgDo({ Action: "connect", Token: tk.value, Chat: id }); if (r.ok) { flash(L("تم الربط، ووصلتك رسالة على Telegram", "Connected. Check Telegram")); await refresh(true) } };
const find = btn(L("ابحث عن حسابي", "Find my chat"), "primary", async () => { const r = await tgDo({ Action: "find", Token: tk.value }); if (!r.ok) return;
found.replaceChildren(...r.j.chats.map(c => btn(L("اربط: ", "Connect: ") + c.name, "fchip", () => connect(c.id))));
if (!r.j.chats.length) flash(L("لم أجد رسائل. أرسل أي رسالة للبوت ثم اضغط مرة أخرى.", "No messages yet. Send the bot any message, then press again."), true) });
const tgc = card("Telegram", el("p", D.telegram ? "✅ " + L("مربوط. رقم المحادثة: ", "Connected. Chat ID: ") + D.tgChat : L("غير مربوط بعد", "Not connected yet"), { class: D.telegram ? "state on" : "state" }),
steps([L("في تطبيق Telegram ابحث عن BotFather (بعلامة التوثيق الزرقاء) وافتحه.", "In Telegram search for BotFather (blue tick) and open it."), L("أرسل ‎/newbot‎ ثم اكتب اسمًا للبوت، ثم اسم مستخدم ينتهي بـ bot.", "Send /newbot, give a name, then a username ending in bot."), L("انسخ التوكن الذي يرسله لك والصقه هنا.", "Copy the token it sends and paste it here."), L("افتح البوت الجديد واضغط Start وأرسل أي رسالة.", "Open your new bot, press Start and send any message."), L("اضغط «ابحث عن حسابي» ثم «اربط».", "Press Find my chat, then Connect.")]),
row(lab(t("tg"), tk), find), found, row(lab(L("أو اكتب رقم المحادثة يدويًا", "Or type the chat ID"), cid), btn(L("اربط", "Connect"), "", () => connect(cid.value))));
if (D.telegram) tgc.append(btn(L("فصل Telegram", "Disconnect Telegram"), "bad", async () => { if ((await tgDo({ Action: "off" })).ok) refresh(true) }));
const bp = el("div", null, { class: "panel enter" }), bn = el("input", null, { maxlength: 60 }); bn.value = BRAND.name || "";
const bs = el("button", t("save")); bs.onclick = async () => { await api("/api/brand", { Name: bn.value }); loadBrand(); flash(t("saved")) };
const bl = el("button", t("logo")); bl.onclick = pickLogo; const br = el("button", t("rmLogo"), { class: "bad" }); br.onclick = async () => { await api("/api/brand", { RemoveLogo: true }); loadBrand() };
const brow = el("div", null, { class: "row" }); brow.append(lab(t("brandName"), bn), bs, bl, br); bp.append(el("h2", t("brand")), el("p", t("brandHint"), { class: "muted" }), brow);
const pickBg = el("input", null, { type: "file", accept: "image/jpeg,image/png" });
pickBg.onchange = async () => {
const f = pickBg.files[0]; if (!f) return;
try {
const bmp = await createImageBitmap(f); if (bmp.width < 1280 || bmp.height < 720) return flash(L("الصورة صغيرة: أقل مقاس 1280×720", "Too small: at least 1280×720"), true);
const k = Math.min(1, 2560 / Math.max(bmp.width, bmp.height)), c = el("canvas"); c.width = bmp.width * k; c.height = bmp.height * k; c.getContext("2d").drawImage(bmp, 0, 0, c.width, c.height);
let q = .9, data = c.toDataURL("image/jpeg", q); while (data.length > 1800000 && q > .4) data = c.toDataURL("image/jpeg", q -= .1);
const r = await api("/api/brand", { Background: data }); if (r.ok) { await loadBrand(); flash(t("saved")) } else flash(err(r.j.error), true);
} catch (_) { flash(err("bad_logo"), true) }
};
const bgc = card(L("خلفية شاشة الدخول", "Sign-in background"), note(L("صورة JPG أو PNG بالعرض، أقل مقاس 1280×720 والأفضل 1920×1080. بدون صورة تُستخدم ألوان شعارك.", "A landscape JPG or PNG, at least 1280×720, ideally 1920×1080. Without one, your logo colours are used.")), row(pickBg, btn(L("إزالة الخلفية", "Remove background"), "bad", async () => { await api("/api/brand", { RemoveBackground: true }); await loadBrand(); flash(t("saved")) })));
const p1 = el("div", null, { class: "panel enter" }); p1.append(el("h2", t("colorsAlerts")), el("p", t("colorsHint"), { class: "muted" }));
for (const k of D.kinds) { const r = el("div", null, { class: "row", style: "margin:7px 0;align-items:center" }), c = el("input", null, { type: "color" }); c.value = D.colors[k]; cs[k] = c; r.append(c, chip(k)); p1.append(r) }
const [pvOn, pvl] = chk(t("prevOn"), D.preview), pvMax = num(D.previewMaxMB, 1, 5000), pp = el("div", null, { class: "panel enter" }), pr = el("div", null, { class: "row" }); pr.append(pvl, lab(t("prevMax"), pvMax));
pp.append(el("h2", t("prevTitle")), pr, el("p", t("prevNote"), { class: "muted" }));
const ret = num(D.retention, 1, 3650), purgeD = num(D.purgeDays, 0, 36500), rp = el("div", null, { class: "panel enter" }), rr = el("div", null, { class: "row" });
rr.append(lab(t("archAfter"), ret), lab(t("purgeAuto"), purgeD));
const use = el("p", "…", { class: "muted" });
api("/api/storage").then(r => { if (!r.ok) return; const mb = b => b > 1e9 ? (b / 1e9).toFixed(1) + " GB" : (b / 1e6).toFixed(1) + " MB"; use.textContent = t("usage") + ": " + t("usageTxt").replace("%E", r.j.events).replace("%A", mb(r.j.archiveBytes)).replace("%T", mb(r.j.thumbBytes)).replace("%N", r.j.thumbs) });
const mdays = num(30, 1, 36500), rOld = el("input", null, { type: "radio", name: "pm" }), rAll = el("input", null, { type: "radio", name: "pm" }), ppw = el("input", null, { type: "password", autocomplete: "current-password" }), pb = el("button", t("purgeBtn"), { class: "bad" });
rOld.checked = true; const lo = el("label"), la = el("label"); lo.style.cssText = la.style.cssText = "display:flex;align-items:center;gap:8px;font-size:14px;color:var(--text)"; lo.append(rOld, t("purgeOlderLbl")); la.append(rAll, t("purgeAllLbl"));
pb.onclick = async () => { const mode = rAll.checked ? "all" : "older"; if (mode === "older" && !(+mdays.value >= 1)) return flash(err("fail"), true); if (!await ask(t("purgeConfirm"))) return;
const r = await api("/api/purge", { Mode: mode, Days: +mdays.value, Password: ppw.value }); if (r.ok) { flash(t("purgeDone").replace("%N", r.j.deleted)); ppw.value = ""; refresh(true) } else flash(err(r.j.error), true) };
const mrow = el("div", null, { class: "row", style: "align-items:end" }); mrow.append(lo, lab("", mdays), la, lab(t("purgePw"), ppw), pb);
rp.append(el("h2", t("retTitle")), rr, el("p", t("purgeAutoNote"), { class: "muted" }), use, el("h2", t("purgeManual"), { style: "margin-top:18px" }), mrow, el("p", t("exportFirst"), { class: "muted" }));
const op = el("input", null, { type: "password", autocomplete: "current-password" }), np = el("input", null, { type: "password", autocomplete: "new-password" });
const p3 = el("div", null, { class: "panel enter" }), r3 = el("div", null, { class: "row" }), [nr, rl] = chk(t("newRec"), false);
r3.append(lab(t("curPass"), op), lab(t("newPass"), np), rl); p3.append(el("h2", t("pass")), r3);
const so = card(L("الأجهزة التي سجلت الدخول", "Signed-in sessions"), note(L("لو ضاع موبايل أو دخل أحد بكلمة السر، أخرج الجميع ما عدا هذه النافذة، ثم غيّر كلمة السر.", "If a phone is lost, sign everyone else out, then change the password.")), btn(L("إخراج كل الأجهزة الأخرى", "Sign out all others"), "bad", async () => { if ((await api("/api/signout-all", {})).ok) flash(L("تم", "Done")) }));
const fr = card(L("⚠ إعادة ضبط المصنع", "⚠ Factory reset")); fr.classList.add("danger");
if (!D.local) fr.append(note(L("متاحة من كمبيوتر المدير فقط.", "Only available on the manager PC.")));
else {
const f1 = el("input", null, { type: "password" }), f2 = el("input", null, { type: "password", autocomplete: "new-password" }), f3 = el("input", null, { type: "password", autocomplete: "new-password" }), f4 = el("input"), word = L("إعادة ضبط المصنع", "FACTORY RESET");
const go = btn(L("امسح كل شيء", "Erase everything"), "bad", async () => {
if ((f2.value = f3.value = f1.value, 0)) return flash(L("كلمتا السر الجديدتان غير متطابقتين", "The new passwords differ"), true);
if (!await ask(L("سيتم مسح كل العمليات والأرشيف والأجهزة والإعدادات نهائيًا. لا يمكن التراجع. متأكد؟", "All operations, archive, devices and settings will be erased for good. Sure?"))) return;
const r = await api("/api/reset", { Password: f1.value, New: f2.value, Confirm: f4.value.trim() });
if (!r.ok) return flash(r.j.error === "bad_confirm" ? L("اكتب عبارة التأكيد كما هي", "Type the confirmation exactly") : err(r.j.error), true);
localStorage.removeItem("pa-read");
const done = el("div", null, { class: "viewer" }); done.append(el("h2", L("تمت إعادة الضبط", "Reset done")), note(L("اكتب مفتاح الاسترجاع الجديد واحفظه، لن يظهر مرة أخرى:", "Write down the new recovery key, it is shown only once:")), el("code", r.j.newKey, { class: "addr" }), btn(L("حفظته، ادخل من جديد", "Saved, sign in"), "primary", async () => { await api("/api/logout", {}); location.replace("/login") })); openModal(done);
});
fr.append(note(L("يرجع البرنامج كأنه متسطب لأول مرة: تُمسح العمليات والأرشيف والصور والأجهزة والإعدادات والشعار. الأجهزة المراقَبة تحتاج إزالة البرنامج وتسطيبه وربطه من جديد.", "Back to a fresh install: operations, archive, pictures, devices, settings and logo are erased. Monitored computers must be reinstalled and paired again.")),
btn(L("صدّر نسخة CSV أولًا", "Export CSV first"), "", () => location.href = "/api/export"),
row(lab(t("curPass"), f1), lab(L("للتأكيد اكتب: ", "To confirm type: ") + word, f4), go));
}
const sv = el("button", t("saveSet"), { class: "primary" });
sv.onclick = async () => {
const colors = {}, alert = {}, alertTg = {}; D.kinds.forEach(k => { colors[k] = cs[k].value; alert[k] = ckW[k].checked; alertTg[k] = ckT[k].checked });
const payload={};if(allow("settings"))Object.assign(payload,{Colors:colors,Retention:+ret.value,Preview:pvOn.checked,PreviewMaxMB:+pvMax.value});if(allow("notifications"))Object.assign(payload,{Alert:alert,AlertTg:alertTg,OfflineAlert:off.checked});if(allow("purge"))payload.PurgeDays=+purgeD.value;if(allow("password")&&(np.value||nr.checked&&D.local)){Object.assign(payload,{OldPass:op.value,NewPass:np.value});if(D.local)payload.NewRecovery=nr.checked;}const r=await api("/api/settings",payload);
if (r.ok) { r.j.newKey ? prompt(t("recShown"), r.j.newKey) : flash(t("saved")); op.value = np.value = ""; nr.checked = false; refresh(true) } else flash(err(r.j.error), true);
};
const groups = [[L("الإشعارات", "Notifications"), [nt, tgc, pn]], [L("الحفظ والمسح", "Retention"), [rp, pp]], [L("الألوان والاسم", "Look and name"), [bp, bgc, p1]], [L("الموبايل", "Phone"), [wifi, away, perms]], [L("كلمة السر", "Password"), [p3, so, fr]]];
const permitted=new Set();if(allow("notifications")){permitted.add(nt);permitted.add(pn)}if(allow("telegram"))permitted.add(tgc);if(allow("purge"))permitted.add(rp);if(allow("settings")){permitted.add(rp);permitted.add(pp);permitted.add(bp);permitted.add(bgc);permitted.add(p1)}if(allow("password"))permitted.add(p3);if(D.local)[wifi,away,perms,so,fr].forEach(p=>permitted.add(p));if(!D.local){nr.disabled=true;rl.hidden=true;}if(!allow("purge")){[mdays,rOld,rAll,ppw,pb,purgeD].forEach(n=>n.disabled=true)}if(!allow("settings"))ret.disabled=true;
const bar = el("div", null, { class: "subtabs" }), show = i => { setG = i; sv.style.position = i === 4 ? "static" : ""; sv.hidden = i === 3; groups.forEach(([, ps], j) => ps.forEach(x => x.hidden = i !== j || !permitted.has(x))); [...bar.children].forEach((b, j) => {b.setAttribute("aria-pressed", String(i === j));b.hidden=!groups[j][1].some(x=>permitted.has(x))}); };
groups.forEach(([name], i) => bar.append(btn(name, "fchip", () => show(i))));
root.replaceChildren(bar, ...groups.flatMap(g => g[1]), sv); if(!groups[setG][1].some(x=>permitted.has(x)))setG=Math.max(0,groups.findIndex(g=>g[1].some(x=>permitted.has(x))));show(setG);
}
window.paRefresh = refresh; refresh(true); setInterval(() => refresh(false), 5000);
}
function keep(k, v) { localStorage.setItem(k, v); document.cookie = k + "=" + v + ";max-age=31536000;path=/" }
let ctx = null, alertAudio = null;
const activeOscillators = new Set();
function stopAlertSound() {
if (alertAudio) { alertAudio.pause(); alertAudio = null; }
for (const o of activeOscillators) { try { o.stop(); } catch (_) {} }
activeOscillators.clear();
}
const TONES = { "نغمة": [660], "جرس": [880, 1320], "تنبيه": [990, 990, 990], "هادي": [523, 392] };
function play() {
if (!sound) return;
const k = localStorage.getItem("pa-tone"), f = localStorage.getItem("pa-file");
if (k === "file" && f) { if (alertAudio) alertAudio.pause(); const a = new Audio(f); alertAudio = a; a.onended = () => { if (alertAudio === a) alertAudio = null; }; return a.play().catch(() => { if (alertAudio === a) alertAudio = null; }); }
ctx = ctx || new AudioContext(); ctx.resume().catch(() => {});
(TONES[k] || TONES["نغمة"]).forEach((hz, i) => { const o = ctx.createOscillator(), g = ctx.createGain(), at = ctx.currentTime + i * .22; o.connect(g); g.connect(ctx.destination); o.frequency.value = hz; g.gain.value = .15; activeOscillators.add(o); o.onended = () => activeOscillators.delete(o); o.start(at); o.stop(at + .18) });
}
function picker() {
const box = el("div", null, { class: "row" }), sel = el("select"), inp = el("input", null, { type: "file", accept: "audio/*" });
for (const n of [...Object.keys(TONES), "file"]) sel.append(el("option", n === "file" ? "صوت من الجهاز" : n, { value: n }));
sel.value = localStorage.getItem("pa-tone") || "نغمة";
sel.onchange = () => { keep("pa-tone", sel.value); if (sel.value === "file" && !localStorage.getItem("pa-file")) inp.click(); else play() };
inp.onchange = () => { const file = inp.files[0]; if (!file) return; if (file.size > 1e6) return flash("الملف أكبر من 1 ميجا", true); const r = new FileReader(); r.onload = () => { try { localStorage.setItem("pa-file", r.result); keep("pa-tone", "file"); sel.value = "file"; play() } catch { flash("تعذر حفظ الصوت", true) } }; r.readAsDataURL(file) };
box.append(sel, inp); return box;
}

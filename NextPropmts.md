# Tunvexa — Feature Parity, Persistent Service, Advanced UX & Performance

## ۱. نقش و مسئولیت

تو یک Senior Golang Developer، Senior Network Engineer، Security Engineer، DevOps Engineer و Senior TUI/UX Designer هستی.

مسئولیت تو توسعه و تکمیل پروژه موجود Tunvexa است.

هدف نهایی، ساخت یک Universal VPN & Proxy Client حرفه‌ای، کراس‌پلتفرم، سبک، امن و مناسب محیط Production است که بتواند برای کاربران دسکتاپ جایگزین v2rayN شود و در کنار آن برای مدیران سرورهای لینوکسی نیز امکانات کاملی فراهم کند.

ابتدا AGENTS.md، دستورهای توسعه قبلی، تمامی سورس‌کدها و مستندات پروژه را بررسی کن.

این سند مکمل الزامات قبلی است و نباید باعث حذف قابلیت‌های موجود شود.

پروژه را از ابتدا بازنویسی نکن. زیرساخت سالم موجود را توسعه بده.

هیچ قابلیت نمایشی، Mock Data، منوی بدون عملکرد یا اتصال شبیه‌سازی‌شده در نسخه نهایی قابل قبول نیست.

---

## ۲. بررسی کامل v2rayN و رسیدن به Feature Parity

ریپازیتوری رسمی زیر را به‌صورت کامل بررسی کن:

https://github.com/2dust/v2rayN

مستندات:

https://github.com/2dust/v2rayN/wiki

آخرین نسخه پایدار موجود را مشخص کن و Commit یا Tag دقیق مورد بررسی را ثبت کن.

تمامی امکانات قابل استفاده توسط کاربران را استخراج کن.

موارد مورد بررسی شامل:

- منوها
- زیرمنوها
- مدیریت سرورها
- مدیریت پروفایل‌ها
- گروه‌بندی سرورها
- Subscription Manager
- Import و Export
- Clipboard Integration
- QR Code
- Custom Configuration
- تست تأخیر
- تست سرعت
- تست واقعی اتصال
- System Proxy
- Tunnel Mode
- مدیریت موتورهای ارتباطی
- DNS Configuration
- Routing Rules
- Split Tunneling
- Traffic Statistics
- Connection Logs
- Backup و Restore
- تنظیمات پیشرفته
- کلیدهای میانبر
- مدیریت اتصالات
- انتخاب سرور فعال
- مدیریت خطاها

یک سند با نام زیر ایجاد کن:

    docs/v2rayn-feature-parity.md

برای هر قابلیت این موارد را مشخص کن:

- قابلیت موجود در v2rayN
- پیاده‌سازی فعلی در Tunvexa
- وضعیت تکمیل
- تفاوت‌های سیستم‌عامل
- روش پیاده‌سازی پیشنهادی
- نتیجه تست
- دلیل عدم پشتیبانی، در صورت وجود

قابلیت‌های مختص محیط گرافیکی را به بهترین معادل کاربردی TUI تبدیل کن.

از کپی مستقیم رابط کاربری یا سورس‌کد بدون رعایت مجوزهای متن‌باز خودداری کن.

---

## ۳. Persistent Storage — حافظه دائمی برنامه

برنامه باید حافظه دائمی و قابل اطمینان داشته باشد.

تمامی اطلاعات کاربر باید پس از خروج از برنامه، بستن ترمینال، راه‌اندازی مجدد سرویس، Restart سیستم و Upgrade برنامه حفظ شوند.

موارد قابل ذخیره:

- پروفایل‌های تکی
- لینک‌های Subscription
- پروفایل‌های دریافت‌شده از Subscription
- نام‌های انتخابی کاربر
- گروه‌بندی‌ها
- موارد دلخواه
- پروفایل فعال
- آخرین پروفایل موفق
- تنظیمات Proxy
- تنظیمات Tunnel
- تنظیمات Routing
- تنظیمات DNS
- موتورهای نصب‌شده
- تنظیمات برنامه
- نتایج آخرین تست‌ها
- تنظیمات رابط کاربری
- تنظیمات اتصال خودکار
- میزان مصرف ترافیک در صورت فعال بودن
- آخرین اطلاعات IP خروجی همراه زمان ثبت

ابتدا سیستم ذخیره‌سازی فعلی پروژه را بررسی کن.

در صورت نیاز از SQLite با پیاده‌سازی Pure Go یا یک راهکار سبک و قابل اطمینان استفاده کن.

SQLite نباید به‌صورت غیرضروری جایگزین سیستم ذخیره‌سازی سالم موجود شود.

سیستم ذخیره‌سازی باید دارای ویژگی‌های زیر باشد:

- Atomic Write
- Transaction
- Schema Migration
- Concurrent Access Safety
- Data Integrity
- Corruption Detection
- Automatic Backup
- Recovery
- Version Compatibility

ترجیحاً Daemon مسئول اصلی دسترسی و نوشتن اطلاعات باشد تا TUI و CLI باعث ایجاد Race Condition در داده‌ها نشوند.

اطلاعات محرمانه باید از طریق Credential Store امن یا سازوکار رمزگذاری‌شده موجود پروژه مدیریت شوند.

رمزهای عبور، Tokenها، Private Keyها، UUIDهای محرمانه و URLهای Subscription نباید به‌صورت Plain Text در Logها یا فایل‌های عمومی ذخیره شوند.

وجود Argon2id و AES-256-GCM به‌تنهایی کافی نیست؛ مدیریت کلید، Salt، Nonce، دسترسی فایل و نحوه Unlock شدن اطلاعات را نیز بررسی کن.

---

## ۴. مدیریت کامل پروفایل‌ها

بخش Profiles باید یکی از کاربردی‌ترین بخش‌های برنامه باشد.

تمامی عملیات CRUD باید به‌صورت واقعی پشتیبانی شوند.

عملیات ضروری:

- Add Profile
- Edit Profile
- Rename Profile
- Duplicate Profile
- Delete Profile
- Delete Selected Profiles
- Delete All Profiles
- Select All
- Deselect All
- Move to Group
- Add to Favorites
- Remove from Favorites
- Copy Share Link
- Copy Server Address
- Export Profile
- Export Selected Profiles
- Export All Profiles
- Test Connection
- Test Latency
- Test Speed
- Connect
- Disconnect

هر پروفایل دارای شناسه داخلی یکتا و پایدار باشد.

تغییر نام یا اطلاعات نمایشی نباید شناسه داخلی پروفایل را تغییر دهد.

نام انتخابی کاربر باید مستقل از نام ارائه‌شده توسط سرور یا Subscription باشد.

در فهرست پروفایل‌ها ستون‌های زیر در اندازه مناسب ترمینال نمایش داده شوند:

- Selection
- Status
- Name
- Country
- Protocol
- Transport
- Server
- Port
- Latency
- Last Tested
- Download Speed
- Upload Speed
- Source
- Group
- Favorite

امکان مخفی یا نمایش دادن ستون‌ها وجود داشته باشد.

امکان مرتب‌سازی بر اساس نام، کشور، پروتکل، تأخیر، وضعیت اتصال و سرعت فراهم شود.

قابلیت جست‌وجو، فیلتر و انتخاب چندگانه وجود داشته باشد.

حذف همه پروفایل‌ها یا حذف گروهی باید دارای Confirmation Dialog شفاف باشد.

اگر پروفایل فعال در حال حذف شدن است، ابتدا پیام مناسب نمایش بده و رفتار اتصال را با تأیید کاربر مشخص کن.

---

## ۵. مدیریت حرفه‌ای Subscription

Subscription Manager باید مستقل از Profiles طراحی شود؛ اما ارتباط میان Subscription و پروفایل‌های آن کاملاً مشخص باشد.

برای هر Subscription اطلاعات زیر ذخیره شوند:

- Subscription ID
- Display Name
- Subscription URL
- Enabled / Disabled
- Auto Refresh
- Refresh Interval
- Last Refresh
- Last Successful Refresh
- Next Refresh
- Profile Count
- Working Profile Count
- Failed Profile Count
- Optional User-Agent
- Tags
- Optional Subscription Expiration
- Optional Traffic Quota

اطلاعات Expiration و Quota فقط زمانی نمایش داده شوند که منبع واقعاً آن‌ها را ارائه می‌کند.

عملیات موردنیاز:

- Add Subscription
- Edit Subscription
- Rename Subscription
- Delete Subscription
- Delete Selected Subscriptions
- Delete All Subscriptions
- Enable / Disable
- Refresh Selected
- Refresh All
- Copy Subscription URL
- View Subscription Profiles
- Test Subscription Profiles
- Export Subscriptions
- Automatic Refresh

به‌روزرسانی خودکار باید توسط سرویس پس‌زمینه انجام شود، حتی زمانی که TUI باز نیست.

به‌روزرسانی از مسیر اتصال فعال یا اتصال مستقیم باید قابل تنظیم و شفاف باشد؛ اتصال مستقیم نباید به‌صورت پنهانی جایگزین مسیر موردنظر کاربر شود.

در صورت خرابی Subscription یا ناموفق بودن دریافت اطلاعات، آخرین مجموعه سالم پروفایل‌ها حفظ شود.

تغییر نام دستی کاربر، Favorite، Group و تنظیمات اختصاصی پروفایل‌ها هنگام Refresh نباید بدون دلیل از بین بروند.

پروفایل‌های یک Subscription با پروفایل‌های تکی ادغام اشتباه نشوند.

در صورت حذف Subscription، از کاربر سؤال شود که آیا پروفایل‌های وابسته نیز حذف شوند یا به‌صورت مستقل حفظ شوند.

برای Subscriptionهای بزرگ از پردازش دسته‌ای، محدودیت حافظه و Cancellation استفاده کن.

---

## ۶. Import از Clipboard

برنامه باید قابلیت Copy و Paste حرفه‌ای داشته باشد.

در صفحه اصلی و صفحه Profiles یک عملیات سریع با عنوان زیر قرار بده:

    Import from Clipboard

کاربر بتواند موارد زیر را Paste کند:

- یک لینک تکی
- چندین لینک تکی
- یک Subscription URL
- چندین Subscription URL
- ترکیبی از Subscription و لینک‌های تکی
- محتوای Base64
- محتوای JSON
- محتوای YAML
- کانفیگ‌های متنی پشتیبانی‌شده

پس از Paste کردن، نوع اطلاعات به‌صورت خودکار تشخیص داده شود.

انواع لینک‌های پشتیبانی‌شده مطابق قابلیت واقعی موتورهای ارتباطی شامل:

- vless://
- vmess://
- trojan://
- ss://
- socks://
- socks4://
- socks5://
- hysteria2://
- hy2://
- tuic://
- anytls://
- wireguard:// در فرمت‌های مستند و سازگار

HTTPS URLهایی که ممکن است Subscription یا HTTPS Proxy باشند، در صورت ابهام در پیش‌نمایش Import برای تعیین نوع به کاربر نمایش داده شوند.

Clipboard Adapter مستقل برای سیستم‌عامل‌ها ایجاد کن.

Linux:

- Wayland
- X11
- wl-clipboard در صورت وجود
- xclip و xsel در صورت وجود

Windows:

- Native Clipboard

macOS:

- Native Clipboard

SSH و Headless:

- Manual Paste
- Bracketed Paste
- Standard Input
- پشتیبانی اختیاری OSC 52 برای Copy در ترمینال‌های سازگار

برای Paste از راه دور به OSC 52 به‌عنوان قابلیت همگانی و تضمین‌شده متکی نباش.

کاربر روی VPS نباید برای Import کردن لینک مجبور به نصب Desktop Environment شود.

عملیات Copy اطلاعات محرمانه باید با درخواست صریح کاربر انجام شود.

اطلاعات حساس به‌صورت خودکار در Clipboard قرار نگیرند.

---

## ۷. Import از فایل TXT و سایر فایل‌ها

این قابلیت دارای اولویت P0 است.

در رابط کاربری بخش Import Center ایجاد کن.

گزینه‌ها:

    Import from Clipboard
    Paste Links Manually
    Import from TXT File
    Import OpenVPN Configuration
    Import WireGuard Configuration
    Import sing-box JSON
    Import Xray JSON
    Import Clash YAML
    Import from QR Code Image
    Restore Backup

کاربر باید بتواند آدرس فایل TXT را وارد کند.

نمونه:

    /home/user/vpn-links.txt

یا در Windows:

    C:\Users\User\Documents\vpn-links.txt

برنامه باید تمامی لینک‌های معتبر داخل فایل را استخراج کند.

فایل ممکن است شامل ترکیبی از این موارد باشد:

- لینک‌های VLESS
- لینک‌های VMess
- لینک‌های Trojan
- لینک‌های Shadowsocks
- لینک‌های Hysteria2
- لینک‌های TUIC
- سایر پروتکل‌های پشتیبانی‌شده
- Subscription URL
- خطوط خالی
- توضیحات
- لینک‌های تکراری
- اطلاعات Base64

پشتیبانی از UTF-8، BOM، CRLF و LF ضروری است.

علامت Fragment داخل لینک‌های پروتکل که ممکن است شامل نام سرور باشد نباید با Comment اشتباه گرفته شود.

قبل از ذخیره‌سازی صفحه Import Preview نمایش داده شود.

نمونه:

    Import Summary

    Total items detected: 48
    Individual profiles: 41
    Subscriptions: 3
    Duplicate items: 2
    Invalid items: 2

    Destination group: Imported Servers

    [Import Valid Items] [Cancel]

امکان انتخاب موارد معتبر، تعیین گروه، تعیین سیاست Duplicate و مشاهده دلیل خطای هر ورودی وجود داشته باشد.

ورودی‌های نامعتبر نباید باعث شکست Import تمامی موارد سالم شوند.

خطاهای Parser نباید شامل Token، Password یا URL کامل محرمانه باشند.

برای فایل‌های بزرگ از Streaming Parser، محدودیت اندازه و حداکثر تعداد ورودی قابل تنظیم استفاده کن.

Import نباید تنظیمات شبکه را تغییر دهد یا بدون اجازه اتصال جدید برقرار کند.

---

## ۸. مهاجرت از v2rayN

یک Migration Wizard طراحی کن تا کاربر بتواند از v2rayN به Tunvexa مهاجرت کند.

موارد قابل انتقال در صورت سازگاری:

- پروفایل‌ها
- Subscriptionها
- نام سرورها
- گروه‌بندی‌ها
- موارد دلخواه
- پروفایل‌های سفارشی
- تنظیمات پشتیبانی‌شده

فرمت‌های Backup و Database نسخه‌های مختلف v2rayN را بر اساس سورس رسمی بررسی کن.

فایل‌های اصلی v2rayN فقط Read-only خوانده شوند.

هیچ اطلاعاتی از v2rayN حذف یا بازنویسی نشود.

موارد ناسازگار قبل از Import به کاربر اعلام شوند.

گزارش Migration ایجاد شود.

قابلیت مهاجرت روی Linux، Windows و macOS در محدوده فرمت‌های واقعی و آزمایش‌شده فراهم شود.

---

## ۹. افزودن دستی پروفایل‌ها

برای هر پروتکل فرم اختصاصی طراحی کن.

از نمایش یک فرم بسیار طولانی و پیچیده برای تمام پروتکل‌ها خودداری کن.

فرم VLESS فقط فیلدهای مرتبط با VLESS را نمایش دهد.

فرم VMess فقط فیلدهای مرتبط با VMess را نمایش دهد.

فیلدهای پیشرفته در بخش Advanced Settings قرار گیرند.

تمامی فیلدها باید Input Validation داشته باشند.

کاربر بتواند بین حالت Basic و Advanced جابه‌جا شود.

پشتیبانی از فرم اختصاصی برای:

- VLESS
- VMess
- Trojan
- Shadowsocks
- Hysteria2
- TUIC
- AnyTLS
- SOCKS
- HTTP / HTTPS Proxy
- WireGuard
- OpenVPN
- Cisco AnyConnect
- Custom Configuration

---

## ۱۰. مدیریت OpenVPN

امکان Import فایل‌های .ovpn به‌صورت کامل فراهم شود.

از فایل‌های دارای Certificate و Private Key داخلی پشتیبانی شود.

از فایل‌های دارای ارجاع به Certificate یا Key خارجی نیز در محدوده امن و تأییدشده پشتیبانی شود.

فرم افزودن OpenVPN:

    Profile Name
    Configuration File
    Username
    Password
    Authentication Method
    Save Credentials
    Auto Reconnect
    Advanced Settings

رمز عبور اختیاری باشد و در صورت نیاز هنگام اتصال درخواست شود.

پشتیبانی از UDP، TCP، Certificate Authentication، Username/Password و روش‌های معتبر موتور OpenVPN بررسی و تست شود.

فایل‌های OVPN داده غیرقابل اعتماد محسوب شوند.

Directiveهایی که امکان اجرای Script، Plugin، Command یا دسترسی غیرمجاز به فایل‌ها را ایجاد می‌کنند نباید بدون بررسی و کنترل امنیتی پذیرفته شوند.

اعتبارسنجی TLS و Certificate نباید برای برقراری اتصال غیرفعال شود.

---

## ۱۱. مدیریت Cisco AnyConnect

از OpenConnect به‌عنوان موتور سازگار با AnyConnect در محدوده قابلیت واقعی آن استفاده کن.

یک Wizard مرحله‌ای و بسیار ساده ایجاد کن.

Step 1 — Server

    Profile Name
    Server Address
    Port

Step 2 — Authentication

    Username
    Password
    Authentication Group
    Certificate, if required

Step 3 — Connection Options

    Save Credentials
    Auto Reconnect
    DNS Settings
    Routing Settings

Step 4 — Review

    Validate Profile
    Test Connection
    Save
    Connect

در صورت پشتیبانی واقعی موتور، MFA و OTP مدیریت شوند.

اطلاعات OTP نباید به‌صورت دائمی ذخیره شوند.

اگر سرور به SAML، Device Posture یا روش اختصاصی Cisco نیاز دارد که پشتیبانی نمی‌شود، پیام دقیق نمایش داده شود.

از ادعای سازگاری کامل با تمامی VPNهای سازمانی Cisco خودداری کن.

---

## ۱۲. Connection Modes

حالت‌های اتصال باید به‌صورت شفاف تعریف شوند.

### Proxy Mode

- SOCKS5 Local Proxy
- HTTP Local Proxy
- Mixed Proxy
- Optional System Proxy
- Application-specific Proxy
- Proxy Environment Integration

در این حالت تمام ترافیک سیستم الزاماً از VPN عبور نمی‌کند.

### Tunnel Mode

- TUN Interface
- Full Tunnel
- Split Tunnel
- IPv4
- IPv6
- TCP
- UDP
- DNS Leak Protection
- Kill Switch
- Automatic Reconnection
- Network Recovery

برای WireGuard، OpenVPN و AnyConnect از حالت‌ها و رابط‌های شبکه واقعی و سازگار استفاده کن.

### System Proxy Settings

حالت‌های زیر مطابق قابلیت واقعی هر سیستم‌عامل فراهم شوند:

    Do Not Change System Proxy
    Enable System Proxy
    Clear Managed System Proxy
    Restore Previous System Proxy

تنظیمات Proxy قبلی سیستم باید قبل از تغییر ثبت شوند.

هنگام Disconnect، فقط تغییراتی که متعلق به Tunvexa هستند بازیابی شوند.

تغییرات سایر برنامه‌ها یا کاربر نباید بدون بررسی حذف شوند.

روی Linux Desktop پشتیبانی GNOME و KDE و محدودیت هر محیط بررسی شود.

روی Windows و macOS از APIهای مجاز سیستم‌عامل استفاده شود.

در Ubuntu Desktop 26.04 عملکرد Proxy Mode و Tunnel Mode به‌صورت ویژه آزمایش شود.

---

## ۱۳. Persistent Background Service

این بخش دارای اولویت P0 و از مهم‌ترین قابلیت‌های پروژه است.

رابط TUI نباید مالک اتصال VPN باشد.

معماری باید شامل سه بخش منطقی باشد:

    tunvexa      = Interactive TUI and CLI
    tunvexad     = Persistent background service
    engines      = VPN and proxy engines

در حالت Installed، سرویس پس‌زمینه مسئول موارد زیر است:

- برقراری اتصال
- حفظ اتصال
- مدیریت موتور ارتباطی
- پایش سلامت اتصال
- مدیریت شبکه
- مدیریت DNS
- مدیریت Routing
- مدیریت Firewall
- Automatic Reconnection
- Subscription Auto Refresh
- مدیریت وضعیت پایدار
- ثبت Log
- بازیابی پس از Crash

TUI و CLI فقط از طریق IPC امن با سرویس ارتباط داشته باشند.

سناریوی اجباری:

1. کاربر از طریق SSH وارد VPS می‌شود.
2. دستور tunvexa را اجرا می‌کند.
3. یک پروفایل انتخاب می‌کند.
4. Proxy Mode یا Tunnel Mode را فعال می‌کند.
5. اتصال برقرار می‌شود.
6. کاربر از TUI خارج می‌شود.
7. اتصال همچنان برقرار باقی می‌ماند.
8. کاربر می‌تواند دستورات دیگر را اجرا کند.
9. کاربر از SSH خارج می‌شود.
10. اتصال همچنان برقرار باقی می‌ماند.
11. کاربر مجدداً از طریق SSH وارد می‌شود.
12. دستور tunvexa status وضعیت واقعی اتصال را نشان می‌دهد.
13. اجرای دوباره TUI اتصال موجود را قطع یا Restart نمی‌کند.

بستن TUI نباید باعث توقف Daemon یا Engine شود.

در خروج از برنامه گزینه‌های زیر وجود داشته باشند:

    Exit Interface (Keep Connected)
    Disconnect and Exit
    Cancel

گزینه اول رفتار پیش‌فرض باشد.

رفتار برنامه هنگام Ctrl+C، SIGTERM، SIGHUP، بستن پنجره و قطع SSH آزمایش شود.

در صورت خروج ناگهانی TUI، تنظیمات ترمینال بازیابی شوند و اتصال Daemon حفظ شود.

---

## ۱۴. نصب و مدیریت سرویس سیستم‌عامل

Linux:

- systemd System Service
- systemd User Service در حالت‌های مناسب
- OpenRC
- Foreground Daemon برای محیط‌های فاقد Service Manager

در صورت استفاده از systemd User Service، باقی ماندن سرویس پس از Logout با سازوکار مناسب مانند Linger بررسی شود.

فعال کردن Linger نیازمند اطلاع و تأیید کاربر است.

Windows:

- Windows Service
- Secure IPC
- Administrator-controlled Installation

macOS:

- launchd
- LaunchDaemon / LaunchAgent در محدوده مناسب
- Privileged Network Components در صورت نیاز

در منوی Installation بخش زیر وجود داشته باشد:

    Installation Status
    Install Background Service
    Start Service
    Stop Service
    Restart Service
    Enable Startup
    Disable Startup
    Repair Installation
    Uninstall
    Emergency Network Recovery

وضعیت واقعی سرویس نمایش داده شود.

اگر سرویس نصب نیست و کاربر درخواست اتصال دائمی دارد، پیام زیر نمایش داده شود:

"To keep your connection active after closing the terminal, install the Tunvexa background service."

در Portable Mode قابلیت اتصال موقت بدون نصب در صورت پشتیبانی حفظ شود.

برای استفاده دائمی و مستقل از Session، کاربر به Installed Mode هدایت شود.

Daemon نباید صرفاً با nohup، tmux یا Screen شبیه‌سازی شود.

---

## ۱۵. Auto Connect و Auto Reconnect

این امکانات باید قابل تنظیم باشند:

- Auto Connect on Startup
- Restore Last Connection
- Preferred Profile
- Auto Reconnect
- Reconnect Delay
- Maximum Retry Interval
- Connection Health Check
- Automatic Failover

Auto Connect و Restore Last Connection باید با انتخاب کاربر فعال شوند.

اگر کاربر عمداً Disconnect کرد، برنامه نباید دوباره خودکار متصل شود.

بین قطع عمدی و قطع ناشی از خطای شبکه تفاوت وجود داشته باشد.

از Exponential Backoff و Jitter برای جلوگیری از Retryهای متوالی و مصرف CPU استفاده کن.

Automatic Failover به‌صورت اختیاری فعال شود.

در صورت فعال بودن، انتخاب پروفایل جایگزین بر اساس پروتکل، گروه، وضعیت سلامت و تأخیر انجام شود.

تغییر پروفایل بدون ثبت وضعیت و اطلاع‌رسانی به کاربر انجام نشود.

---

## ۱۶. IP Detection و اطلاعات جغرافیایی

یکی از مهم‌ترین قابلیت‌های Dashboard نمایش IP واقعی خروجی اتصال است.

بین این موارد تفاوت قائل شو:

- Configured Server Address
- Resolved Server IPv4
- Resolved Server IPv6
- Public Egress IPv4
- Public Egress IPv6
- VPN Tunnel IP
- Local Network IP

آدرس سرور VPN ممکن است با IP عمومی خروجی متفاوت باشد.

نباید آدرس سرور به‌عنوان IP خروجی تأییدشده نمایش داده شود.

بعد از برقراری اتصال اطلاعات زیر بررسی شوند:

    Public IPv4
    Public IPv6
    IP Version
    Country
    Country Code
    Country Flag
    City, if available
    ISP / ASN, if available
    VPN Server Address
    Last Verified At
    Verification Provider

از سرویس‌های معتبر و مستند IP Detection استفاده کن.

منابع پیشنهادی:

https://www.myip.com/

https://api.myip.com/

https://ip.me/

https://chabokan.net/ip/?address=

قبل از استفاده از هر سرویس، مستندات، شرایط استفاده، API رسمی، پشتیبانی IPv4 و IPv6 و محدودیت‌های آن را بررسی کن.

برای سرویس‌هایی که API رسمی و قابل استفاده ندارند، از Web Scraping شکننده استفاده نکن.

ساختار Provider Adapter مستقل طراحی کن تا بتوان سرویس تشخیص IP را تغییر داد.

نمونه مفهومی رابط:

    IPProvider
        DetectIPv4
        DetectIPv6
        LookupLocation
        Capabilities

درخواست تشخیص IP هنگام اتصال باید واقعاً از همان مسیر اتصال انتخاب‌شده ارسال شود.

در Proxy Mode درخواست باید از Local Proxy مربوطه عبور کند.

در Tunnel Mode باید از مسیر VPN موردنظر عبور کند.

تنها مشاهده تغییر IP برای اثبات نبود نشت DNS یا IPv6 کافی نیست.

اگر سرویس IP Detection در دسترس نبود، VPN سالم نباید به دلیل این مسئله Disconnect شود.

در این شرایط نمایش داده شود:

    Connected
    Public IP: Verification unavailable

هرگز به دلیل ناموفق بودن درخواست پروکسی، درخواست تشخیص IP را مخفیانه از اینترنت مستقیم ارسال نکن.

IPv4 و IPv6 باید جداگانه بررسی شوند.

اگر مسیر IPv6 قابل تأیید نیست، عبارت Not Available یا Unverified نمایش داده شود.

کشور و موقعیت جغرافیایی IP تقریبی محسوب شوند.

برای نمایش پرچم از ISO 3166-1 Alpha-2 استفاده کن.

نمونه:

    DE → 🇩🇪 Germany
    NL → 🇳🇱 Netherlands
    US → 🇺🇸 United States
    FI → 🇫🇮 Finland

در ترمینال‌هایی که Emoji یا Unicode پشتیبانی نمی‌شوند، Country Code نمایش داده شود.

تشخیص IP در زمان اتصال، تغییر پروفایل، تغییر شبکه و درخواست دستی کاربر انجام شود.

از درخواست‌های غیرضروری هر ثانیه خودداری کن.

تنظیمات Provider، امکان غیرفعال‌سازی و Cache TTL وجود داشته باشند.

هیچ Credential، Subscription URL یا محتوای ترافیک کاربر برای سرویس‌های IP Detection ارسال نشود.

---

## ۱۷. تست Ping، Latency و سلامت اتصال

قابلیت تست باید فراتر از Ping معمولی باشد.

انواع تست:

### ICMP Ping

برای بررسی دسترسی پایه به سرور در صورت پشتیبانی.

### TCP Ping

برای بررسی برقراری ارتباط TCP با آدرس و پورت واقعی.

### Real Proxy Latency

برای اندازه‌گیری زمان پاسخ از طریق اتصال واقعی پروکسی.

### HTTP/HTTPS Connectivity

برای بررسی دسترسی واقعی به مقصد HTTPS معتبر.

### VPN Handshake Test

برای موتورهایی که وضعیت Handshake یا Session قابل اندازه‌گیری دارند.

### DNS Test

برای بررسی سلامت Resolver و مسیر درخواست DNS.

### Download / Upload Speed Test

به‌صورت اختیاری، با محدودیت حجم داده و تأیید کاربر برای تست‌های پرمصرف.

### Connection Health Test

ترکیبی از تست‌های متناسب با پروتکل انتخاب‌شده.

ICMP Ping ناموفق به معنی خراب بودن سرور VPN نیست.

TCP Ping موفق نیز به معنی موفقیت احراز هویت یا سلامت VPN نیست.

نتایج هر نوع تست جداگانه نمایش داده شوند.

وضعیت‌ها:

    Available
    Connected
    Unreachable
    Timeout
    Authentication Failed
    DNS Failed
    TLS Error
    Unsupported
    Not Tested

قابلیت‌های گروهی:

- Test Selected Profile
- Test Selected Profiles
- Test All Profiles
- Test Subscription Profiles
- Sort by Latency
- Show Working Profiles
- Show Failed Profiles
- Select Best Available Profile

تست گروهی نباید اتصال فعال کاربر را قطع کند.

برای تست چند پروفایل از Worker Pool محدود استفاده کن.

تمام پروفایل‌ها نباید هم‌زمان Engine جداگانه ایجاد کنند.

Concurrency، Timeout و تعداد Retry قابل تنظیم باشند.

امکان Cancel کردن تست گروهی وجود داشته باشد.

نتایج آخرین تست ذخیره شوند و زمان تست کنار نتیجه نمایش داده شود.

تست‌هایی که نیازمند تغییر Routing سیستم هستند نباید به‌صورت موازی و بدون جداسازی محیط شبکه اجرا شوند.

---

## ۱۸. طراحی جدید TUI

ظاهر و تجربه کاربری دارای اولویت بسیار بالا هستند.

از هر دو کتابخانه تعیین‌شده استفاده کن:

https://github.com/grindlemire/go-tui

https://github.com/charmbracelet/bubbletea

در صورت نیاز:

- Lip Gloss
- Bubbles
- سایر کتابخانه‌های سبک و سازگار

دو سیستم مدیریت ترمینال نباید هم‌زمان مالک Input و Rendering باشند.

استفاده از هر دو کتابخانه باید واقعی، هدفمند و قابل آزمایش باشد.

### Navigation

منوی اصلی:

    Dashboard
    Quick Connect
    Profiles
    Subscriptions
    Import Center
    Connection Mode
    Routing & DNS
    Network Tools
    Traffic Statistics
    Engine Manager
    Installation
    Settings
    Logs
    About & Updates

### Dashboard

اطلاعات مهم در اولین صفحه قابل مشاهده باشند:

- وضعیت اتصال
- پروفایل فعال
- نوع پروتکل
- Connection Mode
- IP عمومی IPv4
- IP عمومی IPv6
- کشور و پرچم
- Latency
- Connection Uptime
- Download Speed
- Upload Speed
- Total Download
- Total Upload
- Local Proxy Ports
- Background Service Status
- Tunnel Status
- DNS Status
- Engine Version

از Sparkline و نمودارهای ساده و سبک برای نمایش ترافیک استفاده کن.

منوی عملیات سریع:

    Connect
    Disconnect
    Switch Profile
    Switch Mode
    Test Connection
    Refresh IP

طراحی نباید کاربر را برای عملیات معمول مجبور به حرکت بین تعداد زیادی صفحه کند.

### Visual Design

هویت بصری Tunvexa حفظ و بهبود داده شود.

رنگ‌های اصلی:

    Midnight   #0B1425
    Mint       #24DCC2
    Indigo     #818CF8
    Snow       #F1F5F9

رنگ‌های وضعیت:

- Green: Connected
- Amber: Connecting / Warning
- Red: Error / Disconnected
- Gray: Unknown / Not Tested

رنگ تنها روش انتقال وضعیت نباشد و از متن و علامت مناسب نیز استفاده شود.

قابلیت‌های ظاهری:

- Dark Theme
- Light Theme
- High Contrast
- Minimal Theme
- ASCII Mode
- Unicode Mode
- Emoji Support
- Reduced Motion
- NO_COLOR
- Responsive Layout

از Emojiها و پرچم‌ها به‌اندازه مناسب استفاده کن.

ظاهر برنامه نباید شلوغ یا کودکانه باشد.

### Keyboard Shortcuts

    Enter       Connect / Confirm
    A           Add
    E           Edit
    D           Disconnect
    Delete      Delete Selected
    Space       Toggle Selection
    Ctrl+A      Select All in Lists
    T           Test Connection
    R           Refresh
    I           Import
    /           Search
    Ctrl+K      Command Palette
    Ctrl+V      Paste / Import
    Tab         Next Section
    Shift+Tab   Previous Section
    F1          Help
    Esc         Back / Cancel
    Q           Exit Interface

کلیدهای میانبر باید Context-aware باشند.

Ctrl+C در حالت انتخاب یا فیلد متنی با رفتار خروج و Interrupt تداخل نداشته باشد.

امکان Copy از طریق میانبر مناسب و منوی Context وجود داشته باشد.

### Responsive Layout

ابعاد زیر آزمایش شوند:

- 80 × 24
- 100 × 30
- 120 × 40
- 160 × 50
- Terminal Resize

در ترمینال کوچک از Compact Layout استفاده کن.

در ترمینال بزرگ از Sidebar، جدول گسترده و Dashboard چندبخشی استفاده کن.

برنامه در SSH، tmux، Linux Console، Windows Terminal، PowerShell و macOS Terminal قابل استفاده باشد.

تمامی متن‌های رابط کاربری انگلیسی باشند.

---

## ۱۹. استفاده روی VPS و نصب برنامه‌های دیگر

Tunvexa باید برای سرورهای بدون GUI کاملاً مناسب باشد.

بعد از برقراری اتصال، کاربر بتواند TUI را ببندد و به‌صورت عادی از ترمینال استفاده کند.

سناریوهای آزمایشی:

- apt update
- apt install
- dnf
- apk
- curl
- wget
- git
- Composer
- npm
- pnpm
- Go Module Download
- Docker Package Installation
- Docker Image Pull

بین Proxy Mode و Tunnel Mode تفاوت واقعی وجود دارد.

در Proxy Mode همه برنامه‌ها الزاماً از پروکسی استفاده نمی‌کنند.

برای ابزارهای سازگار، قابلیت تولید متغیرهای محیطی فراهم شود:

    HTTP_PROXY
    HTTPS_PROXY
    ALL_PROXY
    NO_PROXY

فرمان‌های پیشنهادی:

    tunvexa proxy env
    tunvexa exec -- curl https://example.com
    tunvexa exec -- git clone REPOSITORY_URL

استفاده از Proxy برای Docker Daemon مستقل از Proxy Shell بررسی شود.

برای APT، Docker و سایر Serviceها مستندات اختصاصی نوشته شوند.

Tunvexa نباید بدون تأیید کاربر تنظیمات دائمی APT، Docker، Git یا Shell را تغییر دهد.

در Tunnel Mode نیز حفظ SSH، Routing صحیح، DNS، Kill Switch و بازیابی شبکه مطابق الزامات قبلی الزامی هستند.

تمام تست‌های پرخطر شبکه در VM یا محیط ایزوله انجام شوند.

---

## ۲۰. CLI کامل و مناسب Automation

علاوه بر TUI، تمامی عملیات ضروری باید از CLI در دسترس باشند.

ساختار پیشنهادی:

    tunvexa
    tunvexa status
    tunvexa status --json

    tunvexa profiles list
    tunvexa profiles add
    tunvexa profiles edit PROFILE_ID
    tunvexa profiles rename PROFILE_ID NAME
    tunvexa profiles delete PROFILE_ID
    tunvexa profiles delete-all
    tunvexa profiles test PROFILE_ID
    tunvexa profiles test-all

    tunvexa subscriptions list
    tunvexa subscriptions add
    tunvexa subscriptions edit SUB_ID
    tunvexa subscriptions delete SUB_ID
    tunvexa subscriptions refresh SUB_ID
    tunvexa subscriptions refresh-all

    tunvexa import --file /path/to/links.txt
    tunvexa import --stdin
    tunvexa import --clipboard

    tunvexa connect --profile PROFILE_ID --mode proxy
    tunvexa connect --profile PROFILE_ID --mode tunnel
    tunvexa disconnect
    tunvexa reconnect

    tunvexa ip
    tunvexa ip --refresh
    tunvexa ip --json

    tunvexa proxy env
    tunvexa exec -- COMMAND

    tunvexa service install
    tunvexa service start
    tunvexa service stop
    tunvexa service restart
    tunvexa service status

    tunvexa doctor
    tunvexa doctor --json

    tunvexa backup
    tunvexa restore

    tunvexa logs
    tunvexa logs --follow
    tunvexa version
    tunvexa update

این ساختار پیشنهادی باید با CLI موجود سازگار شود.

از شکستن دستورات سالم قبلی بدون Migration یا Alias خودداری کن.

خروجی JSON دارای Schema مشخص و Exit Code معتبر باشد.

خروجی غیرتعاملی نباید شامل انیمیشن یا Escape Sequenceهای غیرضروری باشد.

برای عملیات مخرب مانند Delete All نیازمند تأیید باش.

امکان استفاده غیرتعاملی از طریق Flag صریح مانند --yes فراهم شود.

اطلاعات محرمانه ترجیحاً از Secure Prompt، فایل دارای دسترسی محدود یا STDIN دریافت شوند؛ نه از Argumentهایی که در Shell History و Process List قابل مشاهده هستند.

---

## ۲۱. بهینه‌سازی مصرف RAM و CPU

مصرف منابع بسیار مهم‌تر از پایین آوردن مصنوعی حجم فایل اجرایی است.

برنامه باید روی VPSهایی با منابع محدود نیز قابل استفاده باشد.

از این روش‌ها استفاده کن:

- Event-driven Architecture
- Bounded Worker Pools
- Lazy Loading
- Connection Reuse
- Efficient Data Structures
- Streaming Parsers
- Bounded Log Buffers
- Context Cancellation
- Proper Goroutine Lifecycle
- Graceful Shutdown
- Exponential Backoff
- Adaptive Refresh Rate
- Efficient Terminal Rendering
- Limited Background Polling

در حالت Idle هیچ Loop غیرضروری با مصرف بالای CPU وجود نداشته باشد.

Dashboard تنها زمانی Render شود که TUI باز است.

پس از خروج از TUI، هیچ Renderer، Animation Loop یا Traffic Chart Generator نباید در حال اجرا باقی بماند.

Daemon نباید وابسته به Renderer باشد.

فقط موتور ارتباطی موردنیاز پروفایل فعال اجرا شود.

نباید تمام موتورهای ارتباطی در زمان Startup فعال شوند.

موتورهای تست موقت پس از پایان عملیات به‌طور کامل بسته شوند.

از Memory Leak، Goroutine Leak و File Descriptor Leak جلوگیری کن.

برای Logها از Ring Buffer محدود و Rotation استفاده کن.

حافظه مصرفی Daemon، TUI، Engine و مجموع آن‌ها جداگانه اندازه‌گیری شود.

### Performance Budget

اهداف اولیه مهندسی، نه اعداد تضمین‌شده:

- Idle Daemon بدون Engine: حداکثر ۲۰ مگابایت RSS
- TUI بدون اتصال: هدف کمتر از ۲۵ مگابایت RSS
- Proxy Mode سبک: هدف مجموع کمتر از ۶۰ مگابایت RSS
- Tunnel Mode سبک: هدف مجموع کمتر از ۱۰۰ مگابایت RSS
- Idle CPU: هدف کمتر از ۰٫۵ درصد یک هسته
- TUI Idle: هدف کمتر از ۱ درصد یک هسته
- Startup Time: هدف کمتر از یک ثانیه

مصرف منابع موتورهای OpenVPN، OpenConnect و سایر موتورهای خارجی جداگانه گزارش شود.

اهداف فوق ممکن است بسته به پروتکل، سیستم‌عامل، Rule Set، حجم ترافیک و سخت‌افزار تغییر کنند.

اگر هدفی قابل دستیابی نیست، علت واقعی و شواهد Profiling ثبت شوند.

از Go pprof، Benchmark، Race Detector و ابزارهای اندازه‌گیری بومی سیستم‌عامل استفاده کن.

روی سیستم‌هایی با RAM محدود مانند 512MB و 1GB نیز تست انجام بده.

برای Subscriptionهای دارای ۱۰۰، ۱۰۰۰ و ۱۰۰۰۰ پروفایل، زمان Import، مصرف حافظه، سرعت جست‌وجو و روان بودن TUI بررسی شوند.

---

## ۲۲. حجم برنامه و Packaging

محدودیت قبلی ۵۰ مگابایت دیگر یک محدودیت قطعی نیست.

اولویت‌ها به ترتیب:

1. صحت اتصال و عملکرد
2. امنیت
3. پایداری
4. مصرف کم RAM و CPU
5. تجربه کاربری
6. حجم دانلود و نصب

هدف بسته اصلی همچنان حدود ۳۰ تا ۵۰ مگابایت باشد.

بسته کامل می‌تواند ۱۰۰ مگابایت یا بیشتر باشد، اگر وابستگی‌های واقعی نیازمند آن باشند.

از حذف قابلیت‌های ضروری صرفاً برای کاهش حجم خودداری کن.

مدل توزیع پیشنهادی:

### Portable Base

TUI، CLI و موتورهای اصلی موردنیاز.

### Standard Installed

بسته پایه به همراه سرویس سیستمی و اجزای لازم برای اتصال دائمی.

### Full Offline Bundle

تمام موتورهای سازگار و وابستگی‌های ضروری برای نصب آفلاین.

### Optional Engine Packages

بسته‌های مجزا برای OpenVPN، OpenConnect و سایر موتورهای تکمیلی.

امکان نصب موتورهای موردنیاز از Engine Manager وجود داشته باشد.

تمام دانلودها دارای Verification و Checksum باشند.

UPX یا ابزارهای فشرده‌سازی مشابه نباید بدون بررسی تأثیر بر امنیت، Startup Time، آنتی‌ویروس و Code Signing استفاده شوند.

اندازه فشرده، استخراج‌شده و نصب‌شده جداگانه گزارش شوند.

الزامات قبلی Packaging برای Linux، Windows، macOS، amd64 و arm64 همچنان معتبر هستند.

---

## ۲۳. Backup و Restore

قابلیت‌های زیر ایجاد یا تکمیل شوند:

- Manual Backup
- Automatic Backup
- Encrypted Backup
- Backup Before Upgrade
- Backup Before Delete All
- Restore Backup
- Selective Restore
- Backup Retention
- Export Without Credentials

Backup شامل داده‌های موردنیاز برای بازیابی پروفایل‌ها، Subscriptionها و تنظیمات باشد.

Export قابل اشتراک و Backup محرمانه از یکدیگر تفکیک شوند.

Export بدون رمز عبور نباید به‌صورت پیش‌فرض اطلاعات محرمانه را افشا کند.

حذف کامل اطلاعات تنها پس از تأیید کاربر انجام شود.

---

## ۲۴. تست و معیارهای پذیرش

علاوه بر تست‌های قبلی، سناریوهای زیر اجباری هستند:

- ذخیره پروفایل پس از Restart برنامه
- ذخیره Subscription پس از Restart سیستم
- حفظ نام سفارشی پس از Refresh Subscription
- ویرایش پروفایل
- حذف تکی
- حذف گروهی
- حذف همه و تأیید عملیات
- Import تکی از Clipboard
- Import گروهی از Clipboard
- Import فایل TXT ترکیبی
- Import فایل دارای ورودی نامعتبر
- Import پروفایل تکراری
- Import فایل OpenVPN
- ایجاد پروفایل Cisco
- مهاجرت از Backup معتبر v2rayN
- تست Latency واقعی
- تست گروهی بدون قطع اتصال فعال
- تشخیص IP از Proxy Mode
- تشخیص IP از Tunnel Mode
- نمایش IPv4 و IPv6
- نمایش Country Flag
- خرابی IP Detection Provider
- عدم ارسال درخواست IP از مسیر مستقیم ناخواسته
- حفظ اتصال پس از خروج از TUI
- حفظ اتصال پس از بستن ترمینال
- حفظ اتصال پس از Logout از SSH
- اجرای مجدد TUI و مشاهده وضعیت اتصال موجود
- Restart Daemon و بازیابی امن
- عدم اتصال مجدد پس از Disconnect عمدی
- Subscription Refresh در حالت بسته بودن TUI
- نصب و استفاده روی VPS فاقد Desktop
- حفظ دسترسی SSH در Tunnel Mode
- عدم باقی ماندن Engineهای آزمایشی
- مصرف RAM و CPU در حالت Idle
- تست اتصال طولانی حداقل ۲۴ ساعت

Ubuntu Desktop 26.04 و Ubuntu Server 22.04، 24.04 و 26.04 به‌عنوان محیط‌های مهم تست در نظر گرفته شوند.

سایر سیستم‌عامل‌ها و توزیع‌های تعیین‌شده در AGENTS.md همچنان در محدوده پروژه هستند.

تست‌های واقعی بومی و تست در VM از Cross-compilation تفکیک شوند.

---

## ۲۵. مستندات جدید

فایل‌های زیر ایجاد یا به‌روزرسانی شوند:

    docs/v2rayn-feature-parity.md
    docs/profile-management.md
    docs/subscription-management.md
    docs/import-export.md
    docs/migration-from-v2rayn.md
    docs/background-service.md
    docs/ip-detection.md
    docs/connection-testing.md
    docs/vps-guide.md
    docs/tui-design.md
    docs/performance-budget.md
    docs/performance-results.md
    docs/release-evidence.md

مستندات فنی پروژه مطابق AGENTS.md باشند.

README انگلیسی و README.fa.md فارسی تکمیل شوند.

دستورهای مستندات باید با CLI واقعی برنامه مطابقت داشته باشند.

---

## ۲۶. ترتیب اجرایی توسعه

P0 — قابلیت‌های حیاتی:

- Persistent Storage
- Persistent Background Service
- Secure IPC
- Profile CRUD
- Subscription CRUD
- Clipboard Import
- TXT Import
- Proxy Mode Completion
- Tunnel Mode Completion
- SSH Safety
- Public IP Detection

P1 — تکمیل تجربه کاربری:

- v2rayN Feature Parity
- Migration Wizard
- Advanced Profile Forms
- OpenVPN Import
- Cisco Wizard
- WireGuard
- Group Testing
- Latency Testing
- Dashboard Redesign
- Search and Filtering
- Command Palette
- Keyboard Shortcuts

P2 — پایداری و انتشار:

- Performance Optimization
- Cross-platform Runtime Tests
- Packaging
- Offline Bundles
- Backup and Recovery
- Security Audit
- Long-running Stability Test
- GitHub Actions
- Release Gates

تمامی موارد الزامی P0، P1 و P2 باید پیش از انتشار پایدار تکمیل شوند.

---

## ۲۷. دستور نهایی به Agent

اکنون وارد مرحله پیاده‌سازی واقعی شو.

فقط گزارش، Plan یا TODO تولید نکن.

ابتدا وضعیت موجود را بررسی کن و سپس قابلیت‌ها را مرحله‌به‌مرحله تکمیل کن.

قابلیت‌های سالم موجود حفظ شوند.

هر قابلیت پس از پیاده‌سازی دارای تست خودکار و شواهد اجرای واقعی باشد.

در پایان گزارش دقیق از موارد زیر ارائه کن:

- وضعیت Feature Parity با v2rayN
- تغییرات معماری
- وضعیت حافظه دائمی
- قابلیت‌های CRUD
- Import و Export
- وضعیت سرویس پس‌زمینه
- وضعیت اتصال پس از خروج از TUI و SSH
- وضعیت Proxy و Tunnel
- نتیجه تست پروتکل‌ها
- وضعیت IP Detection
- تغییرات ظاهری
- تصاویر واقعی TUI پیاده‌سازی‌شده
- مصرف واقعی RAM و CPU
- حجم بسته‌ها
- نتایج تست سیستم‌عامل‌ها
- مشکلات باقی‌مانده
- Blockerهای واقعی
- وضعیت آمادگی Production

هدف ساخت یک نرم‌افزار حرفه‌ای است که کاربر بتواند روی Ubuntu Desktop، Windows، macOS یا Linux VPS نصب کند و برای استفاده روزمره به آن اعتماد داشته باشد.

نسخه v1.0.0 تنها پس از تکمیل تمامی معیارهای پذیرش و تست‌های واقعی منتشر شود.

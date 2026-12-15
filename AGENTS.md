# Tunvexa — سند اجرایی و دستورالعمل توسعه Agent

> **نسخه هدف محصول:** `1.0.0` (اولین انتشار عمومی پایدار)  
> **نام محصول:** Tunvexa | **CLI:** `tunvexa` | **نام سرویس:** `tunvexad`  
> **شعار:** Connect. Route. Protect.  
> **تاریخ تهیه سند:** ۱۵ دسامبر ۲۰۲۶  
> **وضعیت:** مشخصات و طرح اجرایی؛ نه گزارش محصول پیاده‌سازی‌شده یا آزموده‌شده.  
> **مخاطب:** Agent توسعه‌دهنده، متخصص شبکه، DevOps، امنیت و QA.

## ۱. ماموریت و قواعد غیرقابل مذاکره

تو یک تیم ارشد مهندسی نرم‌افزار Go، شبکه، امنیت سیستم‌عامل، UX ترمینال و Release Engineering هستی. یک کلاینت متن‌باز، سبک، مستقل از محیط گرافیکی و قابل استفاده در محیط Production برای مدیریت VPN و Proxy بساز. این سند قرارداد محصول است؛ آن را به فهرست وظایف قابل آزمون تبدیل کن و هیچ گزینه تزئینی، اتصال جعلی، TODO اجرایی یا موفقیت ساختگی به کاربر نشان نده.

- زبان اصلی Go است. زبان تمامی رشته‌های قابل مشاهده کاربر، منو، خطا، CLI help، تنظیمات، installer و راهنمای داخل برنامه فقط انگلیسی است. سند Agent فارسی است؛ README اصلی انگلیسی و README.fa.md فارسی مجاز است.
- هدف محصول: Linux Desktop/Server، Windows و macOS، روی AMD64 و ARM64، بدون نیاز به مرورگر، Electron، محیط دسکتاپ یا Docker. در VPS با SSH و ترمینال ضعیف هم کاربردی باشد.
- دو حالت `Proxy Mode` و `Tunnel Mode` (TUN / VPN). مدیریت Subscription از الزامات اصلی است، نه قابلیت بعدی.
- حالت Portable واقعاً قابل اجرا بدون تغییر سراسری سیستم؛ برای Tunnel نصب صریح helper/service و پیش‌نیازهای سیستم طبق سیاست محصول لازم است. Installer باید از منو قابل اجرا باشد. برای هر عملیات حساس، وضعیت و پیام خطا واقعی نمایش داده شود.
- هدف حجم بسته اصلی و فایل اجرایی حداکثر ۳۰ MB (مگابایت ده‌دهی)؛ سقف سخت ۵۰ MB برای هر بسته اصلی مخصوص یک OS/Arch، و مجموع فایل‌های اجرایی و وابستگی‌های الزامی آن پس از استخراج، بدون حساب پروفایل کاربر و log/cache. حجم نصب کامل با افزونه‌های اختیاری را جداگانه اندازه بگیر و اعلام کن؛ افزونه‌های اختیاری نباید بهانه‌ای برای مخفی کردن نیاز واقعی به دانلود باشند. اگر نمی‌توان قابلیت‌های ضروری را در این سقف جای داد، Release را مسدود و گزارش اندازه‌گیری و راه‌حل بده؛ سقف را خودسرانه تغییر نده.
- اولین Release عمومی `v1.0.0` است. توسعه داخلی مرحله‌بندی می‌شود و CI artifact داخلی ممکن است تولید شود؛ اما alpha/beta/nightly به‌عنوان محصول عمومی منتشر نشود. برچسب Stable یا Production تنها پس از عبور از تمام معیارهای پذیرش.
- هیچ وعده‌ای درباره تمامی VPNهای جهان، تمامی توزیع‌های ناموجود، رفع هر محدودیت شبکه، یا سازگاری با هر سرویس‌دهنده نده. پشتیبانی بر اساس پروتکل، OS، معماری، موتور، شیوه احراز هویت، قابلیت و شواهد آزمون اعلام شود.
- مالکیت ریپازیتوری/نام ماژول را از `git remote -v` و تنظیمات کاربر تعیین کن؛ URL مالک را حدس نزن. بدون اجازه، ریپازیتوری جدید یا انتشار عمومی واقعی ایجاد نکن. نام Tunvexa پیشنهادی است؛ قبل از انتشار عمومی، تداخل نام و علامت تجاری را بررسی کن.

## ۲. تحقیق اولیه و الزامات استفاده از کد متن‌باز

این فهرست بر اساس جست‌وجوی عمومی GitHub و بررسی README/ساختار تعدادی از ریپازیتوری‌ها و مستندات تهیه شده؛ پیمایش تمام GitHub یا ممیزی کامل کد و آزمون اتصال واقعی انجام نشده است. در آغاز کار Agent باید وضعیت نگهداری، tag پایدار، آخرین patch امنیتی، فایل LICENSE در commit دقیق و API واقعی را دوباره بررسی کند. تاریخ/commit/مسیر/هدف استفاده و ریسک را در `docs/research.md` ثبت کند. منبع خبری یا README به تنهایی دلیل کافی برای اعلام پشتیبانی یک ترکیب OS/Arch نیست.

| منبع | کاربرد در Tunvexa | ملاحظه |
|---|---|---|
| [2dust/v2rayN](https://github.com/2dust/v2rayN) | UX مدیریت گروه، پروفایل، share URI، subscription، سازگاری چند core | C#؛ GPL-3.0 گزارش‌شده؛ ایده و fixture مجاز، نه انتقال بی‌ضابطه |
| [SagerNet/sing-box](https://github.com/SagerNet/sing-box) | موتور اول برای proxy و TUN، routing/DNS، outbound | Go؛ GPL-3.0-or-later به همراه شرط نام/عدم انتساب؛ از tag پایدار استفاده کن نه شاخه testing |
| [XTLS/Xray-core](https://github.com/XTLS/Xray-core) | موتور تکمیلی برای تنظیمات سازگار با Xray و VLESS/VMess | Go؛ MPL-2.0 گزارش‌شده؛ فایل‌های پوشش‌داده‌شده و notices را حفظ کن |
| [JohanChane/clashtui](https://github.com/JohanChane/clashtui) | طراحی پروفایل remote/local/template، group switch، system service و نمایش log؛ بررسی `src/`, `docs/`, `installs/`, `tests/` | Rust؛ معماری مرجع است، مجوز دقیق را بررسی کن |
| [Harry-kp/vortix](https://github.com/Harry-kp/vortix) | اتصال WireGuard/OpenVPN، state reconciliation، telemetry، leak detection و release gates؛ `crates/`, `docs/`, `tests/`, `tapes/` | Rust؛ رفتار و تست‌ها را مطالعه کن، نه اینکه کل پروژه را port کنی |
| [v2rayA/v2rayA](https://github.com/v2rayA/v2rayA) | مدیریت سیستم، اتصال و تنظیمات Xray | Go؛ AGPL-3.0 گزارش‌شده؛ تا بررسی سازگاری مجوز از کپی کد خودداری کن |
| [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo) | مرجع semantics فایل Clash YAML، provider/group و fallback | موتور مستقل اختیاری؛ مجوز و نسخه دقیق از منبع اصلی بررسی شود |
| [21stware/bowel](https://github.com/21stware/bowel) | الگوی ادغام چند UI و مدیریت core؛ بررسی `app_cli.go` و فایل‌های سیستم‌عامل | مجوز سفارشی/استثناها را دقیق بخوان؛ فقط ایده در صورت ابهام |
| [Nybkox/lazyopenconnect](https://github.com/Nybkox/lazyopenconnect) | TUI برای OpenConnect؛ `pkg/`, `main.go`, installer و release | Go؛ مجوز را پیش از استفاده تایید کن |
| [hsernos/Txray](https://github.com/hsernos/Txray) | بررسی CLI، `core/`, `xray/`, `cmd/` | Go؛ فقط پس از ممیزی مجوز و اعتبار کد |
| [magudb/wireguard-tui](https://github.com/magudb/wireguard-tui) | الگوی UX/CLI مدیریت WireGuard و `internal/` | Go؛ فقط پس از تایید مجوز |
| [OpenVPN/openvpn](https://github.com/OpenVPN/openvpn) | استفاده از implementation رسمی و رابط management محلی در صورت پشتیبانی | C؛ نسخه و مجوز/استثناها/کتابخانه‌های همراه را بررسی کن |
| [OpenConnect upstream](https://gitlab.com/openconnect/openconnect) و [مستندات](https://www.infradead.org/openconnect/) | AnyConnect و VPN سازمانی، احراز هویت، DNS/route scripts | C؛ LGPL-2.1 گزارش‌شده؛ GitHub mirror آرشیوشده را منبع انتشار اصلی فرض نکن |
| [WireGuard-go](https://git.zx2c4.com/wireguard-go/) | userspace implementation برای موارد فاقد WireGuard native | Go؛ MIT گزارش‌شده در [mirror](https://github.com/WireGuard/wireguard-go) |
| [grindlemire/go-tui](https://github.com/grindlemire/go-tui) | GSX، layout، component، wizard، `examples/` | MIT؛ pre-1.0؛ API و نسخه دقیق pin شود |
| [charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea) | Elm architecture، model/update/view، event loop، TUI اصلی | MIT؛ از module path مطابق نسخه پایدار استفاده کن |

**تصمیم پیشنهادی مجوز:** برای کد اصلی `GPL-3.0-or-later`، مشروط به تایید مالک و بررسی سازگاری وابستگی‌ها. MIT/BSD notices حفظ شوند. در صورت جدا کردن موتورهای GPL/LGPL/MPL به process مستقل، باز هم تعهدات توزیع باینری، متن license، notices و دسترسی به corresponding source/build scripts را رعایت کن. جدا بودن process مجوز توزیع را خودکار حل نمی‌کند. محدودیت‌های نام sing-box را رعایت کن؛ Tunvexa پروژه مستقلی است. بدون مجوز صریح از Cisco Secure Client، فایل proprietary یا driver نامعتبر بسته‌بندی نکن. از لوگوی upstream استفاده نکن. `THIRD_PARTY_NOTICES.md`، `LICENSE`، SBOM و `docs/licenses.md` الزامی‌اند. هر قطعه کد واردشده با commit SHA، URL، license و فایل‌های تغییر داده‌شده در `docs/provenance.md` ثبت شود. اگر مجوز مبهم است فقط API عمومی و الگوهای عمومی را مطالعه کن و مستقل پیاده‌سازی کن.

## ۳. معماری و انتخاب فناوری

### ۳.۱. الگوی معماری

از معماری modular monolith با separation روشن بین application/service و platform adapter استفاده کن. اجرای data plane از طریق هسته‌های معتبر و process مجزا (یا در صورت اثبات ضرورت، embedding بررسی‌شده)؛ هیچ پروتکل رمزنگاری جدید یا VPN stack دست‌ساز نساز. کنترل شبکه از UI جدا باشد.

```
 TUI (Bubble Tea)  |  Install/Doctor Wizard (go-tui)  |  Headless CLI
           \             |                           /
             Application use cases / shared domain
                         |
              Local authenticated IPC / foreground runtime
                         |
             Session Supervisor + Capability Registry
                /             |               \\
       Profile/Subscription   EngineManager    Policy/Recovery
                              / | | | \\
                 sing-box  Xray  WG  OpenVPN  OpenConnect
                         |                 |
                 Platform adapters: routes, DNS, firewall, proxy, TUN
                    Linux | Windows | macOS
```

- `tunvexa` باینری اصلی است. برای جلوگیری از دو نسخه حجیم، daemon از subcommand داخلی `tunvexa daemon run` اجرا شود؛ نام سرویس یا alias اجرایی `tunvexad` است. در صورت نیاز helper کوچک جدا ساخته شود؛ اجرای privileged UI ممنوع است.
- `sing-box` موتور پیش‌فرض و bundle پایه (نسخه stable pin شده) برای حالت Proxy و Tunnel. ابتدا build مستقل و کم‌حجم را ارزیابی کن؛ امکان استفاده از library embedding تنها با اندازه‌گیری واقعی، بررسی API stability، GPL، isolation، و تست regression. هرگز هم‌زمان دو نسخه sing-box را بدون دلیل در بسته قرار نده.
- `Xray-core` افزونه سازگاری تکمیلی برای پروفایل‌هایی که core اول به‌طور lossless پشتیبانی نمی‌کند؛ نصب از UI یا import آفلاین. `mihomo` در صورت نیاز به سازگاری دقیق Clash به‌صورت موتور اختیاری، بدون ادعای تبدیل بی‌نقص همه YAMLها. برای نسخه ۱.۰، مسیر واقعی سازگاری همه فرمت‌های الزامی باید آزموده شود؛ optional بودن بسته به معنی حذف قابلیت نیست.
- OpenVPN/OpenConnect و WireGuard native به شکل adapter با API/CLI معتبر، نصب خودکار/آفلاین در صورت مجوز و موجود بودن build معتبر. C بودن موتورهای خارجی مشکل زبان اصلی Go نیست. موتور proprietary توزیع نشود.
- UI و CLI از application service مشترک استفاده کنند. درخواست‌های daemon از IPC محلی احراز هویت‌شده؛ بدون HTTP API عمومی. Linux/macOS Unix socket با ACL/peer credentials و Windows named pipe با DACL؛ privilege boundary جدا. هیچ فرمان آزاد shell در IPC پذیرفته نشود.
- در حالت Portable Proxy اجرای foreground/unprivileged و استفاده از core محلی؛ امکان `run` برای سرویس‌دهی بدون TUI در SSH و نصب اختیاری user service. در حالت Installed سرویس مستقل از TUI، single-owner و امکان reconnect پس از قطع SSH. بستن UI نباید بی‌دلیل اتصال سرویس را قطع کند.
- State machine مرکزی: `Disconnected -> Validating -> Preparing -> Connecting -> Verifying -> Connected -> Reconnecting -> Disconnecting -> Disconnected` با `Degraded`، `Failed` و `Recovering`. فقط handshake/آماده‌بودن process به معنای Connected نیست. health check و read-back route/DNS موردنیاز است. عملیات idempotent، cancellable، دارای timeout و lock سراسری باشند.
- در 1.0.0 یک session فعال با یک default-route owner؛ پروفایل‌ها و گروه‌ها نامحدود در حدود منابع، انتخاب دستی و failover کنترل‌شده. چند tunnel همزمان و policy routing پیچیده در صورت نبود پوشش تست، خارج از دامنه 1.0 و بدون نمایش وعده در UI.

### ۳.۲. ابزار و dependency policy

از آخرین patch پایدار Go که با نسخه‌های پایدار هسته‌ها و TUI سازگار است استفاده کن. `go.mod` و toolchain، `go.sum`، version lock موتور و در صورت لزوم `go mod vendor` را نگه دار؛ نسخه واقعی را از https://go.dev/dl/ و upstream release تایید کن. ساخت release از شاخه testing/master وابستگی و `@latest` ممنوع. کتابخانه پیشنهادی: Bubble Tea + Bubbles + Lip Gloss از Charm، go-tui برای wizard، `golang.org/x/sys`، `x/term`، `slog`، کتابخانه CLI سبک مثل Cobra فقط در صورت توجیه، YAML parser امن با schema، standard library برای HTTP/JSON/context، ذخیره config اتمیک و versioned. SQLite فقط اگر نیاز واقعی اندازه‌گیری شد؛ ترجیح JSON versioned و فایل جداگانه secret. از cgo در controller پرهیز کن؛ موتورهای C خارجی نیازهای جدا دارند. وابستگی‌های سنگین فقط پس از تحلیل `go list -deps`، مجوز، CVE و اندازه. ابزار compiler go-tui زمان build و نه runtime لازم است.

## ۴. پروتکل‌ها و قابلیت‌های اتصال

این ماتریس **هدف و معیار پذیرش** است، نه گزارش سازگاری آزموده‌شده. برای هر ترکیب، capability detection در runtime و `docs/compatibility.md` الزامی است. اگر موتور یا transport در نسخه pin‌شده موجود نیست، صریحاً `Unsupported configuration` با دلیل؛ Agent حق ندارد به شکل ساکت protocol/transport/security را downgrade کند.

| پروتکل یا خانواده | موتور پیشنهادی | Proxy | Tunnel | ورودی |
|---|---|---|---|---|
| VLESS | sing-box/Xray | بله | بله | `vless://`، SUB، config |
| VMess | sing-box/Xray | بله | بله | `vmess://`، JSON/Base64، SUB |
| Trojan | sing-box/Xray | بله | بله | `trojan://` |
| Shadowsocks و SS2022 | sing-box/Xray در صورت پشتیبانی دقیق | بله | بله | `ss://` (SIP002 و قالب legacy مجاز) |
| Hysteria2 | sing-box | بله | بله | `hy2://` / `hysteria2://` |
| TUIC | sing-box | بله | بله | `tuic://` با نسخه سازگار |
| AnyTLS | sing-box | بله | بله | share URI در صورت تعریف معتبر، config |
| SOCKS4/4a/5 | sing-box یا adapter معتبر | بله | TCP متناسب با قابلیت موتور | URI یا host:port، credentials |
| HTTP/HTTPS CONNECT | sing-box یا adapter معتبر | بله | TCP متناسب با قابلیت موتور | URI یا host:port، credentials |
| WireGuard | WireGuard kernel/userspace یا sing-box endpoint | مشروط به userspace egress آزموده‌شده | بله | `.conf` / config ساخت‌یافته |
| OpenVPN 2.x | OpenVPN رسمی + management محلی | خیر (حالت پایه) | بله | `.ovpn`، CA، cert/key، auth |
| Cisco AnyConnect SSL VPN | OpenConnect upstream | خیر (حالت پایه) | بله | URL، authgroup، user، certificate و MFA تعاملی |

- هدف اولیه SSH SOCKS forwarding و IKEv2/IPsec، GlobalProtect، Juniper/Pulse/Fortinet/F5 را تنها پس از تایید مالک دامنه توسعه بده؛ نباید به عنوان قابلیت قطعی 1.0 در UI یا README تبلیغ شوند. OpenConnect از چند خانواده SSL VPN پشتیبانی می‌کند اما Cisco AnyConnect در این سند الزام است. OpenConnect با Cisco Secure Client رسمی یکسان نیست؛ همه SSO/hostscan/posture/enterprise policies تضمین نمی‌شوند. هیچ MFA، certificate validation یا policy سازمانی دور زده نشود. اگر browser-only SAML/SSO لازم است و محیط headless آن را پشتیبانی نمی‌کند، پیام انگلیسی شفاف و مسیر مجاز سازمان را نمایش بده.
- VLESS/VMess/Trojan: TCP، WebSocket، HTTP/2 یا HTTPUpgrade، gRPC، TLS و REALITY و XTLS flow را تنها در ترکیب‌های معتبر نسخه core پشتیبانی کن؛ XHTTP/SplitHTTP و transports خاص در Xray در صورت وجود و تست دقیق. حفظ SNI/ALPN/host/path/serviceName/security/flow/fingerprint/public key/short ID و پارامترهای unknown در import؛ هیچ auto-insecure.
- TCP/UDP/DNS قابلیت مستقل هستند: HTTP CONNECT و SOCKS4 معمولاً TCP هستند؛ UDP و IPv6 تنها وقتی موتور و مسیر از آن‌ها پشتیبانی و تست کنند. در Tunnel روی پروفایل فقط-TCP، UDP نامعتبر را leak یا silently direct نکن؛ خطای capability و policy مشخص بده.
- OpenVPN: UDP/TCP، TLS با CA و بررسی هویت سرور، auth-user-pass با روش امن، cert+key و static challenge در محدوده پشتیبانی رسمی؛ import فایل و relative certها با sandbox؛ management channel با socket/loopback امن، بدون password در argv. از import و اجرای script/plugin/directive دلخواه (`up/down`, `script-security`, `plugin`, `management`, مسیرهای ناامن و ...) خودداری و موارد لازم را با allowlist قابل ممیزی تولید کن. کاربر باید از تنظیمات ناسازگار مطلع شود.
- WireGuard: private/public/preshared key، peer، endpoint، AllowedIPs، DNS، MTU، persistent keepalive، چند peer در یک profile، IPv6 و route selection؛ تنظیمات shell مانند PostUp/PostDown ورودی غیرقابل اعتمادند و خودکار اجرا نشوند.
- Cisco/OpenConnect: استاندارد auth prompt و MFA، cert validation و cookie/token به صورت secret؛ routing/DNS با adapter معتبر و script کنترل‌شده upstream/audited. در محیط غیرتعاملی اگر MFA لازم است، خطا بده نه prompt بی‌پایان.
- از capability registry شامل `(protocol, mode, os, arch, transport, coreVersion, authMethod, udp, ipv6, installRequired)` استفاده کن. UI هنگام انتخاب profile فقط گزینه‌های معتبر را فعال کند و دلیل سایر گزینه‌ها را نشان دهد.

## ۵. Subscription، import و مدیریت پروفایل

### ۵.۱. فرمت‌ها و چرخه عمر

- Wizard `Add Subscription`: URL HTTPS، نام، گروه، interval (پیش‌فرض 24h با jitter)، manual refresh، روش اتصال برای fetch (explicit direct/current proxy)، timeout و انتخاب format auto/manual. `sub` پروتکل VPN نیست؛ لیستی از تنظیمات اتصال است.
- فرمت الزامی: لیست خطوط URI خام، Base64 استاندارد و URL-safe (با یا بدون padding)، لینک‌های VLESS/VMess/Trojan/SS/HY2/TUIC، Clash/Mihomo YAML شامل proxies و groups در محدوده schema پشتیبانی‌شده، sing-box JSON و Xray JSON در قالب import امن/پروفایل مدیریت‌شده، local file و clipboard در صورت وجود. اگر JSON/YAML کامل دارای rule/provider پیشرفته غیرقابل تبدیل است، نگه داشتن profile core-native بررسی‌شده یا اعلام unsupported؛ تبدیل lossless را تضمین نکن. OpenVPN `.ovpn` و WireGuard `.conf` از import فایل نیز پشتیبانی شوند. `subscription-userinfo` و expiry/quota در صورت ارائه و قابل parse بودن نمایش داده شوند؛ نبود آن به معنای صفر نیست.
- Decode با ترتیب محدود و deterministic؛ محدودیت پیشنهادی 5 MB پاسخ فشرده/بازشده قابل تنظیم با سقف سخت، حداکثر 10k رکورد، عمق JSON/YAML و تعداد alias محدود، زمان CPU/memory محدود. تست zip/decompression bomb، YAML alias bomb، invalid UTF-8 و base64 خراب. URL redirect حداکثر 3، scheme validation، TLS verify، بدون credentials در redirect به origin متفاوت؛ مقصد loopback/link-local/metadata/private شبکه به صورت پیش‌فرض مسدود و فقط برای subscription خصوصی متعلق به کاربر با تایید صریح و policy جدا؛ کنترل DNS rebind و مقصد نهایی. FTP/file URL از شبکه ممنوع. هیچ ارسال خودکار URL به converter بیرونی، آنلاین یا telemetry.
- هر پروفایل دارای `ID` پایدار، `SourceID`، label، protocol، server/port، transport، secret reference، routing mode، `core preference`، created/updated، capabilities و validation state. dedup بر اساس fingerprint امن config نرمال‌شده بدون نمایش secret؛ یک endpoint ممکن است با auth/transport متفاوت دو پروفایل باشد. UUID یا رمز عبور را برای dedup عمومی hash ساده نکن.
- refresh با ETag/Last-Modified در صورت وجود، timeout/retry محدود و exponential backoff+jitter، اعتبارسنجی پیش از commit؛ dry-run diff شامل added/updated/removed/invalid؛ اگر fetch/parse شکست خورد snapshot سالم قبلی دست نخورده بماند. حذف node فعال به شکل ناگهانی disconnect نکند؛ mark stale و اخطار، تا انتخاب یا reconnect صریح نگه دار. favorite/manual override با refresh پاک نشود. تغییر URL یا token نیاز به تایید و ذخیره امن.
- Add/Edit/Delete/Clone/Favorite/Search/Sort/Filter/Groups/Tags، تست latency انتخابی با concurrency محدود (پیش‌فرض 4)، timeout، cancel، نتیجه TCP/TLS/HTTP به طور جداگانه. انتخاب fastest فقط با داده واقعی و criteria روشن (latency، failures، freshness)؛ random/fake ممنوع. Failover به profile دیگر فقط opt-in در همان گروه با cooldown و جلوگیری از flapping؛ هرگز silently direct یا به profile ناشناخته نرو.
- backup/export/import نسخه‌دار؛ default خروجی redacted، export secret فقط با تایید واضح و رمزگذاری؛ clipboard secret اختیاری، نه در log یا screenshot. CLI import `--stdin` و `--file` برای محیط headless؛ وارد کردن secret در command history توصیه نشود. در صورت نبود clipboard پیام مناسب.

## ۶. حالت‌های اجرا و ایمنی شبکه

### ۶.۱. Proxy Mode

پیش‌فرض بدون تغییر routing یا DNS سیستم و بدون admin/root. HTTP CONNECT و SOCKS5 محلی؛ پیش‌فرض `127.0.0.1:10808` و `127.0.0.1:10809` به صورت جدا/قابل تغییر و اعتبارسنجی collision، یا mixed port اختیاری؛ loopback IPv6 نیز فقط صریح. `socks5h`/remote DNS در صورت پشتیبانی client؛ فرق resolution محلی و راه‌دور را در help توضیح بده. پورت public یا `0.0.0.0` به صورت پیش‌فرض ممنوع. دسترسی LAN در صورت نیاز کاربر فقط opt-in، احراز هویت، firewall و هشدار؛ هیچ open proxy عمومی.

- `Local Proxy` پیش‌فرض. `System Proxy` فقط اختیاری و با snapshot تنظیمات قبلی، verify و rollback؛ Windows WinINET و WinHTTP scope مجزا، macOS network service، Linux desktop GNOME/KDE فقط در صورت وجود backend. Linux server بدون GUI از env/CLI استفاده می‌کند. System proxy به معنی پوشش تمام برنامه‌ها/UDP نیست؛ label دقیق.
- CLI `tunvexa exec -- <command>` با env فقط همان child process (`HTTP_PROXY`, `HTTPS_PROXY`, `ALL_PROXY`, `NO_PROXY` در حد سازگاری برنامه) و بدون shell evaluation، حفظ env پیشین طبق policy. `tunvexa proxy env --shell bash|zsh|fish|powershell` خروجی امن quote شده و بدون تغییر دائمی shell؛ عدم تغییر `.zshrc`/`.bashrc`، فایل apt، npm/composer/git global بدون درخواست صریح. برای APT روی VPS دستورالعمل استفاده process-scoped و محدودیت انتقال env هنگام sudo در docs؛ هیچ تغییر دائمی apt برای کاربر پیش‌فرض نباشد. TLS verification package manager خاموش نشود.
- Kill switch سراسری در Proxy Mode قابل تضمین نیست؛ UI فقط `Proxy connected — apps must use proxy` نمایش دهد. اجرای process با proxy env نیز تضمین جلوگیری از direct traffic نیست.

### ۶.۲. Tunnel Mode

- پیش‌نیاز: installed service/helper، permission، device/driver، route/firewall/DNS backend و health؛ با preflight شناسایی کن. در Portable، گزینه Tunnel موجود است اما به wizard نصب هدایت می‌شود: `Tunnel Mode requires installation of the network service. Install now? [Install] [Use Proxy Mode] [Cancel]`.
- full tunnel و split tunnel بر اساس CIDR/route policy معتبر، exclude endpoint خود VPN و شبکه‌های مدیریتی مجاز؛ DNS policy و IPv4/IPv6 صریح. per-app split tunneling تنها در صورت API و تست واقعی OS (در غیر این صورت نشان نده). IPv6 اگر پشتیبانی نمی‌شود مسدود یا mode غیرمحافظت‌شده فقط با اطلاع/انتخاب صریح؛ نشت DNS/IPv6 پیش‌فرض قابل قبول نیست. UDP support و MTU/MSS با موتور و شبکه تست شود. تداخل subnet/TUN/routing table و container/bridge کشف شود.
- kill switch در Tunnel: `Off` / `Block on drop` / `Always-on` فقط backendهای معتبر. پیش‌فرض امن بدون قفل کردن ناخواسته VPS؛ در desktop block-on-drop با توضیح، در remote ابتدا preflight و rollback با حفظ مسیر مدیریت. اگر قابلیت verify نمی‌شود `Unavailable`، نه `Protected`. قوانین اختصاصی tag/handle، بدون پاک کردن کل firewall یا global reset. با route/DNS read-back و probes کنترل‌شده، وضعیت واقعی را بسنج. probe از endpoint تعریف‌شده کاربر و تست سرور تحت کنترل؛ IP check عمومی اختیاری، بدون telemetry پنهان.
- lifecycle: validate -> plan -> snapshot owner state -> start engine -> apply routes/DNS/firewall به ترتیب امن متناسب OS -> verify data plane و management reachability -> commit transaction -> monitor -> restore state on disconnect/failure. تغییرات platform transactional/idempotent، journal اتمیک با owner/generation/lease؛ rollback فقط موارد متعلق به Tunvexa، نه پاک کردن تغییرات همزمان سایر نرم‌افزارها. اگر conflict، stop و گزارش دقیق. engine crash، kill -9، service restart، reboot و تغییر network interface را تست کن.

### ۶.۳. الزام ویژه VPS و SSH — release blocker

- قبل از تغییر default route، مسیر فعلی SSH management، gateway، interfaces، DNS resolver، route tables و firewall را کشف کن؛ از SSH_CONNECTION یا اطلاعات session فقط پس از اعتبارسنجی، یا CIDR مدیریت صریح کاربر. SSH فعلی و امکان reconnect از شبکه مدیریت باید در policy حفظ شوند؛ اگر تشخیص مطمئن نیست Tunnel remote را اعمال نکن و Proxy Mode پیشنهاد بده. هیچ bypass عمومی ناخواسته برای ترافیک ایجاد نشود.
- `tunvexa connect <id> --mode tunnel --dry-run` plan واضح شامل route، DNS، firewall و مدیریت؛ confirmation برای عملیات حساس. روی SSH، watchdog مستقل از TUI/فرزند engine، rollback خودکار در بازه پیش‌فرض 60 ثانیه اگر health و تایید امن نرسد (قابل تنظیم). تست failover/قطع SSH با console خارج از باند در VM. مسیر rollback باید پس از قطع session همچنان قابل اجرا باشد. `tunvexa recover` از journal تاییدشده فقط rollback متعلق به خود برنامه، با اختیار لازم. در نبود پیش‌نیاز، هرگز تغییر ناقص اعمال نشود.
- سازگاری با systemd، OpenRC و اجرای foreground بدون init؛ Linux headless بدون X11/Wayland/DBus desktop. systemd user service برای Proxy و system service کم‌اختیار برای Tunnel. بدون container privileged اجباری. VPS فاقد `/dev/net/tun` یا capability لازم -> توضیح روش مجاز فعال‌سازی توسط مدیر/ارائه‌دهنده، نه تلاش برای دور زدن سیاست میزبان. `tunvexa doctor --json` این وضعیت را گزارش کند.
- در VPS، Proxy Mode گزینه اول برای عملیات موردی مانند به‌روزرسانی و دریافت بسته‌ها باشد؛ Tunnel برای نیاز واقعی whole-host. برای سرویس‌های apt، git، curl، Composer، npm و Docker مستند کن کدام process env را رعایت می‌کند و daemon ممکن است تنظیمات مجزای تاییدشده بخواهد. هیچ تضمینی درباره دسترسی شبکه خاص یا availability سرور بیرونی نده.

## ۷. لایه سیستم‌عامل‌ها

| OS | backend برنامه | حداقل هدف اولیه (باید تست شود) |
|---|---|---|
| Linux | `/dev/net/tun` و kernel WireGuard یا userspace، netlink، nftables/iptables سازگار، systemd-resolved/NetworkManager/resolvconf و resolver fallback با ownership؛ systemd/OpenRC | Ubuntu 22.04/24.04/26.04، Debian stable و قبلی، Fedora stable، RHEL-compatible 9/10، Arch rolling، openSUSE، Alpine musl؛ amd64/arm64 |
| Windows | Wintun یا driver معتبر موردنیاز core/OpenVPN، Windows Service Control Manager، WFP یا API firewall معتبر، IP Helper/DNS و user proxy APIs، UAC | Windows 11 و Windows Server نسخه‌های تحت پشتیبانی، x64/ARM64؛ Windows 10 فقط در صورت تعیین نسخه پشتیبانی‌شده و اثبات آزمون |
| macOS | utun/backend core با privilege و launchd، route/DNS/PF adapter محدود و امن؛ در صورت استفاده از Network Extension امضا/entitlement لازم | macOS نسخه‌های تحت پشتیبانی Intel و Apple Silicon، build جدا؛ حداقل نسخه دقیق از آزمون و upstream تعیین شود |

- Linux all distributions: باینری static controller با `CGO_ENABLED=0` در صورت امکان، portable tar.gz، شناخت `ID` و `ID_LIKE` از os-release؛ معماری `uname -m` با normalize؛ adapter قابلیت‌محور نه hardcode توزیع. Debian/Ubuntu `.deb`، Fedora/RHEL/openSUSE `.rpm` (مجموعه وابستگی مناسب هر خانواده)، Alpine `.apk`، Arch `pkg.tar.zst` و AppImage به علاوه tar.gz. AppImage برای اجرای portable UI/proxy است؛ TUN نصب helper جداگانه با تایید و admin لازم دارد؛ FUSE نبود -> archive یا `--appimage-extract` در صورت پشتیبانی. AppImage و packaging ARM64 با native build/test و ابزار معتبر بررسی شود. همه توزیع‌ها را «تضمین‌شده» معرفی نکن؛ Tested / Compatible by design / Unsupported با دلیل.
- Windows: DLL Wintun امضاشده upstream صحیح arch و مجوز توزیع آن؛ هیچ driver unsigned، Secure Boot bypass یا دانلود arbitrary DLL. OpenVPN ممکن است driver متفاوت (مثلاً ovpn-dco یا TAP/Wintun متناسب با نسخه) بخواهد. امضای installer/exe، driver provenance و Windows ARM64 native test الزامی؛ availability OpenConnect/OpenVPN/driver ARM64 را اثبات کن. اگر معتبر نیست block release ترکیب الزامی و گزارش، نه استفاده پنهان از emulation. UAC فقط برای install/network تغییر واقعی.
- macOS: Go CLI/TUI cross compile ممکن است، ولی نصب privileged helper، signing/notarization و موتورهای native نیاز به runner و ابزار واقعی دارند. در صورت انتخاب NEPacketTunnelProvider، entitlement و بسته/امضای درست از Apple لازم است؛ راه utun/helper نیز باید بر اساس OS و backend واقعی تست شود. برای مستقیم توزیع کردن `.pkg`/binaries از Developer ID و notarization در صورت لزوم استفاده کن. Gatekeeper/SIP را خاموش نکن. در نبود credential امضا نسخه را رسمی و امضاشده معرفی نکن؛ شرط انتشار را به مالک گزارش بده.
- `docs/compatibility.md` شامل OS version، arch، engine، feature، tested date، روش تست، PASS/FAIL/NOT RUN، limitation و link evidence. صرف cross compile یا QEMU user-mode دلیل پشتیبانی kernel networking نیست.

## ۸. طراحی TUI حرفه‌ای — انگلیسی، واکنش‌گرا و سبک

### ۸.۱. دو کتابخانه اجباری و رفع تداخل

- **Bubble Tea** مالک TUI اصلی: dashboard، profile/subscription list، live metrics، logs، mode switch، modal، search و routing settings. معماری Elm: model/update/view با messageهای typed، context cancellation، async I/O فقط در commands/service؛ هیچ اتصال شبکه/blocking در render. از Lip Gloss برای token styling و Bubbles برای input/list/table/spinner/viewport استفاده کن.
- **go-tui** مالک wizard واقعی `Setup & Install` و `Doctor & Recovery` و فرم‌های پیچیده، با `.gsx` template، layout واکنش‌گرا و keymap. ابزار `tui generate` مربوط به نسخه pin‌شده در build/CI؛ فایل‌های generated قابل diff، lint و test باشند. به دلیل pre-1.0 بودن، پشت `internal/ui/wizard` adapter محدود شود. از ساخت API خیالی یا `go-tui` به صورت dependency بلااستفاده پرهیز کن.
- مالک ترمینال در هر لحظه دقیقاً یکی است. Dispatcher در main menu، Bubble Tea Program را با پیام navigation خاتمه دهد، حالت term را restore و go-tui App را اجرا کند؛ پس از Close/restore، Bubble Tea با state service مشترک دوباره بالا بیاید. این طراحی الزام «هر دو» را واقعی می‌کند. تا وقتی offscreen renderer/event bridge در نسخه انتخاب‌شده اثبات نشده، دو loop موازی یا renderer درون هم نساز. در Windows/Linux/macOS/SSH resize، Ctrl+C، failure و خروج wizard تست شود. CLI غیرتعاملی هیچ TUI loop اجرا نکند.

### ۸.۲. هویت و design tokens

نام `TUNVEXA`، شعار `Connect. Route. Protect.`؛ لوگوی اصلی در `assets/logo.svg` (mark هندسی T/V)، نسخه PNG، preview مفهومی در `assets/tui-preview.png`. این فایل‌ها طرح اولیه طراحی‌اند، نه screenshot برنامه اجراشده. از نام upstream در لوگو استفاده نکن. لوگوی ترمینال با text/ASCII کوتاه یا Unicode monogram اختیاری؛ بنر بزرگ ASCII نباید فضا را هدر بدهد.

| Token | رنگ پیشنهادی | نقش |
|---|---|---|
| Background | `#0B1425` | midnight، dark theme |
| Surface | `#121F33` | panels |
| Border | `#2D4058` | separator |
| Primary | `#24DCC2` | mint / selection |
| Accent | `#818CF8` | indigo / chart |
| Text | `#F1F5F9` | main content |
| Muted | `#94A3B8` | secondary content |
| Success | `#34D399` | Connected |
| Warning | `#FBBF24` | degraded / permission |
| Error | `#FB7185` | failure |

Themeهای Midnight (default)، Light و Terminal Native، 24-bit / 256-color / 16-color / mono، `NO_COLOR` و `TERM=dumb`. رنگ به تنهایی معنای status ندهد: متن/icon نیز لازم است. ایموجی پیش‌فرض فقط محدود و در صورت تشخیص عرض صحیح؛ flag/emoji/wide glyph در ترمینال VPS ممکن است خراب شود، `--ascii` و `--no-color` الزامی. keyboard navigation first؛ موس optional؛ no Nerd Font dependency. terminal escape injection در label/log/subscription را sanitize کن. طول رشته بر اساس display width نه byte count.

### ۸.۳. منو و flow

```
 TUNVEXA / Universal VPN & Proxy Client                v1.0.0
 -----------------------------------------------------------------
 > 1  Dashboard         | CONNECTED      Proxy Mode
   2  Profiles          | Profile: Demo Europe / VLESS
   3  Subscriptions     | Engine: sing-box     RTT: 54 ms
   4  Connection Mode   | Down: 4.8 MB/s    Up: 0.6 MB/s
   5  Routing & DNS     | [ traffic sparklines ]
   6  Security          | SOCKS 127.0.0.1:10808
   7  Diagnostics       | HTTP  127.0.0.1:10809
   8  Logs              | Status: local proxy only
   9  Setup & Install   | [Disconnect] [Switch Profile]
  10  Engines & Updates | [Copy proxy env] [View Details]
  11  Settings          |
  12  Help & About      | Last event: Connection verified
 -----------------------------------------------------------------
  Tab Navigate | Enter Select | / Search | ? Help | q Quit
```

تمام اعداد بالا sample طراحی و نه telemetry واقعی‌اند. در برنامه مقدار unknown با `—` نمایش داده شود. Dashboard: mode/status، uptime، profile/core، latency و روش اندازه‌گیری، traffic rate/total واقعی، local endpoints، route/DNS/IPv6/kill-switch status بر اساس read-back، آخرین error. نمایش IP خروجی فقط با probe opt-in. فهرست‌ها paginated/virtualized در حد نیاز، search و filter، favorite؛ وضعیت refresh، progress bar، cancellation و retry قابل فهم. Settings شامل theme، ASCII، startup، proxy ports، log level، opt-in reconnect، health checks، subscription schedule، secure storage و backup.

First-run: detect terminal/platform -> `Welcome` -> انتخاب `Run Portable (Proxy)` یا `Install Tunvexa (Tunnel + Proxy)` -> import اولین profile/subscription -> validation -> `Connect` -> نتیجه و روش استفاده. هیچ ثبت‌نام/حساب آنلاین لازم نیست. در setup summary قبل از تغییر سیستم، actionها، privilege، حجم دانلود، license و rollback نمایش داده شود. در صورت نیاز dependency مفقود، با `Install required engine` و `Import offline package` به مسیر قابل عمل هدایت کن.

- کلیدها: arrows/j/k، Tab/Shift+Tab، Enter، Esc، `c` connect/disconnect با context روشن، `m` mode، `i` import، `r` refresh، `/` search، `?` help، `q` quit، Ctrl+C cancel/exit امن. shortcut collision در text input ممنوع. تغییر mode در session فعال confirmation و transaction. destructive actions تایید با خلاصه.
- layout در `>=100x28` دو ستون، `80x24` compact و stack، زیر `60x16` view حداقلی یا message به CLI؛ resize بدون panic و clipping، status line و shortcut ثابت. mouse off در ترمینال محدود. idle render فقط هنگام change، metrics 1 Hz و spinner محدود 8–12 fps، کاهش animation از تنظیمات. `--json` بدون ANSI و بدون mixed stdout/stderr. TUI log در فایل/safe stream، نه stdout مستقیم.
- error UX: دلیل، اقدام، context بدون secret؛ مثال `Connection failed: TLS certificate could not be verified. Check the server certificate or CA.`، `Tunnel Mode requires installation.`، `This profile does not support UDP.`، `Network change rolled back.`

## ۹. CLI، headless و اسکریپت‌پذیری

`--help` و completions Bash/Zsh/Fish/PowerShell؛ اجرای `tunvexa` با TTY -> TUI، بدون TTY -> help/error غیرتعاملی. `--json` schema version، stable exit code، stdout داده و stderr diagnostic؛ هیچ prompt در `--non-interactive`. اگر نیاز به MFA/confirmation است کد مشخص، نه hang. Secret در argv ممنوع؛ `--stdin`/file descriptor/secret file یا keyring. دستورها حداقل:

```text
 tunvexa                        # Interactive TUI
 tunvexa version [--json]
 tunvexa doctor [--json] [--check-network]
 tunvexa install [--user|--system] [--dry-run]
 tunvexa uninstall [--purge] [--dry-run]
 tunvexa service status|start|stop|restart|enable|disable
 tunvexa run --profile <id> --mode proxy  # foreground / portable
 tunvexa profiles list|show|add|edit|delete|import|export|test
 tunvexa profiles import --file <path>
 tunvexa profiles import --stdin
 tunvexa subs list|add|refresh|remove|show
 tunvexa subs add --stdin
 tunvexa connect <profile-id> --mode proxy|tunnel [--dry-run]
 tunvexa disconnect
 tunvexa reconnect
 tunvexa status [--json] [--watch]
 tunvexa proxy env --shell bash|zsh|fish|powershell
 tunvexa exec -- <command> [args...]
 tunvexa routing show|validate
 tunvexa security status
 tunvexa logs [--follow] [--redacted]
 tunvexa engines list|install|verify|update|remove
 tunvexa engines install --from <verified-offline-bundle>
 tunvexa update check|apply [--from <verified-package>]
 tunvexa config backup|restore|validate
 tunvexa recover [--dry-run]
 tunvexa completion bash|zsh|fish|powershell
```

نام subcommandها contract پیشنهادی؛ alias `sub`/`subscribers` در صورت نیاز و بدون شکستن قرارداد. `status` و `doctor` باید بدون root اطلاعات غیرحساس را ارائه کنند. CLI exit codes مستند: 0 success، 2 invalid input، 3 missing dependency، 4 permission/auth required، 5 connection failure، 6 timeout، 7 policy/rollback blocked، 8 unsupported capability. خطاها typed و stable JSON envelope: `schema_version`, `ok`, `data`, `error.code`, `error.message`, `warnings`. Secrets و URL token در هیچ خروجی default نباشند. watch stream NDJSON مستند.

## ۱۰. نصب، Portable، update و توزیع کم‌حجم

- بسته پایه single-OS/single-arch دارای controller، primary core یا build اثبات‌شده، license/notices، config sample، verifier و فایل لازم نصب. Portable Proxy بدون sudo، runtime download اجباری، Go runtime، Python یا package manager برای قابلیت پایه؛ از پوشه قابل نوشتن امن اجرا شود. برای engineهای تکمیلی registry نسخه‌دار و verified offline asset؛ قابلیت تمام پروتکل‌های اعلام‌شده باید با bundleهای موجود و مستند قابل نصب باشد، حتی اگر در یک فایل نباشند. کاربران VPS با ارتباط محدود باید بتوانند فایل‌ها را در کامپیوتر دیگر تهیه و منتقل کنند؛ mode offline نباید تماس شبکه غیرضروری بزند.
- Installed mode: wizard از منو install plan نشان دهد؛ Linux user `$XDG_DATA_HOME` و `$HOME/.local/bin` یا system paths با بسته مناسب، Windows `%LOCALAPPDATA%` یا Program Files/ProgramData، macOS user dir یا مسیرهای مجاز package/LaunchDaemon. مجوز فایل executable و secret، symlink/path traversal، signature و owner بررسی شوند. service opt-in autostart؛ install، repair، upgrade و uninstall idempotent، transactional؛ پیش‌فرض uninstall پروفایل‌های کاربر را حفظ کند، `--purge` با تایید حذف کند. هیچ تغییر startup، DNS، PATH global یا firewall خارج از محدوده بدون اطلاع کاربر. برای uninstall در اتصال فعال اول disconnect/restore امن.
- storage: XDG_CONFIG_HOME/XDG_DATA_HOME/XDG_STATE_HOME و runtime dir در Linux؛ Library/Application Support در macOS؛ LocalAppData/ProgramData در Windows. portable workspace با `--portable --data-dir` explicit، بدون پوشه world-writable، secrets file mode 0600/ACL محدود، temp safe. config schema migration با backup و rollback. فایل config و credential جدا. سرویس با least privilege، ownership مشخص و state مشترک قابل کنترل توسط کاربران مجاز.
- engine manifest شامل name، version، upstream URL، os/arch، SHA256، signature/attestation، license، size، compatible config schema و capability. checksum دریافت‌شده از همان کانال به‌تنهایی authenticity نیست؛ از امضا/attestation قابل بررسی و manifest امضاشده و کلید public pin شده استفاده کن. عدم تطابق -> fail closed. اجرای فایل دانلودی قبل از validation ممنوع؛ unzip امن، جلوگیری از zip slip/symlink و archive bombs، atomic staging و rollback. هیچ `curl | sudo sh` از URL تغییرپذیر و هیچ disable TLS. مستند README دستور کوتاه دانلود نسخه pin‌شده و verify پیش از اجرای installer داشته باشد؛ fallback manual/offline کامل و بدون وابستگی به GitHub در لحظه اجرا.
- App update: `check` دستی و اعلان دوره‌ای opt-in؛ `apply` با تایید و حفظ config/secret، verification، package-manager-installed -> هدایت به package manager؛ portable atomic replacement، Windows بعد از exit/helper امن، service restart فقط با transaction و health verification. هیچ نصب silent driver یا update اجباری؛ قابلیت rollback آخرین نسخه سالم در صورت امکان. برای امنیت core updates هم pipeline upstream stable + PR + regression و manifest جدید، نه دانلود latest غیرقابل بازتولید.
- معیار اندازه: ثبت byteهای raw controller، primary engine، مجموع نصب پایه، package و peak temporary unpack؛ CI روی هر platform/arch reject بالاتر از 50,000,000 bytes برای بسته اصلی یا footprint الزامی پایه. هدف 30,000,000. افزونه optional (Xray/OpenVPN/OpenConnect/Mihomo/ruleset) asset جدا با اندازه و مجموع نصب کامل در Release notes. اگر `all-in-one offline` شامل همه موتورهای مورد نیاز بالاتر از 50 MB است، به عنوان چند asset جدا یا بسته اضافی فقط با توضیح و تایید مالک؛ نه ادعای «همه چیز زیر سقف». استفاده از `-trimpath`, `-ldflags='-s -w'`، `-buildvcs` با provenance مناسب، build tags رسمی فقط برای قابلیت‌های غیرالزامی، حذف assets unused؛ UPX پیش‌فرض ممنوع به دلیل false-positive/signing و runtime overhead. بررسی کاهش اندازه نباید پروتکل، TLS یا test را حذف کند.

## ۱۱. امنیت، حریم خصوصی و عملیات قابل اعتماد

- Threat model در `docs/security-model.md`: untrusted subscriptions/profiles، hostile local user، supply chain، malicious archives، privileged helper، route/DNS corruption، process injection، secrets at rest، logs، remote SSH lockout، downgrade، replay و crash recovery. استفاده فقط برای شبکه‌ها و حساب‌های مجاز؛ هیچ اعتبارنامه hardcoded یا server عمومی پیش‌فرض.
- Password/UUID/private key/cookie/token/share URI حساس هستند. OS keychain/credential manager در صورت وجود؛ Linux headless fallback encrypted vault با passphrase و KDF استاندارد ممیزی‌شده (Argon2id + AEAD از lib معتبر)، یا service credential file محدود و تایید صریح برای automation (ریسک plaintext-at-rest مستند). کلید کنار ciphertext به شکل بی‌معنی ذخیره نشود. `systemd credentials` در صورت پشتیبانی؛ secret value نه در argv، env عمومی، process list، URL logs، crash dump، telemetry، Git، config examples یا CI artifacts. zeroization best effort، محدودیت Go GC را صادقانه مستند کن.
- مسیرهای cert و key local باید owner/read permission و symlink validation داشته باشند. TLS hostname/cert verification default on؛ insecure/skip-cert-verify واردشده -> هشدار و reject به صورت پیش‌فرض، امکان تایید سیاستی محدود و فقط با اطلاع از ریسک؛ no fallback silent. برای پروتکل‌های فاقد encryption وضعیت واقعی، نه `Secure` عمومی.
- Helper privileged command surface کوچک و strongly typed: `Plan`, `Apply`, `Rollback`, `Status`, `InstallDriver` با validated args و fixed executables؛ request auth+ownership، authorization per operation، version negotiation، path allowlist، file descriptor safety، audit. از `exec.CommandContext` با args جدا، absolute path pin شده و env allowlist استفاده کن؛ shell concatenation، PATH hijack، IPC عمومی و arbitrary root script ممنوع. process supervisor از PID reuse با identity و start-time/handle جلوگیری کند؛ process group/job object و cancellation صحیح؛ هیچ killall به نام generic.
- Audit log rotation با size/time limit، redaction قبل از persistence و نمایش؛ logهای موتور نیز sanitize/redact. Diagnostic bundle preview و تایید قبل از export؛ در حالت default بدون profile secret/IP حساس مگر opt-in. هیچ analytics، tracking، geolocation API یا external connectivity ping پیش‌فرض پنهان. Network checks واقعی اما مقصد مشخص و قابل انتخاب؛ benchmark test فقط endpoint تحت کنترل و با timeout/rate limit.
- Dependency pinning، `govulncheck`، OSV scan برای Go و third-party engine manifest، static analysis، secret scan، SBOM SPDX/CycloneDX، license audit، fuzz parser، signed checksums و artifact attestation. Vulnerability critical/high قابل exploit بدون mitigation رسمی -> release block. `SECURITY.md` شامل گزارش خصوصی، disclosure و support policy. لاگ CI از secret یا test creds واقعی پاک باشد.
- kill switch و DNS leak protection باید قابل آزمون و read-back باشند؛ IPv4/IPv6، قطع engine، suspend/resume، reconnect، endpoint change، DNS bootstrap، split route و firewall conflict. اگر validation ممکن نیست، وضعیت `Unknown`/`Degraded` و rollback policy؛ false green ممنوع.

## ۱۲. ساختار ریپازیتوری پیشنهادی

```text
Tunvexa/
  AGENTS.md
  README.md
  README.fa.md
  LICENSE
  THIRD_PARTY_NOTICES.md
  SECURITY.md
  CONTRIBUTING.md
  CODE_OF_CONDUCT.md
  CHANGELOG.md
  VERSION
  go.mod
  go.sum
  .gitignore
  .gitattributes
  .editorconfig
  .golangci.yml
  .goreleaser.yaml
  Makefile
  cmd/tunvexa/main.go
  cmd/tunvexa-helper/           # only if needed
  internal/
    app/                        # application use cases, dependency injection
    domain/                     # Profile, Subscription, Session, Capability
    cli/
    ui/
      dashboard/ profiles/ subscriptions/ connection/ settings/
      theme/ components/ wizard/ dispatcher/
    config/ secrets/ storage/ logging/
    profiles/importers/
    subscriptions/fetch/ subscriptions/parse/ subscriptions/refresh/
    engines/
      registry/ supervisor/ singbox/ xray/ wireguard/ openvpn/ openconnect/
      mihomo/                   # only when selected for exact import support
    network/
      plan/ routes/ dns/ firewall/ proxy/ tun/ recovery/
      platform/linux/ platform/windows/ platform/darwin/
    ipc/ daemon/ service/ install/ update/ telemetry/ doctor/
  assets/
    logo.svg
    logo.png
    tui-preview.svg
    tui-preview.png
  packaging/
    linux/deb/ rpm/ apk/ arch/ appimage/ systemd/ openrc/
    windows/                   # signed installer / service manifest
    macos/                     # launchd / pkg / signing
  scripts/                     # cross-build, install, verify, test, release
  docs/
    research.md provenance.md architecture.md adr/ compatibility.md
    security-model.md licenses.md protocol-matrix.md cli.md ui-design.md
    installation.md server.md subscriptions.md troubleshooting.md
    release-process.md test-plan.md release-evidence.md size-report.md
  tests/
    fixtures/                  # synthetic dummy credentials only
    integration/ e2e/ golden/ networklab/ packaging/
  .github/
    workflows/ci.yml
    workflows/release.yml
    workflows/upstream-updates.yml
    workflows/security.yml
    dependabot.yml
    ISSUE_TEMPLATE/ PULL_REQUEST_TEMPLATE.md
```

نام و فایل‌های واقعی بر اساس ساختار استاندارد Go ساده و قابل نگهداری باشند؛ مسیرهای فوق conceptual هستند، نه الزام ایجاد پوشه خالی. Interfaceها در consumer تعریف شوند. هیچ فایل خالی placeholder. OS-specific code با build tags و suffix `_linux.go`, `_windows.go`, `_darwin.go`؛ domain و UI بدون وابستگی مستقیم syscall. test double و fixture فقط در تست؛ production connector واقعی.

### ۱۲.۱. قرارداد داخلی نمونه (مفهومی، Agent باید با API واقعی پیاده کند)

```go
// Interface sketch, not an implementation.
type Engine interface {
    ID() string
    Probe(ctx context.Context) (Capabilities, error)
    Validate(ctx context.Context, profile Profile, mode Mode) error
    Start(ctx context.Context, spec SessionSpec) (SessionHandle, error)
    Health(ctx context.Context, handle SessionHandle) (Health, error)
    Stop(ctx context.Context, handle SessionHandle) error
}

type NetworkController interface {
    Plan(ctx context.Context, spec NetworkSpec) (NetworkPlan, error)
    Apply(ctx context.Context, plan NetworkPlan) (Transaction, error)
    Verify(ctx context.Context, tx Transaction) error
    Rollback(ctx context.Context, tx Transaction) error
}
```

اسامی type پیشنهادی‌اند؛ actual types/schema و error contracts در تست‌ها و docs. تغییر network state صرفاً از transaction service مجاز است. Config schema migrations و IPC compatibility در upgrade بین patchها تست شوند.

## ۱۳. Git، GitHub Actions و Release رسمی

- Git: `main` protected، feature branches کوتاه، PR و required status checks، Conventional Commits، CODEOWNERS در صورت تیم، no force-push/no secret، tag `v1.0.0` و SemVer بعدی. `VERSION` و CHANGELOG با release-please یا معادل قابل بازتولید؛ release اول دقیقاً 1.0.0، نه 0.x، نه pre-release.
- هر push روی main -> CI و build کامل artifactها، PR نیز lint/unit/compile/security/required tests. فقط main محافظت‌شده با VERSION جدید/merge release PR و تمام gates سبز -> ساخت خودکار tag و Release پایدار بدون دخالت روزمره کاربر. doc-only یا push تکراری همان نسخه نباید Release قبلی را overwrite کند. `workflow_dispatch` برای retry از commit تاییدشده، concurrency group و idempotency، بررسی tag/asset existence و hash؛ هیچ mutable stable tag. برای v1.0.0، release job فقط اگر evidence کامل و approvals لازم (مثلاً credentials/signing) فراهم باشد. ایجاد tag پیش از صحت artifactها یا publish partial ممنوع؛ staging artifacts، validate، سپس draft release داخلی و publish atomic تا جای ممکن. در failure cleanup draft و عدم mark latest؛ tag را بدون اطلاع بازنویسی نکن.
- `ci.yml`: setup Go/toolchain pinned، dependency verify، `gofmt`/`go vet`/lint، generated GSX check، `go test ./...`، `go test -race` روی runnerهای سازگار، fuzz smoke، coverage، cross compile controller 6 target، unit/integration. تست `govulncheck` و license/secret checks. Actions شخص ثالث با commit SHA کامل pin؛ PR fork بدون secrets، `pull_request_target` untrusted code ممنوع. permission پیش‌فرض `contents: read`، release job فقط `contents: write` و `id-token`/attestations حد نیاز. signing secrets فقط protected environment، نه در log یا artifact. خودکار وابستگی‌ها با Dependabot/Renovate PR و تست؛ auto-merge فقط با policy و gates.
- `upstream-updates.yml`: زمان‌بندی روزانه (و manual)، stable releases sing-box/Xray/OpenVPN/OpenConnect/WireGuard و سایر engineهای supported را از upstream معتبر بررسی کند؛ نسخه‌های nightly/testing/alpha/beta حذف؛ metadata و hash/signature تایید، size و license change و CVE بررسی، PR lockfile و manifest + integration evidence. بدون commit به main خارج از branch protection و بدون انتشار خودکار نسخه ناآزموده. patch امنیتی اولویت بالا و در صورت failure issue/alert.
- `release.yml`: GoReleaser/nFPM یا equivalent برای archive و deb/rpm/apk؛ ابزار native جدا برای Arch package/AppImage و Windows installer (MSI/EXE با toolchain معتبر)، macOS pkg (sign/notarize). از GoReleaser نسخه و امکانات دقیق pinned استفاده کن؛ nFPM را تولیدکننده AppImage فرض نکن. signing بعد از assemble و قبل از checksum نهایی. SHA256SUMS + signed manifest + provenance/attestation + SBOM + license sources و Release notes شامل matrix و حجم. assetها دقیقاً بر اساس source tag و commit build شوند. Release `latest` فقط پس از همه تست‌های الزامی.

| OS/Arch | خروجی‌های مورد انتظار |
|---|---|
| Linux amd64 و arm64 | `tunvexa_1.0.0_linux_<arch>.tar.gz`, `.deb`, `.rpm`, `.apk`, `pkg.tar.zst`, `.AppImage` با نام درست هر فرمت/معماری |
| Windows amd64 و arm64 | ZIP portable، installer MSI یا EXE signed، core/driver معتبر arch |
| macOS amd64 و arm64 | tar.gz portable، `.pkg` signed/notarized؛ universal optional فقط در صورت رعایت حجم و آزمون |
| هر platform | optional engine bundles با version/arch، `SHA256SUMS`, signed manifest, SBOM, notices, provenance و source مطابق license |

نام نهایی package مطابق conventions dpkg (`amd64`,`arm64`)، rpm (`x86_64`,`aarch64`) و Apple (`darwin`/`arm64`)، نه نام ناسازگار با package manager. matrix build ≠ matrix native runtime. Runner hosted دارای permission برای real kernel networking ممکن است محدود باشد؛ از VM جدا/runner self-hosted ephemeral تحت کنترل مالک برای موارد واقعی استفاده کن. macOS Intel/ARM64 و Windows ARM64 native test، driver و signing credentials نیازمند منابع واقعی هستند. اگر در دسترس نیستند `NOT RUN`/blocked؛ انتشار رسمی ادعایی جایگزین تست نیست. AppImage/FUSE روی headless و fallback archive تست شود. Artifacts هر main build internal CI هستند، نه public Releases اضافی.

## ۱۴. طرح تست و معیارهای پذیرش 1.0.0

تست شبکه روی lab تحت مالکیت/مجوز با سرورهای synthetic، بدون reliance بر VPN عمومی یا credential واقعی. fixtureهای مشخص از v2rayN-compatible، sing-box، Clash، WireGuard، OpenVPN و ocserv؛ هر import/protocol معتبر را end-to-end با server تحت کنترل validate کن. سطح پوشش هدف domain/security parser حداقل 80% statement coverage و critical branches واقعی؛ درصد به تنهایی کافی نیست. fuzz، race، failure injection، golden render، real VM/network tests.

| Gate | سناریوهای الزامی |
|---|---|
| G0 Research | upstream tags/commit، license/provenance، compatibility و ADR، build spike هر دو TUI و اندازه controller/core |
| G1 Import | URI معتبر و خراب، Base64/YAML/JSON، duplicates، subscription refresh/rollback/etag/expired/token redaction، parser limits/SSRF/escape injection |
| G2 Data plane | TCP/UDP در حد capability، IPv4/IPv6، remote DNS، auth/TLS failure، صحیح بودن پروفایل و transfer از server lab؛ برای هر پروتکل ماتریس آزمون |
| G3 Proxy | portable بدون privilege و بدون تغییر global، local SOCKS/HTTP، collision، `exec`، env و restore system proxy، no open proxy |
| G4 Tunnel | install requirement، UAC/root helper، actual route و DNS، split، kill switch، leak test، reconnect، crash/reboot restore، default owner، SSH-safe rollback و حفظ management |
| G5 Corporate | OpenVPN TCP/UDP+cert/auth و OpenConnect AnyConnect به ocserv و در صورت مجوز gateway نماینده، MFA prompt/cancel، invalid cert و config غیرمجاز؛ محدودیت SSO مشخص |
| G6 UX | 60x16/80x24/100x28/120x32، resize، theme/no-color/ascii، SSH/Windows Terminal/macOS/Linux، keyboard-only، switch بین دو renderer، خطا/permission prompt، هیچ button نمایشی |
| G7 Install/upgrade | portable، تمام package formats و native arch، install/reinstall/uninstall/repair، no-init، offline bundle و signature tamper، version migration، rollback و حفظ secrets |
| G8 Security | race/fuzz/vuln/secret scan، permission/IPC fuzz، malicious profile/config و archive، path/symlink، redaction، least privilege، no unauthorized network traffic |
| G9 Release | هر ۶ OS/Arch و بسته‌های لازم، native real networking evidence، signing، manifest/SBOM/notices، size gate، reproducibility، auto Release from main، idempotent retry |

- Performance baseline روی VM Linux با 2 vCPU/1 GB و desktop نمونه: هدف startup TUI کمتر از 500 ms (cold start روی محیط مرجع، بدون دانلود) و پاسخ UI به input کمتر از 100 ms p95، idle CPU controller کمتر از 1% یک هسته، RSS controller در حالت idle زیر 40 MB و active stack هدف 100 MB در workload مستند؛ این‌ها اهداف قابل اندازه‌گیری نه تضمین روی هر دستگاه. latency/throughput core جدا گزارش شود، مقایسه با همان upstream core بدون UI؛ هدف overhead throughput کمتر از 10% در lab و بدون packet corruption. عدم دستیابی -> profile و توضیح/بهینه‌سازی قبل از انتشار، هیچ مقدار ساختگی. test long-running حداقل 24h در lab با reconnect/network change و RSS trend. bounded goroutines/file descriptors/logs، no leak after repeated 100 connect/disconnect.
- برای هر platform/protocol capability، نتیجه `PASS`، `FAIL` یا `NOT RUN` و دلیل، OS/kernel/core version/commit، test command و link evidence بدون secret. TUN native واقعی و Windows ARM64/macOS signing هیچ‌وقت با صرف cross-build PASS نشوند. معیارهای الزامی fail یا not run -> release block یا تصمیم صریح مالک درباره تغییر دامنه با README/manifest صادقانه؛ Agent به تنهایی دامنه را کم نکند. هیچ انتشار پایدار ناقص و هیچ نمایش status جعلی.

## ۱۵. ترتیب اجرای Agent و Definition of Done

هدف از milestoneها مدیریت کار داخلی است؛ نسخه عمومی alpha/beta تولید نشود. Agent مرحله بعد را بعد از تکمیل و تست مرحله قبلی شروع کند؛ در صورت blocker گزارش دقیق/گزینه‌های عملی و ادامه وظایف مستقل، نه حدس زدن.

1. **Discovery/ADR:** ریپازیتوری فعلی، مالکیت، git status و toolchain را بررسی کن. تحقیق منابع و license، نام تجاری، انتخاب stable version، compatibility/build spike، go-tui + Bubble Tea terminal handoff و raw size؛ ADR برای core/IPC/network/security. خروجی `docs/research.md` و matrix اولیه با شواهد.
2. **Foundation:** scaffold Go، domain/application/CLI، secure storage/config migration، logs، test scaffolding و CI؛ UI skeleton فقط به عنوان internal build، هیچ placeholder قابل انتشار. Unit/fuzz.
3. **Primary Proxy & Subscriptions:** core اول واقعی، importers، refresh/validation، manager state، local HTTP/SOCKS، direct verification و profile testing؛ offline primary bundle، headless CLI و exec. Integration با server lab.
4. **TUI/UX:** dashboard و تمام منوها، theme/accessibility، go-tui wizard واقعی و terminal ownership، installation/setup، live telemetry؛ golden PTY tests و usability checklist.
5. **Tunnel/Platform:** helper/daemon/IPC، Linux/Windows/macOS adapters، route/DNS/firewall/driver safety، rollback و VPS SSH safe؛ واقعی در VM. سپس WireGuard، OpenVPN، OpenConnect، Xray و compatibility Clash در حد ماتریس. هیچ protocol mock در release.
6. **Hardening/Packaging:** signed/verifiable engine bundles، portable/install/repair/uninstall/update/offline، size/profiling، sbom/license، cross-compile و native testing، release automation و docs. تست 24h و failure injection.
7. **Release:** تکمیل تمام gates، تکمیل `docs/release-evidence.md` با نتایج واقعی، `CHANGELOG.md` و `VERSION=1.0.0`، CI main build، publish فقط بعد از موفقیت. README نصب یک‌خطی امن/نسخه‌دار در کنار روش verify/manual/offline، Quick Start برای desktop و VPS، screenshot واقعی بعد از ساخت، پشتیبانی صادقانه و troubleshooting.

**Definition of Done:** همه الزامات P0 فوق پیاده و آزموده، هر منوی قابل مشاهده عملیات واقعی، اتصال و restore واقعی در ماتریس مصوب، Subscription قابل استفاده، هر دو TUI runtime واقعی، انگلیسی کامل، نصب/portable/offline، بدون credential leak یا تغییر سیستم ناخواسته، سقف اندازه، همه assetهای ۶ target و family packages، license/attribution/SBOM و release خودکار مطمئن. CI سبز و test evidence بررسی‌شده. `NOT RUN` یا dependency missing را پنهان نکن. انتشار رسمی بدون منابع واقعی امضای macOS/Windows، driver یا runner، مسدود و به مالک اطلاع داده شود.

### قالب گزارش پس از هر مرحله

- چه چیزی پیاده شد (فایل‌ها، رفتار قابل مشاهده و commit)، چه چیزی تست شد (command، OS/Arch، نتیجه واقعی)، چه چیزی هنوز NOT RUN/FAIL است و دلیل.
- حجم raw/package/installed base بر حسب bytes و MB، RAM/CPU واقعی، dependency versions و مجوز، تغییرات شبکه و روش rollback.
- تصمیم‌های گرفته‌شده، ریسک‌ها و blockers نیازمند مالک (credentials، gateway آزمایشی، platform runner، تغییر دامنه/بودجه حجم/مجوز). بدون ادعای انجام کار خارج از دسترسی.

## ۱۶. منابع رسمی برای Agent

- https://go.dev/doc/ و https://go.dev/dl/ — Go، toolchain و cross build
- https://github.com/grindlemire/go-tui و https://go-tui.dev/ — GSX و lifecycle
- https://github.com/charmbracelet/bubbletea ، https://github.com/charmbracelet/bubbles ، https://github.com/charmbracelet/lipgloss — TUI
- https://github.com/SagerNet/sing-box و https://sing-box.sagernet.org/ — core و configuration
- https://github.com/XTLS/Xray-core و https://xtls.github.io/ — compatibility و config
- https://github.com/2dust/v2rayN ، https://github.com/JohanChane/clashtui ، https://github.com/Harry-kp/vortix ، https://github.com/v2rayA/v2rayA — نمونه‌های معماری و UX
- https://openvpn.net/community-resources/reference-manual-for-openvpn-2-6/ و https://github.com/OpenVPN/openvpn — OpenVPN (manual نسخه دقیق انتخاب‌شده را تایید کن)
- https://www.infradead.org/openconnect/ و https://gitlab.com/openconnect/openconnect — AnyConnect-compatible client و supported platforms
- https://www.wireguard.com/ ، https://git.zx2c4.com/wireguard-go/ و https://www.wintun.net/ — WireGuard/Wintun، upstream signed DLLs و مجوز
- https://developer.apple.com/documentation/networkextension/nepackettunnelprovider و https://developer.apple.com/documentation/technotes/tn3134-network-extension-provider-deployment — macOS entitlement/deployment
- https://goreleaser.com/customization/package/nfpm/ و https://goreleaser.com/ — packaging/release
- https://docs.github.com/actions و https://docs.github.com/en/actions/security-for-github-actions — Actions/security/attestation (مسیر فعلی را تایید کن)
- https://go.dev/security/vuln/ — vulnerability management

## ۱۷. تصمیم‌های پیشنهادی نیازمند تایید مالک پیش از انتشار

نام Tunvexa و رنگ‌بندی، مجوز GPL-3.0-or-later، یک session فعال، sing-box موتور اول و engineهای تکمیلی جدا، سقف 50 MB برای بسته/footprint پایه و عدم فرض اینکه همه موتورهای native در یک فایل جا می‌شوند، حداقل نسخه OS بر اساس ماتریس آزمون، OpenConnect AnyConnect (نه توزیع Cisco proprietary)، عدم تضمین Proxy Mode برای VPNهای tunnel-only، امضا و حساب Developer ID/Windows signing، و منابع lab/runner. این سند با این پیش‌فرض‌ها قابل شروع است؛ فقط هنگام رسیدن به تصمیم غیرقابل بازگشت یا release، مالک باید آن‌ها را صریحاً تایید کند.

**دستور نهایی Agent:** از مرحله Discovery آغاز کن و پس از شواهد واقعی مراحل را تکمیل کن؛ هرگز به دلیل داشتن شماره نسخه 1.0.0 آن را آماده Production معرفی نکن. کیفیت و امنیت مقدم بر سرعت انتشار است.

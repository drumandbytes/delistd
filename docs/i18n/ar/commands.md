<!-- description: كل أمر وخيار ومفتاح config.yaml في Delistd: إرسال طلبات الإزالة، ومراقبة صندوق الوارد، وتشغيل واجهة الويب المحلية. -->

# الأوامر والتهيئة

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## الأوامر

يقبل كل أمر، عدا `profile` و`add-broker` و`list-brokers`، الخيار العام `--profile <id>`؛ احذفه عند وجود ملف شخصي واحد، ويصبح مطلوبًا بمجرد وجود عدة ملفات ([multi-profile.md](multi-profile.md)). والخياران `--config <path>` و`--brokers <path>` عامّان أيضًا.

| الأمر | ماذا يفعل |
|---|---|
| `delistd` / `delistd serve [-p 8080] [--listen 127.0.0.1] [--allowed-hosts host1,host2]` | واجهة الويب (وهو ما يشغّله النقر المزدوج على الملف التنفيذي). الخياران `--listen` و`--allowed-hosts` (ومعهما `DELISTD_ALLOWED_HOSTS`؛ وتسمح `*` بأي مضيف) للحاويات وشبكات LAN ([docker.md](docker.md))؛ ولا تحتوي الواجهة على تسجيل دخول، لذا أبقِها على loopback في غير ذلك ([security.md](security.md)) |
| `init` | إعداد تفاعلي للتهيئة |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | إرسال طلبات الإزالة؛ ويستعرض `--manual` القائمة لترسل كل واحد بنفسك |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | توليد الرسائل، إلى stdout أو ملف `.eml` واحد لكل وسيط |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | تسجيل طلب أُرسل يدويًا |
| `monitor [--days 7] [--watch] [--reclassify]` | فحص صندوق الوارد بحثًا عن الردود؛ ويعيد `--reclassify` تشغيل المصنِّف على كل رد محفوظ؛ ويواصل `--watch` العمل مع وصول البريد. تنتهي مهلة الاتصالات بعد 30 ثانية، والأوامر بعد 60 ثانية، والفحص الواحد بعد 5 دقائق. وتُحفَظ الردود الواردة من مرسِل لم يضمنه أحد لكنها تُعلَّم ([broker-replies.md](broker-replies.md)) |
| `status [--limit 20]` / `pipeline` | السجل والإحصاءات؛ والوسطاء الذين يحتاجون إلى متابعة |
| `confirm [--url u \| --broker id \| --pending] [--dry-run] [--validate-domain=false]` | فتح روابط التأكيد التي أرسلها الوسطاء بالبريد. يجب أن يكون الرابط `https` وعلى نطاق الوسيط نفسه، وكذلك كل قفزة إعادة توجيه (10 على الأكثر)، ولا تُحتسب الصفحة التي تُبلغ عن فشل. يتخطى `--pending` الوسطاء الذين تجاوزوا مرحلة التأكيد |
| `fill [--url u \| --broker id \| --pending] [--submit] [--headless=false] [--wait] [--screenshots dir]` | تعبئة نماذج إلغاء الاشتراك في Chrome من ملفك الشخصي؛ ولا يرسل إلا مع `--submit`، ويتوقف `--wait` عند CAPTCHA (يتطلب `--headless=false`). القاعدة نفسها بشأن `https` ونطاق الوسيط؛ ويتخطى `--pending` الوسطاء الذين تجاوزوا مرحلة تعبئة النموذج. يربط `DELISTD_CHROME_URL=http://host:9222` بمتصفح Chrome موجود ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | تقرير أدلة لشكوى إلى DPA أو noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | صياغة شكوى واحدة بموجب المادة 77 من GDPR لكل مسؤول عن المعالجة تجاوز موعده النهائي (أو للمسمّين)، بلغة السلطة (24 لغة؛ ويفرض `--lang en` الإنجليزية). ملفات نصية بصلاحيات 0600؛ لسلطات GDPR/UK GDPR فقط |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | قائمة الوسطاء التي سيستخدمها `send` (`--brokers` و`options.broker_file` و`options.broker_list`)، باستثناء من يعالجون بلدانًا أخرى غير بلد ملفك الشخصي فقط |
| `add-broker` | إضافة وسيط من عندك |
| `mark-bounced <broker-id>... [--note text]` / `cleanup-bounces [--days 30] [--remove]` | تصحيح السجل عند ارتداد بريد إلكتروني؛ والعثور على العناوين المرتدة ومسحها (ومن دون `--remove` يكتفي بسردها). والارتداد الذي لم يضمنه أي خادم مستقبِل (لا نجاح DMARC/DKIM) يُسرَد على أنه غير موثَّق ولا يُمسح أبدًا |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | فحص حيوية MX والموقع؛ ويمسح `--fix` نطاقات البريد الميتة |
| `validate-brokers [file]` | فحص بنيوي (المعرّفات والأسماء والمناطق وعناوين البريد وURL؛ ورمز خروج غير صفري عند وجود مشكلة)؛ وبلا وسيطة يفحص القائمتين المضمّنتين |
| `update-brokers [--check] [--force] [--url u]` | جلب أحدث قائمة (بشرط؛ ويكتب `~/.delistd/brokers.yaml`). يرفض قائمة غيّر فيها أكثر من 20% من الإدخالات عنوان بريدها الإلكتروني ما لم يُستخدم `--force`؛ ولا يكتب `--check` شيئًا ويخرج بالرمز 1 عند وجود تحديث |
| `auto [--once] [--every 6h]` | دورة دون إشراف: إرسال المستحق لكل ملف شخصي، ثم فحص صناديق الوارد |
| `schedule install\|remove\|status` | جعل launchd أو systemd يشغّل `auto --once` كل 6 ساعات |
| `passphrase set\|clear` | بوابة إضافية لكلمات مرور البريد المخزَّنة ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | ملفات شخصية مسمّاة |
| `oauth login [--client-id ID] [--email ADDRESS]` | تسجيل الدخول إلى Outlook.com برمز جهاز وتخزينه كحساب للإرسال وصندوق الوارد ([outlook.md](outlook.md))؛ ويحتاج إلى إعداد موجود. ويستخدم تطبيق Microsoft المشترك الخاص بـ Delistd ما لم يقرر `--client-id` أو `client_id` في الإعداد أو `DELISTD_OAUTH_CLIENT_ID` غير ذلك |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | خادم MCP محلي عبر stdio (تجريبي)؛ والموافقة على دفعات الوكيل أو سردها ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | للمشرف: كتابة البيانات التي يبني منها الموقع صفحات أدلته |

**رموز الخروج.** الرمز 0 يعني النجاح. يخرج `fill` و`confirm` برمز غير صفري عندما يفشل كل عنصر في التشغيلة (وخليط النتائج يخرج بـ 0). يخرج `update-brokers --check` بالرمز 1 عند وجود تحديث؛ ويخرج `audit-brokers --fail-on-dead` برمز غير صفري عندما يكون وسيط ميتًا؛ ويخرج `validate-brokers` برمز غير صفري عند وجود مشكلة. ورفض `update-brokers` (تغيّر أكثر من 20% من العناوين) خروج بخطأ.

**الحد اليومي.** يتشارك `send` و`auto` وزر "Send all" في واجهة الويب عدًّا واحدًا متدحرجًا لـ 24 ساعة لـ `options.daily_send_limit`. وهو لكل صندوق بريد: تتشاركه الملفات الشخصية التي ترسل عبر مضيف SMTP واسم المستخدم نفسيهما، وتُحتسب رسائل حذف الحسابات أيضًا. ويتخطاه `--ignore-daily-limit` لتشغيلة واحدة.

**قائمة الوسطاء.** هي مضمّنة في الملف التنفيذي. وبالنسبة إلى `send` و`draft` و`mark-sent` و`list-brokers` و`fill` و`confirm` و`monitor` و`export` و`complaint` و`serve` يكون الترتيب: `--brokers <path>`، ثم `options.broker_file`، ثم `options.broker_list: verified` (القائمة الأصغر المستقاة من السجلات، `data/brokers-verified.yaml`)، ثم `~/.delistd/brokers.yaml` (من `update-brokers`)، ثم القائمة الكاملة المضمّنة. ويتجاوز `send --list full|verified` الخيار `options.broker_list` لتشغيل واحد. أما الأوامر الأخرى (`audit-brokers` و`guides`) فتستخدم دائمًا القائمة الكاملة. ويحرّر `add-broker` و`cleanup-bounces` الملف `./data/brokers.yaml` في نسخة المصدر (أو ملف `--brokers`)؛ أما النسخة المثبّتة فتكتب إدخالاتك الخاصة في `~/.delistd/brokers.local.yaml`، وتُدمج فوق أي قائمة قيد الاستخدام (المعرّف نفسه: يغلب إدخالك) ولا يمسّها `update-brokers` أبدًا. ويسجّل `cleanup-bounces --remove` المثبّت (وزر Clear في واجهة الويب) العنوان المرتد فقط، في `~/.delistd/dead-emails.yaml`: أي وسيط يوجد بريده الحالي فيه يُحمَّل مع مسح البريد وملاحظة مؤرخة، ويستمر بقية الإدخال في متابعة تحديثات القائمة؛ وإذا أعطت قائمة لاحقة ذلك الوسيط عنوانًا جديدًا، فيُستخدم الجديد. وكانت الإصدارات الأقدم تنسخ الإدخال الممسوح بالكامل إلى `brokers.local.yaml`؛ ويحوّل تحميل القائمة هذه النسخ غير المعدَّلة إلى إدخالات في `dead-emails.yaml` ويترك أي شيء عدّلته.

**خيارات الاختيار.** يمكن تكرار `--region` و`--category` أو تمرير قيم مفصولة بفواصل في `send` و`draft` و`mark-sent` و`list-brokers` و`audit-brokers` (القيم بمنطق OR داخل الخيار الواحد، وAND بين الخيارات)؛ ويقبل `send` أيضًا `--broker` و`--exclude`. وتعني `--status eligible` (الافتراضي) لم يُرسل قط، أو فشل، أو آخر نجاح قبل 25 يومًا على الأقل.

**الأتمتة.** يشغّل `auto --once` دورة واحدة؛ وبدونه يدور `auto` كل `--every` (الحد الأدنى ساعة) في المقدمة ويرفض البدء ما دامت مهمة نظام التشغيل مثبّتة. ويكتب `schedule install` وكيل launchd (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`، والمخرجات في `auto.log` بجوار الإعداد) أو مؤقّت systemd للمستخدم (`delistd-auto.timer`، والمخرجات في journal) يشغّل `auto --once --config <abs path>` عند 00:07 و06:07 و12:07 و18:07؛ وتُشغَّل الفتحات الفائتة عند الاستيقاظ. وهو كل 6 ساعات، لا يوميًا، لأن `daily_send_limit` نافذة متحركة مدتها 24 ساعة: فتشغيل بعد 24 ساعة بالضبط سيجد الحد ما زال مستنفدًا. وتشترك جميع الأوضاع في `auto.lock` في مجلد الإعداد، فلا تتداخل الدورات أبدًا، وتكتب آخر نتيجة في `auto-state.json` (يعرضها `schedule status`).

وتؤدي بطاقة Settings → Automation في واجهة الويب الأمر نفسه دون طرفية: تثبيت مهمة نظام التشغيل أو إزالتها، وتشغيل المجدول داخل التطبيق (`schedule.enabled`: وما دام `serve` مفتوحًا فإنه يشغّل `auto --once` كعملية فرعية كل 6 ساعات)، أو تشغيل دورة الآن. وهي تشمل كل ملف شخصي. ويرفض "Send all" العمل ما دامت دورة تمسك القفل، وتتخطى المهمة التي أوقفها الحد اليومي واستُؤنفت عند البدء الوسطاء الذين أُرسل إليهم منذ إيقافها.

**المقابلات في واجهة الويب.** `export` هو History → Export evidence؛ و`complaint` هو History → Complaint letters (ملف zip. بقواعد اللغة نفسها)؛ و`mark-bounced` هو رابط "bounced?" بجوار حالة Sent في Brokers؛ و`update-brokers` هو Settings → Broker List (ويعيد أيضًا تحميل قائمة الخادم العامل)؛ و`add-broker` هو Brokers → + Add broker. وتبقى صيانة القائمة المشتركة (`audit-brokers` و`validate-brokers` و`cleanup-bounces` و`guides`) وأتمتة المتصفح (`fill` و`confirm`) في سطر الأوامر فقط. والتعيين الكامل: [ui-cli-parity.md](ui-cli-parity.md).

## التهيئة

يشترك `delistd mcp` مع واجهة الويب في التهيئة وقائمة الوسطاء والملفات الشخصية والسجل؛ ولا تبدأ الدفعات إلا بعد موافقتك عليها ([mcp.md](mcp.md)). وهو تجريبي وخارج عقد الاستقرار ([stability.md](stability.md)).

تُخزَّن تهيئة المستخدم في `~/.delistd/config.yaml` (راجع `config.example.yaml` للمخطط الكامل؛ ويسرد [configuration.md](configuration.md#every-key) كل مفتاح في جدول واحد). الأقسام الرئيسية:

- `profiles`: إدخال واحد لكل شخص: `id` (ثابت، يُخزَّن في السجل، و`default` للذي ينشئه `delistd init`) + الاسم/العنوان/البريد الإلكتروني + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` لالتقاط السجلات المفهرسة تحت هويات قديمة (قابلة للتحرير في `delistd init` / `delistd profile edit` وفي نموذج الملف الشخصي في الويب، واحد في كل سطر). ويمكن لكل إدخال ضبط `mail.email`/`mail.inbox` الخاصين به للإرسال/المراقبة عبر حساب مخصص بدلًا من الكتل المشتركة أدناه؛ راجع [multi-profile.md](multi-profile.md). ويُضبط `passphrase_protected` (في المستوى الأعلى) بواسطة `delistd passphrase set` ويشير إلى أن كلمات مرور البريد محمية بعبارة مرور. و`country` رمز ISO 3166-1 alpha-2 (يقبل `init` ونموذج الويب اسمًا ويخزّنان الرمز). وتُرحَّل تهيئة 1.x (كتلة `profile:` في المستوى الأعلى، وبلد نصي حر، و`email.provider`) عند أول تحميل، ويُحفظ الأصل مع تفريغ كلمات المرور
- `email`: `from` + `smtp` (`host` و`port` و`username` و`password`). يكون TLS مفعّلًا افتراضيًا: المنفذ 465 = TLS ضمني، وأي منفذ آخر = STARTTLS إلزامي؛ ولا يُقبل `use_tls: false` إلا دون اسم مستخدم (مرحِّل محلي). وتتخطى المضيفات المحلية (Proton Mail Bridge) التحقق من الشهادة. و`provider:` اختياري (يُقبل `smtp` فقط). وتوجد الإعدادات المسبقة للإعداد في `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`، أو `custom` لاستخدام نص `custom_template` الخاص بك: قالب Go بالحقول المضمّنة، وسطر أول اختياري `Subject: ...`)، و`rate_limit_ms`، و`daily_send_limit`، و`broker_list` (`full`/`verified`)، و`broker_file` (مسار قائمتك الخاصة)، و`regions`، و`excluded_brokers`، و`excluded_categories` (تخطي كل وسيط في فئة، مثل `requires-id`)، و`send_mode` (`manual` = لا يرسل Delistd أبدًا؛ تُولَّد الرسائل بـ `draft` / `send --manual`، وتُسجَّل بـ `mark-sent`؛ ولا حاجة إلى كتلة `email:`)
- يقبل `email.smtp` / `inbox` أيضًا `auth: oauth2` و`client_id` لـ Outlook.com، ويكتبهما `delistd oauth login` (يُحفظ رمز التحديث مشفّرًا في `password`). راجع [outlook.md](outlook.md)
- `inbox`: إعدادات IMAP (`provider` = معرّف إعداد مسبق يملأ `server`/`port`، أو اضبطهما مباشرة؛ 993 = TLS، والمنافذ الأخرى = STARTTLS)، لـ `monitor`/`pipeline`/فحص صندوق الوارد في واجهة الويب. ويُشترك فيه افتراضيًا بين كل ملف شخصي لا يضبط تجاوز `mail.inbox` الخاص به (راجع [multi-profile.md](multi-profile.md#shared-inbox))؛ ويفحص `monitor` كل صندوق وارد مميّز في تشغيل واحد، بينما يفحص الفحص/إعادة الفحص في واجهة الويب صندوق الملف الشخصي النشط وحده
- `pipeline`: إعدادات أتمتة المتصفح لـ `fill`
- `schedule`: يجعل `enabled: true` الأمر `delistd serve` العامل يشغّل دورة آلية كل 6 ساعات (البديل داخل التطبيق عندما لا تكون مهمة نظام التشغيل من `schedule install` معدّة؛ ويُتجاهل ما دامت معدّة). ويمكن ضبطه أيضًا من بطاقة Settings → Automation في واجهة الويب

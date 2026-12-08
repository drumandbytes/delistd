<!-- description: أرسل وتتبّع طلبات الإزالة لأكثر من شخص من تثبيت Delistd واحد، مع سجل منفصل تمامًا لكل ملف شخصي. -->

# ملفات شخصية متعددة

يمكن لتثبيت واحد إرسال طلبات الإزالة وتتبّعها لأكثر من هوية (زوج أو زوجة، أو أحد أفراد الأسرة) من الإعداد وقائمة الوسطاء وصندوق الوارد نفسها، مع بقاء سجل كل ملف شخصي وحالة مساره ومهام إرساله منفصلة. ومعظم التثبيتات لا تحتاج إلا إلى الملف الشخصي الذي ينشئه `delistd init`؛ وكل ما يلي يهمّ حين تشغّل `delistd profile add`.

لا يحتاج تثبيت بملف شخصي واحد إلى أي تغيير. تنقل `config.Load` كتلة `profile:` القديمة ذات المستوى الأعلى (قبل 0.11) إلى `profiles:` بصيغة `id: default` وتحتفظ بالأصل باسم `config.yaml.1x.bak`. وفي السجل، أُضيف العمود `profile_id TEXT NOT NULL DEFAULT 'default'` إلى `removal_requests` و`broker_responses` و`pending_tasks`، فيملأ كل الصفوف القديمة؛ ويتحقق `TestMigrationBackfillsExistingRowsToDefaultProfile` من ذلك.

## الإعداد

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` هي القائمة المحسومة (ملف `default` فارغ واحد قبل الإعداد)؛ و`PrimaryProfile()` هو إدخال `default`، وإلا فالأول، وهو ما يعدّله `init`.
- `GetProfile(id)` يحسم واحدًا: `id` فارغ مع ملف شخصي واحد هو ذلك الملف، و`id` فارغ مع عدة ملفات خطأ يسرد المعرّفات (ولهذا فإن `--profile` "مطلوب إذا كان ملتبسًا")، و`id` غير فارغ يطابق دون مراعاة حالة الأحرف أو يعطي خطأ.
- `Validate()` يتحقق من كل ملف شخصي (معرّفات فريدة دون مراعاة حالة الأحرف، والاسم والبريد الإلكتروني مطلوبان).

تقع الشيفرة في `internal/config/profiles.go` و`mail.go`.

### حسابات بريد إلكتروني لكل ملف شخصي

افتراضيًا يشترك كل ملف شخصي في كتلتي `email:` (SMTP) و`inbox:` (IMAP) ذواتَي المستوى الأعلى. ويمكن لملف شخصي أن يضبط كتلة `mail:` خاصة به بدلًا من ذلك، فلا تتكدس طلبات كل شخص على عنوان واحد، مما يخفّض حدود الإرسال لكل وسيط ويسهّل نسبة الردود ([#75](https://github.com/drumandbytes/delistd/issues/75)):

```yaml
profiles:
  - id: spouse
    first_name: ...
    mail:
      email:               # replaces the shared email: block for this profile's sends
        from: spouse@example.org
        smtp: { host: smtp.fastmail.com, port: 465, username: spouse@example.org, password: app-password }
      inbox:               # replaces the shared inbox: block for this profile's replies
        enabled: true
        provider: fastmail # a preset id fills server and port, or set them directly
        email: spouse@example.org
        password: app-password
```

كل من الحقلين اختياري: يمكن لملف شخصي أن يرسل من حسابه الخاص ويظل يشترك في صندوق الوارد الافتراضي، أو العكس. أما المزوّدون للإرسال فقط (Amazon SES) فيحصلون على `email` فقط، فتعود ردودهم إلى صندوق الوارد المشترك.

تعيد `EmailForProfile(p)` و`InboxForProfile(p)` الحساب الفعلي (التجاوز، وإلا الكتلة المشتركة)؛ وتمر كل مسارات الإرسال عبر `EmailForProfile`. وتسرد `ConfiguredInboxes()` كل صندوق وارد مفعّل مميّز عبر الملفات الشخصية، مع إزالة التكرار حسب العنوان: يفحص `delistd monitor` كل واحد (بالتزامن فقط مع `--watch`؛ ويقيَّد كل صندوق وارد بمهلة فحص مدتها 5 دقائق)، بينما تغطي عمليات الفحص وإعادة الفحص وإعادة التصنيف في واجهة الويب صندوق وارد الملف الشخصي النشط فقط، لذا شغّل `monitor` لجميعها. ويضبط `delistd profile add|edit` ونماذج الملفات الشخصية في الويب (`partials/mail-account.html` و`mailform.go`) التجاوز بالإعدادات المسبقة نفسها المستخدمة في الإعداد.

## نطاق السجل

تقريبًا كل دالة في `history.Store` تأخذ `profileID` وتصفّي به. وواحدة عامة عمدًا، هي `GetAllBrokerResponses`، لأنها تعمل على صندوق الوارد المشترك الوحيد.

**صندوق الوارد المشترك.** صندوق بريد تشترك فيه عدة ملفات شخصية يحمل ردودها كلها معًا، لذا يُنسب الرد إلى الملف الشخصي الذي راسل ذلك الوسيط فعلًا، لا إلى أي ملف نشط في الجلسة التي تجري الفحص. تجد تبحث `Store.ResolveProfileForReply(brokerID, refs)` أولًا عن صف `removal_requests` الذي يقتبس الرد `Message-ID` الخاص به (`In-Reply-To` ثم `References`، دون حساسية لحالة الأحرف، وتُتجاهل الأقواس الزاوية). ولا تعود إلى `ResolveProfileForBroker` إلا عند عدم تطابق أي منها، وهي أحدث طلب إلى ذلك الوسيط عبر كل الملفات الشخصية (ثم `default`). وتستدعيها `inbox.RecordReply` لكل رسالة قبل تخزين الرد المصنَّف. لذا يحصل ملفان شخصيان راسلا الوسيط نفسه كلٌّ على رده الخاص عندما يقتبس رسالته.

**الحد اليومي المشترك.** حد الإرسال لدى المزوّد يخص الحساب، لذا يُحتسب `options.daily_send_limit` لكل صندوق بريد: تسرد `Config.MailboxProfileIDs` كل ملف شخصي يرسل عبر مضيف SMTP واسم المستخدم نفسيهما (دون حساسية لحالة الأحرف)، ويحتسب `send` رسائل آخر 24 ساعة من جميعها. أما الملف الشخصي الذي له حساب `mail.email` خاص فيحتسب نفسه فقط. وتُحتسب رسائل حذف الحسابات ضمن المجموع نفسه. لذا تتشارك الملفات الشخصية التي تستخدم حسابًا واحدًا حدًّا واحدًا، لا حدًّا لكل منها.

## سطر الأوامر

يمر الخيار العام `--profile <id>` عبر `resolveProfile(cfg)` وينطبق على `send` و`status` و`monitor` و`pipeline` و`fill` و`confirm` و`mark-bounced` و`export` و`draft` و`mark-sent`. وتدير `profile list|add|edit|remove` الإدخالات. وإعادة تشغيل `init` على إعداد موجود تُبقي الملفات الشخصية المضافة بـ `profile add`، وتُبقي إدخال `default` متزامنًا مع الحقول التي أعدت إدخالها للتو.

## واجهة الويب

- الملف الشخصي النشط هو ملف تعريف ارتباط عادي، `delistd_profile`، وليس `SessionStore` الذي لا يوجد إلا لمعالج الإعداد. وتتحقق `Server.activeProfile(r)` منه مقابل الملفات الشخصية المهيّأة وتعود إلى الأول.
- يتحقق `POST /api/profile` (`handleAPISwitchProfile`) من `profile_id`، ويضبط ملف تعريف الارتباط ويعيد التوجيه إلى قيمة `redirect` من الأصل نفسه.
- تحمل بيانات قالب كل صفحة `Profiles` و`ActiveProfile` و`CurrentPath`، فيمكن للتنقل عرض مبدّل الملفات (عنصر `<select>` يُرسَل تلقائيًا، ويظهر فقط مع أكثر من ملف شخصي) دون أن يضطر كل معالج إلى توصيله.
- تحمل مهام الإرسال `ProfileID`، وتكون `JobManager.GetActive(profileID)` و`CreateIfNoActive(total, profileID)` مقيّدتين بالملف الشخصي، فيمكن لملفين شخصيين الإرسال في الوقت نفسه دون تعارض "مهمة نشطة بالفعل".

## إضافة مسار بيانات لكل ملف شخصي

أي دالة جديدة في `history.Store` أو مسار في الويب أو سطر الأوامر يمس بيانات خاصة بالمستخدم تأخذ `profileID` وتصفّي به، مثل الموجودة. وإذا كانت البيانات قادمة من صندوق الوارد المشترك، فاحسم المالك بـ `ResolveProfileForBroker` بدلًا من استخدام الملف الشخصي النشط.

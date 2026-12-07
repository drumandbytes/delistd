<!-- description: Всяка команда, флаг и ключ в config.yaml на Delistd: изпращане на искания за заличаване, наблюдение на входящата поща и работа с локалния уеб интерфейс. -->

# Команди и конфигурация

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Команди

Всяка команда освен `profile`, `add-broker` и `list-brokers` приема глобален `--profile <id>`; пропуснете го при един профил и той е задължителен, щом има няколко ([multi-profile.md](multi-profile.md)). `--config <path>` и `--brokers <path>` също са глобални.

| Команда | Какво прави |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Уеб интерфейсът (това, което стартира двукратното щракване върху изпълнимия файл). `--listen` и `--allowed-hosts` са за контейнери и локални мрежи ([docker.md](docker.md)) |
| `init` | Интерактивна първоначална настройка на конфигурацията |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Изпраща искания за заличаване; `--manual` преминава през списъка, за да изпращате всяко сами |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Генерира имейлите, към stdout или по един `.eml` за брокер |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Записва искане, изпратено на ръка |
| `monitor [--days 7] [--watch] [--reclassify]` | Сканира входящата поща за отговори; `--reclassify` пуска отново класификатора върху всеки запазен отговор |
| `status [--limit 50]` / `pipeline` | История и статистика; кои брокери изискват последващо действие |
| `confirm` / `fill` | Щраква върху връзките за потвърждение от имейли на брокери; попълва форми за отказ с браузър. `DELISTD_CHROME_URL=http://host:9222` се свързва със съществуващ Chrome ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Доклад с доказателства за жалба до орган за защита на данните или noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Изготвя по една жалба по чл. 77 от GDPR за всеки администратор, пропуснал срока (или за посочените), на езика на съответния орган (24 езика; `--lang en` налага английски). Текстови файлове, режим 0600; само органи по GDPR/UK GDPR |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Списъкът с брокери, без онези, които обработват само други държави освен тази на вашия профил |
| `add-broker` | Добавя ваш собствен брокер |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Коригира записа, когато имейл е върнат; намира и изчиства върнати адреси |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Проверка за активност на MX и уебсайт; `--fix` изчиства мъртвите имейл домейни |
| `validate-brokers [file]` | Структурна проверка (id, имена, региони, имейли, URL; ненулев изходен код при проблем); без аргумент проверява и двата вградени списъка |
| `update-brokers [--check]` | Изтегля последния списък (условно; записва `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Автоматичен цикъл без надзор: изпраща каквото е дължимо за всеки профил, после сканира входящите пощи |
| `schedule install\|remove\|status` | Накарайте launchd или systemd да изпълнява `auto --once` на всеки 6 часа |
| `passphrase set\|clear` | Допълнителна защита на съхранените пароли за пощата ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Именувани профили |
| `oauth login [--client-id ID] [--email ADDRESS]` | Вход в Outlook.com с код за устройство и съхраняването му като акаунт за изпращане и входяща поща ([outlook.md](outlook.md)); изисква съществуваща конфигурация. Използва споделеното приложение на Delistd в Microsoft, освен ако `--client-id`, `client_id` в конфигурацията или `DELISTD_OAUTH_CLIENT_ID` не посочват друго |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Локален MCP сървър през stdio (експериментален); одобряване или изброяване на партиди на агента ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | За поддържащите: записва данните, от които уебсайтът изгражда страниците си с ръководства |

**Списък с брокери.** Той е вграден в изпълнимия файл. За `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` и `serve` редът е: `--brokers <path>`, после `options.broker_file`, после `options.broker_list: verified` (по-малкият списък от регистри, `data/brokers-verified.yaml`), после `~/.delistd/brokers.yaml` (от `update-brokers`), после вграденият пълен списък. `send --list full|verified` заменя `options.broker_list` за едно изпълнение. Другите команди (`audit-brokers`, `guides`, `list-brokers`) винаги използват пълния списък. `add-broker` и `cleanup-bounces` редактират `./data/brokers.yaml` в клонинг на изходния код (или файла от `--brokers`); инсталирано копие записва вашите собствени записи в `~/.delistd/brokers.local.yaml`, сливан върху използвания списък (същото id: вашият печели) и никога не се променя от `update-brokers`. Инсталиран `cleanup-bounces --remove` (и Clear в уеб интерфейса) записва само върнатия адрес в `~/.delistd/dead-emails.yaml`: всеки брокер, чийто текущ имейл е в него, се зарежда с изчистен имейл и датирана бележка, а останалата част от записа продължава да следва актуализациите на списъка; ако по-късен списък даде на този брокер нов адрес, използва се новият. По-старите версии копираха целия изчистен запис в `brokers.local.yaml`; зареждането на списъка превръща такива непроменени копия в записи в `dead-emails.yaml` и оставя недокоснато всичко, което сте редактирали.

**Флагове за избор.** `--region` и `--category` се повтарят или приемат запетаи при `send`, `draft`, `mark-sent`, `list-brokers` и `audit-brokers` (стойностите са ИЛИ в рамките на един флаг и И между флаговете); `send` приема и `--broker` и `--exclude`. `--status eligible` (по подразбиране) означава никога неизпратено, неуспешно или последен успех преди поне 25 дни.

**Автоматизация.** `auto --once` изпълнява един цикъл; без него `auto` се върти на всеки `--every` (минимум 1h) на преден план и отказва да стартира, докато е инсталирана задачата на ОС. `schedule install` записва агент на launchd (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, изходът е в `auto.log` до конфигурацията) или systemd потребителски таймер (`delistd-auto.timer`, изходът е в журнала), който изпълнява `auto --once --config <abs path>` в 00:07, 06:07, 12:07 и 18:07; пропуснатите слотове се изпълняват при събуждане. Това е на всеки 6 часа, а не дневно, защото `daily_send_limit` е плъзгащ се 24-часов прозорец: изпълнение точно 24 часа по-късно би намерило лимита още изчерпан. Всички режими споделят `auto.lock` в директорията на конфигурацията, така че циклите никога не се припокриват, и записват последния резултат в `auto-state.json` (показван от `schedule status`).

Картата Settings → Automation на уеб интерфейса прави същото без терминал: инсталира или премахва задачата на ОС, включва вградения планировчик (`schedule.enabled`: докато `serve` е отворен, той изпълнява `auto --once` като дъщерен процес на всеки 6 часа) или изпълнява цикъл веднага. Покрива всеки профил. „Send all" отказва, докато цикъл държи заключването, а задача, спряна от дневния лимит и подновена при стартиране, пропуска брокерите, към които е изпращано, откакто е спряла.

**Еквиваленти в уеб интерфейса.** `export` е History → Export evidence; `complaint` е History → Complaint letters (.zip, същите правила за език); `mark-bounced` е връзката „bounced?" до статус Sent в Brokers; `update-brokers` е Settings → Broker List (презарежда и списъка на работещия сървър); `add-broker` е Brokers → + Add broker. Поддръжката на споделения списък (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) и автоматизацията на браузъра (`fill`, `confirm`) остават само в CLI. Пълното съответствие: [ui-cli-parity.md](ui-cli-parity.md).

## Конфигурация

`delistd mcp` споделя конфигурацията, списъка с брокери, профилите и историята на уеб интерфейса; партидите започват само след вашето одобрение ([mcp.md](mcp.md)). Той е експериментален и извън договора за стабилност ([stability.md](stability.md)).

Потребителската конфигурация се съхранява в `~/.delistd/config.yaml` (вижте `config.example.yaml` за пълната схема). Основни секции:

- `profiles`: един запис за човек: `id` (стабилен, съхранява се в историята, `default` за този, който създава `delistd init`) + име/адрес/имейл + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` за улавяне на записи, индексирани под стари идентичности (редактират се в `delistd init` / `delistd profile edit` и във формата на профила в уеб интерфейса, по един на ред). Всеки запис може да зададе собствени `mail.email`/`mail.inbox`, за да изпраща/наблюдава през отделен акаунт вместо споделените блокове по-долу; вижте [multi-profile.md](multi-profile.md). `passphrase_protected` (най-горно ниво) се задава от `delistd passphrase set` и отбелязва паролите за пощата като защитени с парола-фраза. `country` е код по ISO 3166-1 alpha-2 (`init` и уеб формата приемат име и записват кода). Конфигурация от 1.x (блок `profile:` на най-горно ниво, държава като свободен текст, `email.provider`) се мигрира при първо зареждане и оригиналът се запазва с изчистени пароли
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS е включен по подразбиране: порт 465 = неявен TLS, всеки друг порт = задължителен STARTTLS; `use_tls: false` се приема само без потребителско име (локално реле). Loopback хостове (Proton Mail Bridge) пропускат проверката на сертификата. `provider:` е по избор (приема се само `smtp`). Предварителните настройки са в `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, или `custom`, за да ползвате собствения си текст `custom_template`: Go шаблон с вградените полета, по избор първи ред `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (път до вашия собствен списък), `regions`, `excluded_brokers`, `excluded_categories` (пропуска всеки брокер в категория, напр. `requires-id`), `send_mode` (`manual` = Delistd никога не изпраща; генерирайте с `draft` / `send --manual`, записвайте с `mark-sent`; не е нужен блок `email:`)
- `email.smtp` / `inbox` приемат също `auth: oauth2` и `client_id` за Outlook.com, записвани от `delistd oauth login` (refresh токенът се пази шифрован в `password`). Вижте [outlook.md](outlook.md)
- `inbox`: IMAP настройки (`provider` = id на предварителна настройка, която попълва `server`/`port`, или ги задайте директно; 993 = TLS, други портове = STARTTLS), за `monitor`/`pipeline`/сканирането на входящата поща в уеб интерфейса. По подразбиране се споделя между всеки профил, който няма собствена замяна `mail.inbox` (вижте [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` сканира всяка отделна входяща поща в едно изпълнение, а сканирането/пресканирането в уеб интерфейса само собствената на активния профил
- `pipeline`: настройки за автоматизация на браузъра за `fill`
- `schedule`: `enabled: true` кара работещ `delistd serve` да изпълнява автоматизиран цикъл на всеки 6 часа (вграденият резервен вариант, когато задачата на ОС от `schedule install` не е настроена; игнорира се, докато е настроена). Задава се и от картата Settings → Automation на уеб интерфейса

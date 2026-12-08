<!-- description: 모든 Delistd 명령, 플래그, config.yaml 키: 삭제 요청 전송, 받은편지함 모니터링, 로컬 웹 UI 실행. -->

# 명령어 및 설정

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## 명령어

`profile`, `add-broker`, `list-brokers`를 제외한 모든 명령은 전역 `--profile <id>`를 받습니다. 프로필이 하나면 생략하고, 여러 개가 되면 필수입니다([multi-profile.md](multi-profile.md)). `--config <path>`와 `--brokers <path>`도 전역입니다.

| 명령 | 하는 일 |
|---|---|
| `delistd` / `delistd serve [-p 8080] [--listen 127.0.0.1] [--allowed-hosts host1,host2]` | 웹 UI(바이너리를 더블클릭하면 실행되는 것). `--listen`과 `--allowed-hosts`(`DELISTD_ALLOWED_HOSTS`로도 지정 가능, `*`는 모든 호스트 허용)는 컨테이너와 LAN용입니다([docker.md](docker.md)). UI에는 로그인이 없으므로 그 외에는 루프백으로 두세요([security.md](security.md)) |
| `init` | 대화형 설정 구성 |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | 삭제 요청 전송. `--manual`은 목록을 따라가며 각각 직접 보내게 합니다 |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | 이메일을 표준 출력 또는 브로커당 `.eml` 파일 하나로 생성 |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | 직접 보낸 요청을 기록 |
| `monitor [--days 7] [--watch] [--reclassify]` | 받은편지함에서 답장을 검색합니다. `--reclassify`는 저장된 모든 답장에 분류기를 다시 실행하고, `--watch`는 메일이 도착하는 대로 계속 실행됩니다. 연결은 30초, 명령은 60초, 한 번의 검색은 5분 후 시간 초과됩니다. 아무도 보증하지 않는 발신자의 답장은 저장되지만 표시가 붙습니다([broker-replies.md](broker-replies.md)) |
| `status [--limit 20]` / `pipeline` | 기록과 통계, 후속 조치가 필요한 브로커 |
| `confirm [--url u \| --broker id \| --pending] [--dry-run] [--validate-domain=false]` | 브로커가 이메일로 보낸 확인 링크를 엽니다. 링크는 `https`여야 하고 브로커 자체 도메인에 있어야 하며, 리디렉션의 모든 단계(최대 10회)도 마찬가지입니다. 실패를 알리는 페이지는 집계되지 않습니다. `--pending`은 이미 확인 단계를 지난 브로커를 건너뜁니다 |
| `fill [--url u \| --broker id \| --pending] [--submit] [--headless=false] [--wait] [--screenshots dir]` | 내 프로필로 Chrome에서 옵트아웃 양식을 채웁니다. `--submit`을 줄 때만 제출하며, `--wait`는 CAPTCHA에서 멈춥니다(`--headless=false` 필요). `https`와 브로커 도메인 규칙은 같습니다. `--pending`은 이미 양식 작성 단계를 지난 브로커를 건너뜁니다. `DELISTD_CHROME_URL=http://host:9222`는 이미 실행 중인 Chrome에 연결합니다([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | 개인정보 보호 기관(DPA) 또는 noyb 민원용 증빙 보고서 |
| `complaint [broker-id...] [-o dir] [--lang xx]` | 기한을 넘긴(또는 지정한) 컨트롤러마다 GDPR 제77조 민원 한 통을 해당 기관의 언어로 작성(24개 언어, `--lang en`은 영어 강제). 텍스트 파일, 모드 0600, GDPR/영국 GDPR 기관만 해당 |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | `send`가 사용할 브로커 목록(`--brokers`, `options.broker_file`, `options.broker_list`)에서, 내 프로필의 국가가 아닌 다른 국가만 다루는 브로커를 뺀 것 |
| `add-broker` | 직접 브로커 추가 |
| `mark-bounced <broker-id>... [--note text]` / `cleanup-bounces [--days 30] [--remove]` | 이메일이 반송되었을 때 기록을 바로잡습니다. 반송된 주소를 찾아 지웁니다(`--remove` 없이는 나열만 함). 어떤 수신 서버도 보증하지 않은(DMARC/DKIM 통과 없음) 반송은 미검증으로 나열되며 자동으로 지워지지 않습니다 |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | MX 및 웹사이트 생존 확인. `--fix`는 죽은 이메일 도메인을 정리 |
| `validate-brokers [file]` | 구조 검사(id, 이름, 지역, 이메일, URL. 문제가 있으면 0이 아닌 종료 코드). 인수가 없으면 내장 목록 둘 다 검사 |
| `update-brokers [--check] [--force] [--url u]` | 최신 목록을 가져옵니다(조건부, `~/.delistd/brokers.yaml`에 기록). 항목의 20%를 넘게 이메일 주소가 바뀐 목록은 `--force`가 없으면 거부합니다. `--check`는 아무것도 쓰지 않으며 업데이트가 있으면 1로 종료합니다 |
| `auto [--once] [--every 6h]` | 무인 주기 실행: 모든 프로필에 대해 기한이 된 요청을 전송한 다음 받은편지함 검색 |
| `schedule install\|remove\|status` | launchd 또는 systemd가 6시간마다 `auto --once`를 실행하게 함 |
| `passphrase set\|clear` | 저장된 메일 비밀번호에 대한 추가 보호 장치([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | 이름 있는 프로필 |
| `oauth login [--client-id ID] [--email ADDRESS]` | 기기 코드로 Outlook.com에 로그인하고 발송 및 받은편지함 계정으로 저장([outlook.md](outlook.md)). 기존 설정이 필요함. `--client-id`, 설정의 `client_id`, `DELISTD_OAUTH_CLIENT_ID`로 달리 지정하지 않으면 Delistd의 공용 Microsoft 앱을 사용 |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | stdio 기반 로컬 MCP 서버(실험적). 에이전트 배치 승인 또는 목록 조회([mcp.md](mcp.md)) |
| `guides [-o site/data]` | 관리자용: 웹사이트가 가이드 페이지를 만드는 데 쓰는 데이터를 작성 |

**종료 코드.** 0은 성공입니다. `fill`과 `confirm`은 실행 중 모든 항목이 실패했을 때 0이 아닌 값으로 종료합니다(결과가 섞여 있으면 0). `update-brokers --check`는 업데이트가 있으면 1로, `audit-brokers --fail-on-dead`는 죽은 브로커가 있으면 0이 아닌 값으로, `validate-brokers`는 문제가 있으면 0이 아닌 값으로 종료합니다. 거부된 `update-brokers`(이메일의 20% 초과 변경)는 오류 종료입니다.

**일일 한도.** `send`, `auto`, 웹의 "모두에게 전송"은 `options.daily_send_limit`의 최근 24시간 집계를 함께 씁니다. 한도는 메일함 단위입니다. 같은 SMTP 호스트와 사용자 이름으로 보내는 프로필은 한도를 공유하며, 계정 삭제 이메일도 집계됩니다. `--ignore-daily-limit`은 한 번의 실행에서 이를 건너뜁니다.

**브로커 목록.** 바이너리에 내장되어 있습니다. `send`, `draft`, `mark-sent`, `list-brokers`, `fill`, `confirm`, `monitor`, `export`, `complaint`, `serve`의 우선순위는 `--brokers <path>`, `options.broker_file`, `options.broker_list: verified`(더 작은 레지스트리 출처 목록, `data/brokers-verified.yaml`), `~/.delistd/brokers.yaml`(`update-brokers`로 생성), 내장된 전체 목록 순입니다. `send --list full|verified`는 한 번 실행에 한해 `options.broker_list`를 덮어씁니다. 그 외 명령(`audit-brokers`, `guides`)은 항상 전체 목록을 사용합니다. `add-broker`와 `cleanup-bounces`는 소스 체크아웃에서는 `./data/brokers.yaml`(또는 `--brokers` 파일)을 편집하고, 설치된 사본은 사용자의 항목을 `~/.delistd/brokers.local.yaml`에 기록하며, 이는 사용 중인 목록 위에 병합되고(같은 id면 사용자 항목이 우선) `update-brokers`가 건드리지 않습니다. 설치된 `cleanup-bounces --remove`(그리고 웹 UI의 Clear)는 반송된 주소만 `~/.delistd/dead-emails.yaml`에 기록합니다. 현재 이메일이 거기에 있는 브로커는 이메일이 비워지고 날짜가 적힌 메모와 함께 로드되며, 나머지 항목은 계속 목록 업데이트를 따릅니다. 이후 목록이 해당 브로커에 새 주소를 주면 새 주소가 사용됩니다. 이전 버전은 정리된 항목 전체를 `brokers.local.yaml`에 복사했으며, 목록을 로드할 때 수정되지 않은 이런 사본은 `dead-emails.yaml` 항목으로 바뀌고 직접 편집한 것은 그대로 둡니다.

**선택 플래그.** `--region`과 `--category`는 `send`, `draft`, `mark-sent`, `list-brokers`, `audit-brokers`에서 반복하거나 쉼표로 구분해 지정할 수 있습니다(한 플래그 안의 값은 OR, 플래그 간에는 AND). `send`는 `--broker`와 `--exclude`도 받습니다. `--status eligible`(기본값)은 전송한 적 없음, 실패, 또는 마지막 성공이 25일 이상 전임을 뜻합니다.

**자동화.** `auto --once`는 한 주기를 실행합니다. 없으면 `auto`는 포그라운드에서 `--every`(최소 1h)마다 반복하며, OS 작업이 설치되어 있는 동안에는 시작을 거부합니다. `schedule install`은 00:07, 06:07, 12:07, 18:07에 `auto --once --config <abs path>`를 실행하는 launchd 에이전트(`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, 출력은 설정 옆의 `auto.log`) 또는 systemd 사용자 타이머(`delistd-auto.timer`, 출력은 저널)를 작성합니다. 놓친 시간대는 깨어날 때 실행됩니다. `daily_send_limit`이 롤링 24시간 창이므로 매일이 아니라 6시간마다입니다. 정확히 24시간 뒤에 실행하면 한도가 아직 소진된 상태일 것입니다. 모든 모드는 설정 디렉터리의 `auto.lock`을 공유하므로 주기가 겹치지 않으며, 마지막 결과를 `auto-state.json`에 기록합니다(`schedule status`에 표시됨).

웹 UI의 설정 → 자동화 카드는 터미널 없이 같은 일을 합니다. OS 작업을 설치하거나 제거하고, 앱 내 스케줄러를 켜거나(`schedule.enabled`: `serve`가 열려 있는 동안 6시간마다 자식 프로세스로 `auto --once`를 실행), 지금 한 주기를 실행할 수 있습니다. 모든 프로필을 대상으로 합니다. 주기가 잠금을 잡고 있는 동안에는 "모두에게 전송"이 거부되며, 일일 한도로 멈췄다가 시작 시 재개된 작업은 멈춘 이후에 전송된 브로커를 건너뜁니다.

**웹 UI 대응 기능.** `export`는 기록 → 증빙 내보내기, `complaint`는 기록 → 민원 서한(.zip, 같은 언어 규칙), `mark-bounced`는 브로커 페이지의 전송됨 상태 옆 "반송됨?" 링크, `update-brokers`는 설정 → 브로커 목록(실행 중인 서버의 목록도 다시 로드), `add-broker`는 브로커 → + 브로커 추가에 해당합니다. 공용 목록 관리(`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`)와 브라우저 자동화(`fill`, `confirm`)는 CLI 전용으로 남습니다. 전체 대응표: [ui-cli-parity.md](ui-cli-parity.md).

## 설정

`delistd mcp`는 웹 UI와 설정, 브로커 목록, 프로필, 기록을 공유하며, 배치는 승인한 후에만 시작됩니다([mcp.md](mcp.md)). 실험적이며 안정성 계약 범위 밖입니다([stability.md](stability.md)).

사용자 설정은 `~/.delistd/config.yaml`에 저장됩니다(전체 스키마는 `config.example.yaml` 참고, 모든 키를 한 표로 모은 [configuration.md](configuration.md#every-key)도 있습니다). 주요 섹션:

- `profiles`: 사람마다 하나의 항목. `id`(안정적이며 기록에 저장됨, `delistd init`이 만드는 것은 `default`) + 이름/주소/이메일 + 예전 신원으로 색인된 기록을 찾기 위한 `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones`(`delistd init` / `delistd profile edit` 및 웹 프로필 양식에서 편집 가능, 한 줄에 하나). 각 항목은 아래의 공용 블록 대신 전용 계정으로 전송/모니터링하도록 자체 `mail.email`/`mail.inbox`를 지정할 수 있습니다. [multi-profile.md](multi-profile.md)를 참고하세요. `passphrase_protected`(최상위)는 `delistd passphrase set`이 설정하며 메일 비밀번호가 암호로 보호됨을 표시합니다. `country`는 ISO 3166-1 alpha-2 코드입니다(`init`과 웹 양식은 이름을 받아 코드를 저장). 1.x 설정(최상위 `profile:` 블록, 자유 텍스트 국가, `email.provider`)은 처음 로드할 때 마이그레이션되며 원본은 비밀번호를 지운 채 저장됩니다
- `email`: `from` + `smtp`(`host`, `port`, `username`, `password`). TLS는 기본으로 켜져 있습니다. 465번 포트 = 암묵적 TLS, 그 외 포트 = 필수 STARTTLS이며, `use_tls: false`는 사용자 이름 없이(로컬 릴레이)만 허용됩니다. 루프백 호스트(Proton Mail Bridge)는 인증서 검증을 건너뜁니다. `provider:`는 선택 사항입니다(`smtp`만 허용). 설정 프리셋은 `internal/config/providers.go`에 있습니다
- `options`: `template`(`gdpr`/`ccpa`/`generic`, 또는 `custom`으로 `custom_template` 텍스트를 직접 사용: 내장 필드를 쓰는 Go 템플릿, 선택적 첫 줄 `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list`(`full`/`verified`), `broker_file`(직접 만든 목록 경로), `regions`, `excluded_brokers`, `excluded_categories`(카테고리 전체 제외, 예: `requires-id`), `send_mode`(`manual` = Delistd는 절대 보내지 않음. `draft` / `send --manual`로 생성하고 `mark-sent`로 기록하며 `email:` 블록 불필요)
- `email.smtp` / `inbox`는 Outlook.com용으로 `auth: oauth2`와 `client_id`도 받으며, `delistd oauth login`이 작성합니다(리프레시 토큰은 암호화되어 `password`에 보관). [outlook.md](outlook.md)를 참고하세요
- `inbox`: IMAP 설정(`provider` = `server`/`port`를 채우는 프리셋 id이거나 직접 지정, 993 = TLS, 그 외 포트 = STARTTLS). `monitor`/`pipeline`/웹 UI의 받은편지함 검색에 사용됩니다. 자체 `mail.inbox` 재정의가 없는 모든 프로필이 기본으로 공유하며([multi-profile.md](multi-profile.md#shared-inbox) 참고), `monitor`는 한 번 실행에 서로 다른 모든 받은편지함을 검색하고 웹 UI의 검색/재검색은 활성 프로필 자신의 받은편지함만 검색합니다
- `pipeline`: `fill`을 위한 브라우저 자동화 설정
- `schedule`: `enabled: true`로 하면 실행 중인 `delistd serve`가 6시간마다 자동 주기를 실행합니다(`schedule install`의 OS 작업이 설정되지 않았을 때의 앱 내 대체 수단이며, 설정되어 있는 동안은 무시됨). 웹 UI의 설정 → 자동화 카드에서도 설정할 수 있습니다

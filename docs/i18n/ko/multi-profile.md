<!-- description: 하나의 Delistd 설치본에서 여러 사람의 삭제 요청을 보내고 추적하며, 프로필마다 기록을 완전히 분리합니다. -->

# 여러 프로필

하나의 설치본에서 같은 설정, 브로커 목록, 받은편지함으로 둘 이상의 신원(배우자, 가족)에 대한 삭제 요청을 보내고 추적할 수 있으며, 프로필마다 기록, 파이프라인 상태, 전송 작업은 분리되어 유지됩니다. 대부분의 설치본에는 `delistd init`이 만드는 프로필 하나면 충분하며, 아래 내용은 `delistd profile add`를 실행하게 되면 중요해집니다.

단일 프로필 설치본은 아무것도 바꿀 필요가 없습니다. `config.Load`는 예전(0.11 이전) 최상위 `profile:` 블록을 `id: default`로 `profiles:`에 옮기고 원본을 `config.yaml.1x.bak`으로 보관합니다. 기록에서는 `removal_requests`, `broker_responses`, `pending_tasks`에 `profile_id TEXT NOT NULL DEFAULT 'default'` 열이 추가되어 기존의 모든 행이 채워지며, `TestMigrationBackfillsExistingRowsToDefaultProfile`이 이를 확인합니다.

## 설정

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()`는 확정된 목록입니다(설정 전에는 비어 있는 `default` 하나). `PrimaryProfile()`은 `default` 항목이며 없으면 첫 번째 항목으로, `init`이 편집하는 대상입니다.
- `GetProfile(id)`는 하나를 확정합니다. 프로필이 하나일 때 빈 `id`는 그 프로필이고, 여러 개일 때 빈 `id`는 ID 목록을 보여 주는 오류입니다(`--profile`이 "모호하면 필수"인 이유). 비어 있지 않은 `id`는 대소문자를 구분하지 않고 일치하거나 오류가 됩니다.
- `Validate()`는 모든 프로필을 검사합니다(대소문자 구분 없이 고유한 ID, 필수 이름과 이메일).

코드는 `internal/config/profiles.go`와 `mail.go`에 있습니다.

### 프로필별 이메일 계정

기본적으로 모든 프로필은 최상위 `email:`(SMTP)과 `inbox:`(IMAP) 블록을 공유합니다. 프로필이 자체 `mail:` 블록을 지정하면 각자의 요청이 한 주소에 몰리지 않아 브로커별 전송 한도에 덜 걸리고 답장의 주인을 가리기도 쉬워집니다([#75](https://github.com/drumandbytes/delistd/issues/75)).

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

두 필드는 모두 선택 사항입니다. 프로필이 자체 계정으로 보내면서 기본 받은편지함을 그대로 공유할 수도 있고 그 반대도 가능합니다. 전송 전용 제공업체(Amazon SES)에는 `email`만 지정하며, 그 답장은 공용 받은편지함으로 돌아갑니다.

`EmailForProfile(p)`와 `InboxForProfile(p)`는 실제로 적용되는 계정(재정의가 있으면 그것, 없으면 공용 블록)을 반환하며, 모든 전송 경로는 `EmailForProfile`을 거칩니다. `ConfiguredInboxes()`는 프로필 전체에서 활성화된 서로 다른 받은편지함을 주소로 중복 제거해 나열합니다. `delistd monitor`는 각각을 스캔하고(동시 스캔은 `--watch`일 때만, 각 받은편지함의 스캔에는 5분 제한 시간이 있음), 웹 UI의 스캔, 다시 스캔, 다시 분류는 활성 프로필의 받은편지함만 다루므로 전체에 대해서는 `monitor`를 실행하세요. `delistd profile add|edit`와 웹 프로필 양식(`partials/mail-account.html`, `mailform.go`)은 설정 때와 같은 프리셋으로 재정의를 지정합니다.

## 기록 범위 지정

거의 모든 `history.Store` 메서드는 `profileID`를 받아 그것으로 필터링합니다. `GetAllBrokerResponses` 하나는 공용 받은편지함 하나를 대상으로 하므로 의도적으로 전역입니다.

**공용 받은편지함.** 여러 프로필이 공유하는 메일함에는 모든 프로필의 답장이 함께 들어오므로, 답장은 스캔을 수행하는 세션에서 활성화된 프로필이 아니라 실제로 해당 브로커에 이메일을 보낸 프로필에 귀속됩니다. `Store.ResolveProfileForReply(brokerID, refs)`는 먼저 답장이 인용하는 `Message-ID`를 가진 `removal_requests` 행을 찾습니다(`In-Reply-To`, 그다음 `References`, 대소문자 구분 없음, 꺾쇠괄호 무시). 일치하는 것이 없을 때만 `ResolveProfileForBroker`로 대체하는데, 이는 모든 프로필에 걸쳐 해당 브로커에 보낸 가장 최근 요청입니다(없으면 `default`). `inbox.RecordReply`는 분류된 답장을 저장하기 전에 이메일마다 이를 호출합니다. 따라서 같은 브로커에 쓴 두 프로필은 답장이 각자의 메시지를 인용하면 각자 자기 답장을 받습니다.

**공용 일일 한도.** 제공업체의 발송 한도는 계정에 속하므로 `options.daily_send_limit`은 메일함 단위로 집계됩니다. `Config.MailboxProfileIDs`는 같은 SMTP 호스트와 사용자 이름(대소문자 구분 없음)으로 보내는 모든 프로필을 나열하며, `send`는 그 모두의 최근 24시간 발송을 합산합니다. 자체 `mail.email` 계정을 가진 프로필은 자기 것만 셉니다. 계정 삭제 이메일도 같은 합계에 포함됩니다. 따라서 한 계정을 쓰는 프로필은 각자 하나씩이 아니라 하나의 한도를 공유합니다.

## CLI

전역 `--profile <id>` 플래그는 `resolveProfile(cfg)`를 거치며 `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft`, `mark-sent`에 적용됩니다. `profile list|add|edit|remove`는 항목을 관리합니다. 기존 설정에서 `init`을 다시 실행하면 `profile add`로 추가한 프로필이 유지되고, `default` 항목은 방금 다시 입력한 필드와 동기화된 상태로 유지됩니다.

## 웹 UI

- 활성 프로필은 설정 마법사에만 쓰이는 `SessionStore`가 아니라 일반 쿠키 `delistd_profile`입니다. `Server.activeProfile(r)`은 이를 설정된 프로필과 대조해 검증하고 없으면 첫 번째로 대체합니다.
- `POST /api/profile`(`handleAPISwitchProfile`)은 `profile_id`를 검증하고 쿠키를 설정한 뒤 동일 출처의 `redirect` 값으로 리디렉션합니다.
- 모든 페이지의 템플릿 데이터에는 `Profiles`, `ActiveProfile`, `CurrentPath`가 들어 있어, 핸들러마다 따로 연결하지 않아도 내비게이션이 전환기(자동 제출되는 `<select>`, 프로필이 둘 이상일 때만 표시)를 렌더링할 수 있습니다.
- 전송 작업은 `ProfileID`를 가지며, `JobManager.GetActive(profileID)`와 `CreateIfNoActive(total, profileID)`는 프로필 범위이므로 두 프로필이 "작업이 이미 활성 상태" 충돌 없이 동시에 전송할 수 있습니다.

## 프로필별 데이터 경로 추가하기

사용자별 데이터를 다루는 새 `history.Store` 메서드나 웹 또는 CLI 경로는 기존 것들처럼 `profileID`를 받아 그것으로 필터링합니다. 데이터가 공용 받은편지함에서 온다면 활성 프로필을 쓰지 말고 `ResolveProfileForBroker`로 소유자를 확정하세요.

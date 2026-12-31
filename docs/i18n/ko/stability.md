<!-- description: Delistd의 유의적 버전이 1.x에서 약속하는 것: 마이너 릴리스 사이에 깨지지 않는 설정, CLI, 데이터, API 범위. -->

# 안정성과 버전 관리

Delistd는 [유의적 버전](https://semver.org/)을 따릅니다. 잘 작동하는 설정을 깨뜨릴 수 있는 변경에는 새 메이저 버전이 필요하며, 새 기능은 마이너 버전으로, 수정과 브로커 목록 업데이트는 패치 버전으로 나옵니다.

이 페이지는 "잘 작동하는 설정"이 무엇인지 정의합니다.

## 안정: 메이저 버전 안에서는 깨지지 않음

- **`config.yaml`**: [configuration.md](configuration.md#every-key)와 [commands.md](commands.md#configuration)의 스키마에 있는 모든 키(`social.*`, `inbox.account_replies`, `options.no_local_law` 포함). 3.0에서 작동하는 설정은 모든 3.x에서 계속 로드되며 동일하게 동작합니다. 새 키는 선택 사항이며 기본값은 이전 동작입니다. `inbox.auth_server_id`가 그런 추가형 키 중 하나입니다. 이전 형식도 여전히 로드되며 다음 저장 때 현재 형태로 다시 기록됩니다.
  - 1.x 형식은 처음 로드할 때 마이그레이션됩니다(원본은 `config.yaml.1x.bak`으로 보관). 0.11 이전의 최상위 `profile:` 블록은 `profiles: [{id: default}]`가 되고, 자유 텍스트 `country`는 ISO 코드가 됩니다
  - `email.provider`는 더 이상 읽지 않으며 다음 저장 때 빠집니다
  - `smtp.use_tls`를 명시적으로 지정할 수 있습니다
  - `options.english_copy`(선택적 목록, 추가형): 없거나 비어 있으면 이전처럼 현지 언어 본문만 담긴 서한이 유지됩니다
  - `pipeline.auto_confirm` 같은 제거된 키는 무시됩니다
- `delistd --help`와 `delistd <command> --help`가 보여 주는 **CLI 명령과 플래그**:
  - 이름, 인수, 의미가 그대로 유지됩니다.
  - 종료 코드: 0은 성공, 0이 아닌 값은 실패를 뜻합니다. 두 플래그는 이를 의도적으로 활용합니다. `delistd update --check`는 업데이트가 있으면 1로 종료하고, `audit-brokers --fail-on-dead`는 운영이 중단된 브로커가 있으면 0이 아닌 값으로 종료합니다. `fill`과 `confirm`은 실행의 모든 항목이 실패하면 0이 아닌 값으로 종료하고, `delistd update`는 항목의 20%를 넘게 이메일, `opt_out_url`, 웹사이트 도메인 또는 id가 바뀐 목록을 거부할 때 0이 아닌 값으로 종료합니다(`--force`로 적용).
  - 폐기된 플래그는 다음 메이저 버전까지 사용 중단 경고와 함께 계속 작동합니다. (`monitor --once`는 1.x에서 폐기되어 2.0에서 제거되었습니다. `auto --once`는 별개의 현재 플래그입니다.)
- **`history.db`**: 업그레이드는 처음 실행할 때 수동 작업 없이 자동으로 마이그레이션됩니다. 열은 추가만 되며, `broker_responses.reviewed`, `broker_responses.unverified`, `removal_requests.minimal`(생기기 전의 행은 0)이 그런 추가입니다. 업그레이드 후 이전 버전으로 다운그레이드하는 것은 지원되지 않습니다.
- **`brokers.yaml` 형식**(`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes`, 선택적 `countries`, `language`와 `search_url`): 모든 3.x 릴리스의 `delistd update`는 `main`에서 현재 목록을 가져오므로 형식은 선택 필드만 추가될 수 있습니다. `id`는 `[A-Za-z0-9][A-Za-z0-9._-]*`와 일치해야 합니다(배포되는 것은 소문자). 대문자가 있는 id의 초안 및 스크린샷 파일 이름은 소문자로 바꾼 id에 짧은 해시를 붙인 것입니다. 직접 만든 `options.broker_file` 목록은 계속 유효합니다.
- **`delistd export --format json`** 필드 이름: 필드는 추가될 수 있지만 이름이 바뀌거나 제거되지 않습니다. 증빙 보고서를 처리하는 도구는 이를 믿고 사용할 수 있습니다. 1.3에서 `pipeline_set_by`와 `no_data_held` 응답 및 파이프라인 값이 추가되었고, 각 요청에는 `minimal`(서한이 `minimal_details`로 전송되었는지. 이전 행은 false)이 담깁니다. 소비하는 쪽은 모르는 값을 무시해야 합니다.

## 대상 아님: 어떤 릴리스에서든 바뀔 수 있음

- 웹 UI: 페이지, 라우트, HTMX 엔드포인트, 레이아웃. 로컬 인터페이스이지 API가 아닙니다.
- 사람이 읽는 CLI 출력: 표, 이모지, 문구. 기계가 읽는 용도에는 `export --format json`을 사용하세요.
- 삭제 요청 및 민원 서한의 문구와 그 번역, 그리고 웹 UI의 번역된 텍스트. 브로커의 답장에서 무엇이 효과적인지 배우며 개선됩니다.
- `delistd mcp`(MCP 서버, 도구 이름과 인수, `approve`/`pending` 하위 명령). 실험적이며 여기로 승격되기 전까지는 안정성 계약 밖입니다.
- 브로커 목록, `data/social.yaml`(계정 삭제 체크리스트), `data/authorities.yaml`, 설정의 메일 제공업체 프리셋 내용. 프리셋은 필드를 미리 채울 뿐이므로 프리셋이 바뀌어도 저장된 설정은 바뀌지 않습니다.
- 프로젝트 웹사이트의 페이지 생성기인 `guides` 같은 숨겨진 명령.
- `internal/` 아래의 Go 패키지. Delistd는 라이브러리가 아니라 프로그램입니다.

## Delistd 4.0에서 사라지는 것

아래 항목은 3.x에서는 아직 작동합니다. Delistd는 항목마다 안내를 표시하며, 사용자의 설정에 해당할 때만 표시합니다(설정 페이지에서는 첫 번째와 세 번째도 보여 줍니다). 이미 최신인 설정에서는 아무것도 표시되지 않습니다.

- **다른 지역과 함께 쓴 `global`**: `options.regions` 또는 `--region`에서 `[eu, global]`처럼 지정한 경우. 현재는 `global`이 있으면 목록이 모든 브로커와 일치합니다. 4.0에서는 그렇지 않게 되어 `[eu, global]`이 `[eu]`와 똑같이 동작합니다. `[global]`만 지정하면 전 세계 브로커만 선택됩니다. EU만 의도하셨다면 `global`을 제거하세요. 전 세계 브로커는 어떤 지역 설정에서도 이미 포함되어 있으며, 빈 목록은 계속 모든 대상을 뜻합니다.
- **1.x 설정 파일과 이전 이름 Eraser.** 4.0은 1.x `config.yaml` 변환(3.x에서 로드하면 이미 변환되며 `config.yaml.1x.bak`을 남깁니다), 이전 `eraser/config-secret/v1` 키로 봉인된 메일 비밀번호 읽기, Eraser 이름으로 설치된 OS 예약 감지를 더 이상 하지 않습니다. 3.x에서 로드하면 이런 비밀번호는 현재 키로 자동으로 다시 저장됩니다. 저장할 수 없는 경우(읽기 전용이거나 암호로 보호된 설정)에는 설정 페이지에서 또는 `delistd init`으로 비밀번호를 다시 입력하세요. 이전 예약은 `delistd schedule install`로 교체하세요.
- **`~/.eraser` 데이터 디렉터리.** 4.0은 `~/.delistd`만 확인합니다. 안내에 데이터가 `~/.eraser`에 있다고 나오면 `mv ~/.eraser ~/.delistd`를 실행하세요.
- **이전 명령 이름.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. 이전 이름은 4.0에서 제거될 때까지 동일하게 작동합니다. 스크립트에서 이름을 바꾸십시오. `audit-brokers` 및 `validate-brokers` 명령은 없어지지 않으며, `--help`에 더 이상 표시되지 않을 뿐입니다.

## Eraser → Delistd 이름 변경

프로젝트는 2.3에서 Eraser에서 Delistd로 이름이 바뀌었습니다. 이전 이름은 모두 2.x 동안 계속 작동했습니다. 3.0에서 `eraser` 명령, `ERASER_*` 환경 변수, `ghcr.io/drumandbytes/eraser` 이미지 태그가 제거되었으며, 바꿔야 할 내용은 [upgrading-to-3.0.md](upgrading-to-3.0.md)에 나와 있습니다. 두 개의 리디렉션이 남아 있습니다. `eraser.drumandbytes.dev`에서 `delistd.dev`로(경로 유지), 그리고 탭이 `delistd`로 이름을 바꾸는 `eraser` Homebrew cask입니다.

이전 Go 모듈 경로 `github.com/drumandbytes/eraser/cmd/eraser@latest`는 2.x에서는 작동한 적이 없고(Go는 `/v2` 모듈 접미사가 없는 v2+ 태그를 무시함) 이전 경로에서는 조용히 v1.8.0을 설치했습니다. `@main`, Homebrew, Docker 또는 릴리스 다운로드를 사용하세요. Go 모듈 경로에는 리디렉션이 없습니다.

무엇의 이름이 바뀌었고 기존 설정이 어떻게 이어지는지는 [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names)에 있습니다.

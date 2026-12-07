<!-- description: 삭제 요청에 대한 데이터 브로커의 답변을 처리하는 방법: 확인, 신원 확인, 거부, 그리고 Delistd가 자동으로 분류하는 것. -->

# 브로커 답변 처리하기

데이터 브로커가 삭제 요청에 답했을 때 해야 할 일입니다. 대부분의 답장은 저장소 변경이 필요 없으며,
필요한 것은 브로커 단위의 사실이고 `data/brokers.yaml`에 기록됩니다.

## 답장이 도착하는 방식

답장은 내가 보낸 메일함으로 도착합니다. `delistd monitor`는 IMAP으로 브로커 도메인의
메일을 가져와 각각을 분류하고(`internal/inbox/classify.go`) 기록과 파이프라인 행을 작성하며,
`delistd pipeline`은 아직 사람이 필요한 것을 보여 줍니다.
받은편지함을 직접 읽는 것은 데이터베이스에 기록하지 않는다는 점만 다를 뿐 같은 작업입니다.

요청별 상태(전송됨, 접수 확인됨, 확인됨, 기한 경과)는 이 저장소가 아니라 내 메일함과
SQLite 기록에 있습니다. *브로커 자체*에 관한 사실만 `data/brokers.yaml`에 들어갑니다.
여기에 검토 상태 파일이 없는 이유는 [EU-NOTES.md](../EU-NOTES.md)를 참고하세요.

답장을 처리했다면 받은편지함에서 옮기세요(휴지통도 괜찮습니다. 되돌릴 수 있으며
여기서는 어떤 것도 휴지통을 비우지 않습니다).

## 응답 → 조치

분류는 `internal/inbox/response.go`의 `ResponseType`과 일치합니다.

| 답장 내용 | 유형 | 조치 |
|---|---|---|
| 삭제 완료 / 수신 거부 처리 / "귀하의 데이터를 더 이상 보유하지 않습니다" | `success` | 없음: 메일을 보관 처리 |
| 실제 브로커가 보낸 "기록 없음 / 일치하는 항목 없음" | `no_data_held`(보유 데이터 없음) | 없음: 여전히 실제 브로커이며, 이후 재수집으로 다시 등록될 수 있음 |
| "저희는 데이터 브로커가 아닙니다" / "B2B 전용, 범위 밖" | `rejected` | `data/brokers.yaml`에서 항목을 제거한 뒤 최소 개수 기준(아래)을 확인 |
| "이메일로는 처리하지 않습니다 - 웹 양식 / 포털을 이용하세요" | `form_required` | `email: ""`로 설정하고, `opt_out_url`을 그들이 지정한 양식으로 설정/갱신하고, 날짜가 있는 `notes:` 줄을 추가 |
| "X 국가의 데이터만 보유합니다. 다른 곳에서의 요청은 보내지 마세요" | - | `countries: [XX]`(ISO 코드)를 설정하고 날짜가 있는 `notes:` 줄을 추가. 삭제를 요청하면 대신 항목을 제거 |
| 정부 발급 신분증 없이는 처리하지 않음 | - | `category: requires-id`로 설정하고 날짜가 있는 `notes:` 줄을 추가(사용자는 이 카테고리를 일괄 제외함) |
| 클릭할 확인 / 신원 링크 | `confirmation_required` | 클릭(또는 `delistd confirm` 실행): 데이터 변경 없음 |
| 반송 / 죽은 주소 | `bounced` | `delistd mark-bounced <id>`, 또는 직접 `email: ""` + 날짜가 있는 메모. 반송 때문에 실제 브로커를 삭제하지 마세요. `internal/broker/broker.go`의 `MarkEmailUnreachable`은 나중에 유효한 주소가 생길 때를 위해 기록을 남기려고 존재합니다 |
| 실제 법적 예외(FCRA / GLBA / DPPA)를 근거로 거부, 진짜 막다른 길 | `rejected` | `email: ""`로 설정하고 근거를 인용한 날짜가 있는 `notes:` 줄을 추가. 행은 유지(`goodhire` 항목 참고) |

`no_data_held` 답장은 조치가 필요 없지만 먼저 확인하세요. 요청은 답장이 확신할 수 있을 때(0.7 이상)이고 검토 대상으로 표시되지 않은 경우에만 "보유 데이터 없음"으로 이동합니다. "not found"나 "no record" 같은 제목 줄만으로는 거부로 보지 않으며 본문이 판단합니다. 여전히 `rejected`로 표시되지만 기록 없음으로 읽히는 오래된 답장에는 재분류 동작(`monitor --reclassify`)을 사용하세요. 조건부 답장과 신원 확인 요청은 여전히 검토가 필요합니다.

재분류는 메일을 가져오지 않고 저장된 텍스트로 수행됩니다. 최신 답장이 확신할 수 있을 때만 현재 요청과 대체된 대기 작업을 처리하며, 더 새로운 요청과 작업, 완료되거나 건너뛴 작업, 수동 파이프라인 진행 상황, 원본 메시지, 작업 메모는 유지합니다.

"항목 제거"와 "이메일 비우기" 사이는 판단의 문제입니다. 회사가 정말 브로커가 아니고
돌아올 것이 없다면 삭제하고, 이메일로 연락할 수 없을 뿐인 브로커이거나 기억해 둘 만한
막다른 길이라면 비우고 메모를 남기세요.

## `data/brokers.yaml` 편집하기

- **날짜가 있는 메모**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. 기존 메모는 이력을 대체하지 말고 이어서 덧붙이세요.
- **커밋**: 가능하면 커밋 하나에 항목 하나의 변경, 범위는 `fix(brokers):` 또는 `chore(brokers):`. Conventional Commits이며 release-please가 읽습니다.
- **생성 파일**: `site/data/brokers.json`과 `site/data/guides.json`은 `delistd guides`가 만들며 git에서 무시됩니다. Hugo가 이를 바탕으로 가이드 페이지를 만듭니다(`site/content/brokers/_content.gotmpl`). 데이터 편집 때문에 다시 생성하지 마세요.
- **최소 개수 기준**: 추가/제거 후에는 `grep -c '^    - id:' data/brokers.yaml`을 실행하세요. `README.md`, `docs/architecture.md`, `EU-NOTES.md`는 모두 "1,000+"를 내세웁니다. 실제 개수를 1,000 이상으로 유지하거나 해당 문서를 수정하세요. `internal/broker` CI도 `MinSaneBrokerCount`(200) 아래로 내려가면 실패합니다.

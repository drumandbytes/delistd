<!-- description: 처음 사용하는 분을 위한 단계별 설정 안내: Delistd를 내려받고, Gmail 앱 비밀번호를 만들고, 설정 마법사를 실행해 첫 삭제 요청을 보냅니다. -->

# 단계별로 시작하기

이 가이드는 명령줄이나 자체 호스팅 도구를 한 번도 써 본 적 없는 분을 위한 것입니다. 약 15분이 걸립니다. 막히면 [문제 해결](#문제-해결)로 이동하세요.

Delistd는 내 컴퓨터에서 실행되며 저희 서버가 없습니다. 데이터가 가는 곳은 다음과 같습니다.

- **이메일 제공업체**(Gmail 등): 앱 비밀번호를 사용해 Delistd가 보내는 이메일을 받고, Delistd가 답장을 읽을 수 있게 합니다.
- **데이터 브로커**: 이름과 입력한 정보가 담긴 삭제 요청을 받습니다. 그것이 이 도구의 목적입니다. 옵트아웃 양식과 확인 링크도 브로커 웹사이트를 엽니다.
- **GitHub**: "브로커 목록 업데이트"를 클릭하거나(또는 `delistd update-brokers`를 실행하면) Delistd가 공개 파일을 내려받는 경우에만 해당합니다. 내 정보는 전혀 전송되지 않습니다.
- **AI 에이전트**: 실험적인 [MCP 기능](mcp.md)을 켠 경우에만 해당합니다.

Delistd 프로젝트로는 아무것도 전송되지 않으며, 추적이나 텔레메트리도 없습니다.

## 시작하기 전에

필요한 것:

- macOS, Windows 또는 Linux가 실행되는 컴퓨터. Delistd는 휴대폰 앱이 아닙니다.
- 발송에 쓰기에 괜찮은 이메일 주소(Gmail, iCloud, Fastmail 등이 가능합니다). Delistd가 이 주소로 각 삭제 요청을 보내므로 브로커의 답장이 내 받은편지함에 도착합니다.
- 이름, 그리고 브로커가 나를 확실히 찾게 하려면 우편 주소.

코딩할 줄 알 필요는 **없습니다**.

## 1단계: 이메일 발송 방식 정하기

Delistd가 이메일을 대신 보내 줄 수도 있고, 이메일을 만들어 주면 직접 보낼 수도 있습니다. 나중에 입력할 내용이 달라지므로 지금 하나를 고르세요.

| | Delistd가 보냄 | 직접 보냄 |
|---|---|---|
| 설정 | 추가 단계 하나: 앱 비밀번호 만들기(아래) | 설정할 것 없음 |
| Delistd에 주는 비밀번호 | 앱 비밀번호이며 실제 비밀번호가 아님 | 없음 |
| 브로커당 수고 | 없음, 완전 자동 | 각 이메일을 직접 열고 검토하고 보냄 |
| 적합한 경우 | 대부분의 사람 | 어떤 도구에도 이메일 접근을 허용하지 않으려는 사람 |

"직접 보내기"를 선택한다면 [5단계](#5단계-설정-마법사-실행하기)로 건너뛰고 이메일 페이지에서 **건너뛰기** 옵션을 고르세요. 작동 방식은 [직접 보내기](#직접-보내기)를 참고하세요.

## 2단계: 앱 비밀번호 받기(Gmail)

많은 분이 "Google 비밀번호를 입력해야 하나요?"라고 묻습니다. 아니요. Delistd는 Google이 앱 하나를 위해 생성해 주는 별도의 16자리 비밀번호인 **앱 비밀번호**를 요청합니다. 메일 발송과 읽기만 가능하고, 언제든 삭제할 수 있으며, 실제 Google 비밀번호는 비공개로 유지됩니다.

Delistd는 "Google로 로그인"(OAuth)을 사용하지 않습니다. Google이 이를 위해 앱 심사를 요구하는데, 자체 호스팅 오픈 소스 도구가 통과하기는 현실적으로 어렵습니다. 앱 비밀번호가 지원되는 대안입니다.

1. [myaccount.google.com/security](https://myaccount.google.com/security)로 이동해 로그인합니다.
2. **2단계 인증**을 찾습니다. **사용 안함**으로 되어 있으면 켜고 안내에 따르세요(전화번호나 인증 앱이면 됩니다). 이것 없이는 앱 비밀번호를 쓸 수 없습니다.
3. [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords)를 엽니다. 페이지에 이 설정을 "계정에서 사용할 수 없다"고 나오면 [문제 해결](#문제-해결)을 참고하세요.
4. `Delistd` 같은 이름을 입력하고 **만들기**를 클릭합니다.
5. Google이 노란 상자에 `abcd efgh ijkl mnop` 같은 16자리 비밀번호를 보여 줍니다. 지금 복사하세요. Google은 다시 보여 주지 않습니다. Delistd에 붙여넣을 때 공백은 상관없습니다.

5단계까지는 그 창을 열어 두거나 비밀번호를 임시로 어딘가에 붙여넣어 두세요.

다른 제공업체를 사용하나요? [제공업체 표](email-providers.md)에 각 제공업체가 필요로 하는 것이 나와 있습니다(iCloud와 Fastmail도 앱 비밀번호를 사용하고, Proton Mail은 Bridge 앱이 필요합니다).

## 3단계: Delistd 내려받기

내 컴퓨터에 맞는 항목을 고르세요.

**Homebrew가 있는 macOS 또는 Linux**(터미널 앱을 열고 다음 두 줄을 붙여넣으세요):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, 또는 Homebrew가 없는 macOS/Linux:**

1. [Releases 페이지](https://github.com/drumandbytes/delistd/releases/latest)를 엽니다.
2. **Assets** 아래에서 내 시스템에 맞는 파일을 내려받습니다.
   - Windows: `_windows_amd64.exe`로 끝나는 파일(예: `delistd_<version>_windows_amd64.exe`)
   - Apple 칩(M1 이상) Mac: `_darwin_arm64.tar.gz`
   - Intel 칩 Mac: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz`(ARM이면 `_arm64`)
3. 내려받기 폴더처럼 찾기 쉬운 곳에 두세요. Mac이나 Linux에서는 `.tar.gz`를 더블클릭해 압축을 풉니다.

어떤 Mac인지 모르겠나요? Apple 메뉴 > **이 Mac에 관하여**에서 "칩: Apple M…"이면 Apple 칩, "프로세서: Intel"이면 Intel입니다.

파일에 코드 서명이 없기 때문에 Windows는 처음에 파란색 "Windows가 PC를 보호했습니다" 화면을 보여 줄 수 있습니다. **추가 정보**를 클릭한 다음 **실행**을 클릭하세요. Mac에서 앱을 열 수 없다고 나오면 [문제 해결](#문제-해결)을 참고하세요.

## 4단계: Delistd 시작하기

**Windows:** 내려받은 `.exe`를 더블클릭합니다. 검은 창이 열리고 브라우저에서 Delistd가 열립니다. 검은 창은 열어 두세요. 닫으면 Delistd가 멈춥니다.

**macOS(내려받은 파일):** 압축을 푼 `delistd` 파일을 더블클릭합니다. 터미널이 열리고 브라우저에서 Delistd가 열립니다. macOS가 거부하면 [문제 해결](#문제-해결)을 참고하세요.

**Homebrew가 있는 macOS 또는 Linux:** **터미널** 앱을 열고(Cmd+Space를 누르고 `Terminal`을 입력한 다음 Enter) `delistd`를 입력하고 Enter를 누릅니다.

**Linux(내려받은 파일):** 파일이 있는 폴더에서 터미널을 열고 `./delistd`를 실행합니다.

브라우저가 저절로 열리지 않으면 **<http://localhost:8080>**을 여세요. 이 주소는 내 컴퓨터에서만 작동합니다. 다른 포트를 사용하려면 대신 `delistd serve -p 3000`을 실행하세요.

## 5단계: 설정 마법사 실행하기

페이지가 세 개의 화면으로 안내합니다.

**1. 환영합니다.** **시작하기**를 클릭합니다. 다른 언어를 쓰고 싶다면 페이지 하단의 언어 선택기가 전체 인터페이스를 바꿉니다(35개 언어, [languages.md](languages.md) 참고). 선택은 브라우저에 기억됩니다.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-ko-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-ko-light.webp" alt="내 정보 화면" width="420">
</picture>

**2. 내 정보.** 이름, 이메일 주소, 가능하면 주소와 국가를 입력합니다. 브로커는 이 정보로 요청을 기록과 대조하므로 정확할수록 더 많은 기록이 발견됩니다. 이 정보는 내 컴퓨터에 머뭅니다. 선택 항목(전화번호, 생년월일, 이전 이름)은 도움이 되지만 필수는 아닙니다.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-ko-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-ko-light.webp" alt="Gmail이 선택된 이메일 연결 화면" width="420">
</picture>

**3. 이메일 연결.**

- **이메일 제공업체:** **Gmail**(또는 사용 중인 업체)을 선택합니다. 서버 설정은 자동으로 채워집니다. **서버 설정** 드롭다운은 무시하세요.
- **이메일 주소:** Gmail 주소.
- **앱 비밀번호:** 2단계에서 받은 16자리 코드를 붙여넣습니다.
- **계속**을 클릭합니다.

대신 직접 보내려면 계속 버튼 아래의 **건너뛰기 - 이메일은 직접 보내겠습니다**를 클릭하고 입력란을 비워 두세요.

그러면 Delistd가 나 자신에게 **테스트 이메일**을 보내자고 제안합니다. 클릭하고 받은편지함(과 스팸 폴더)을 확인한 다음 계속하세요. 테스트가 실패하면 [문제 해결](#문제-해결)을 참고하세요.

## 6단계: 첫 요청 보내기

1. 상단 메뉴에서 **브로커**를 엽니다.
2. **모두에게 전송**을 클릭합니다. Delistd는 하루에 최대 450통(Gmail 한도 바로 아래)을 보내며, 모든 브로커에게 연락할 때까지 다음 실행에서 이어서 보냅니다.
3. 며칠 동안 그대로 두세요. **대시보드**에 누가 답했고 내가 해야 할 일이 무엇인지 표시됩니다.

**모두에게 전송**은 이메일로 요청을 받는 브로커(목록의 1,300곳 이상 중 1,000곳 넘게)에게 이메일을 보냅니다. 나머지는 자체 사이트의 옵트아웃 양식만 받습니다. **브로커** 페이지에 이들이 표시되고 양식 링크가 걸려 있으니 직접 작성하세요.

일부 브로커는 클릭할 링크나 작성할 양식으로 답합니다. Delistd는 이를 **파이프라인** 페이지에 나열하므로 내가 해야 할 일을 확인할 수 있습니다. [브로커 답장](broker-replies.md)에서 각 답장 유형의 의미를 설명합니다.

내 국가에 따라 서한이 정해집니다. EU, EEA 프로필은 GDPR 서한을 보내며, 번역이 있으면 브로커의 언어로 보냅니다. 현지법 서한이 있는 20개국(영국, 브라질, 멕시코부터 튀르키예, 사우디아라비아, 싱가포르까지)은 각자의 법에 맞춘 서한을 받고(영국의 UK GDPR 서한은 영어입니다), 콜로라도 거주자는 **설정**에서 Colorado Privacy Act 서한을 고를 수 있습니다. 목록은 [templates.md](templates.md)에 있습니다.

브로커는 시간이 지나면 사람들을 다시 등록하므로 몇 주마다 반복하세요. Delistd가 자동으로 하게 하려면 **설정 → 자동화**를 열고 스케줄을 설치하세요.

## 직접 보내기

건너뛰기 옵션을 선택하면 Delistd는 아무것도 보내지 않습니다. **브로커** 페이지에서 각 브로커의 **이메일** 링크를 누르면 바로 보낼 수 있는 메시지가 **메일 앱에서 열기** 버튼과 함께 표시됩니다. 평소 쓰는 메일 앱에서 보낸 다음 **전송함으로 표시**를 눌러 Delistd가 추적하게 하세요. 브로커가 1,300곳 이상이라 더 느리므로, 많은 분이 중요한 몇 곳에만 이 방식을 쓰고 나머지는 Delistd가 보내게 합니다.

## 문제 해결

**"앱 비밀번호" 페이지에 사용할 수 없다고 나옵니다.** 2단계 인증이 꺼져 있거나, 고급 보호 프로그램 계정이거나, 관리자가 꺼 둔 많은 업무용 또는 학교(Google Workspace) 계정이면 Google이 이를 숨깁니다. 해결 방법: 2단계 인증을 켜거나, 개인 Gmail 주소를 사용하거나, 건너뛰기 옵션을 사용해 직접 보내세요.

**테스트 이메일이 "authentication failed" 또는 "username and password not accepted"로 실패합니다.** 앱 비밀번호를 잘못 입력했거나 해지된 것입니다. 2단계에서 새로 만들어 **설정**에서 다시 붙여넣으세요. Google 비밀번호가 아니라 앱 비밀번호를 사용하세요.

**전송이 멈추고 "sending limit was reached"라고 나옵니다.** 이메일 제공업체가 당분간 발송을 제한했습니다(일일 한도 또는 연속된 로그인 시도 과다). 설정은 문제없으니 앱 비밀번호를 다시 만들지 마세요. 제한은 보통 24시간 안에 풀리며, Delistd는 다음 실행 때 멈춘 곳에서 재개합니다. 계속 발생하면 `daily_send_limit`를 제공업체 한도보다 낮추세요.

**테스트 이메일이 도착하지 않습니다.** 스팸을 확인하세요. 그런 다음 Gmail **보낸편지함**을 확인하세요. 거기에 있으면 발송은 성공한 것입니다.

**macOS: "Apple이 악성 소프트웨어를 확인할 수 없기 때문에 열 수 없습니다".** 파일에 서명이 없습니다. 마우스 오른쪽 버튼으로 클릭해 **열기**를 선택한 다음 다시 **열기**를 선택하거나, 파일이 있는 폴더에서 터미널로 다음을 한 번 실행하세요.

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080`이 로드되지 않습니다.** 4단계의 검은 창 또는 터미널 창이 아직 열려 있는지 확인하세요. 다른 프로그램이 8080 포트를 사용 중이면 `delistd serve -p 3000`을 실행하고 `http://localhost:3000`을 방문하세요.

**창을 닫았더니 Delistd가 멈췄습니다.** 4단계처럼 다시 시작하세요. 설정과 기록은 저장되어 있어 그대로 돌아옵니다.

**창을 열어 두고 싶지 않습니다.** **설정 → 자동화**를 사용해 컴퓨터가 백그라운드에서 일정에 따라 Delistd를 실행하게 하세요.

여전히 막혔나요? [이슈를 열고](https://github.com/drumandbytes/delistd/issues/new) 어느 단계에서 실패했고 화면에 무엇이 표시되었는지 알려 주세요. 앱 비밀번호는 절대 이슈에 붙여넣지 마세요.

## 다음 단계

- **계정** 탭에는 삭제 요청 이메일을 받지 않는 소셜 미디어, 쇼핑, 데이팅 등 서비스에서 계정을 삭제하는 곳이 나열되어 있습니다: [account-checklist.md](account-checklist.md)
- [security.md](security.md): 내 데이터와 비밀번호가 어디에 저장되는지, 그리고 Delistd가 그것으로 하는 일과 하지 않는 일
- [broker-replies.md](broker-replies.md): 각 유형의 응답에 어떻게 대응할지
- [multi-profile.md](multi-profile.md): 배우자나 친척의 것도 함께 보내기
- [commands.md](commands.md): 더 세밀하게 제어하고 싶을 때를 위한 전체 명령 및 설정 레퍼런스

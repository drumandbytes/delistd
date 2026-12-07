<!-- description: Mọi lệnh, cờ và khóa config.yaml của Delistd: gửi yêu cầu xóa, theo dõi hộp thư đến và chạy giao diện web cục bộ. -->

# Lệnh và cấu hình

```bash
go build -o delistd ./cmd/delistd   # build
go test ./...                       # test
```

## Lệnh

Mọi lệnh trừ `profile`, `add-broker` và `list-brokers` đều nhận cờ toàn cục `--profile <id>`; hãy bỏ qua nó khi chỉ có một hồ sơ, và nó là bắt buộc khi có nhiều hồ sơ ([multi-profile.md](multi-profile.md)). `--config <path>` và `--brokers <path>` cũng là cờ toàn cục.

| Lệnh | Chức năng |
|---|---|
| `delistd` / `delistd serve [-p 3000] [--listen 0.0.0.0] [--allowed-hosts lan,local]` | Giao diện web (thứ được chạy khi nhấp đúp vào tệp thực thi). `--listen` và `--allowed-hosts` dành cho container và mạng LAN ([docker.md](docker.md)) |
| `init` | Thiết lập cấu hình tương tác |
| `send [--dry-run] [--resend] [--ignore-daily-limit] [--manual] [--list full\|verified] [--broker id] [--region eu] [--category c] [--exclude id] [--status eligible\|never\|failed\|all]` | Gửi yêu cầu xóa; `--manual` duyệt qua danh sách để bạn tự gửi từng cái |
| `draft [<broker-id>...] [--region] [--category] [-o dir]` | Dựng các email, ra stdout hoặc mỗi nhà môi giới một tệp `.eml` |
| `mark-sent <broker-id>... [--region] [--category] [--dry-run]` | Ghi nhận một yêu cầu gửi thủ công |
| `monitor [--days 7] [--watch] [--reclassify]` | Quét hộp thư đến tìm phản hồi; `--reclassify` chạy lại bộ phân loại trên mọi phản hồi đã lưu |
| `status [--limit 50]` / `pipeline` | Lịch sử và thống kê; những nhà môi giới cần theo dõi tiếp |
| `confirm` / `fill` | Nhấp các liên kết xác nhận từ email của nhà môi giới; điền biểu mẫu từ chối bằng trình duyệt. `DELISTD_CHROME_URL=http://host:9222` gắn vào một Chrome có sẵn ([docker.md](docker.md)) |
| `export [-o file] [--format html\|json] [--since 2026-01-01]` | Báo cáo bằng chứng cho khiếu nại lên DPA hoặc noyb |
| `complaint [broker-id...] [-o dir] [--lang xx]` | Soạn một thư khiếu nại theo Điều 77 GDPR cho mỗi bên kiểm soát đã quá hạn (hoặc những bên được nêu tên), bằng ngôn ngữ của cơ quan có thẩm quyền (24 ngôn ngữ; `--lang en` buộc dùng tiếng Anh). Tệp văn bản, chế độ 0600; chỉ dành cho các cơ quan GDPR/UK GDPR |
| `list-brokers [--region] [--category] [--search text] [--missing-email] [--all-countries]` | Danh sách nhà môi giới, trừ các nhà môi giới chỉ xử lý các quốc gia khác với hồ sơ của bạn |
| `add-broker` | Thêm một nhà môi giới của riêng bạn |
| `mark-bounced <broker-id>...` / `cleanup-bounces` | Sửa lại bản ghi khi một email bị trả lại; tìm và xóa các địa chỉ bị trả lại |
| `audit-brokers [--region] [--category] [--timeout 10] [--fail-on-dead] [--fix]` | Kiểm tra MX và tình trạng hoạt động của trang web; `--fix` xóa các miền email đã chết |
| `validate-brokers [file]` | Kiểm tra cấu trúc (id, tên, khu vực, email, URL; thoát với mã khác 0 nếu có vấn đề); không có đối số thì kiểm tra cả hai danh sách tích hợp |
| `update-brokers [--check]` | Lấy danh sách mới nhất (có điều kiện; ghi vào `~/.delistd/brokers.yaml`) |
| `auto [--once] [--every 6h]` | Chu kỳ không cần giám sát: gửi những gì đến hạn cho mọi hồ sơ, rồi quét các hộp thư đến |
| `schedule install\|remove\|status` | Để launchd hoặc systemd chạy `auto --once` mỗi 6 giờ |
| `passphrase set\|clear` | Lớp bảo vệ bổ sung cho mật khẩu thư đã lưu ([README](../README.md#security)) |
| `profile list\|add\|edit\|remove` | Các hồ sơ có tên |
| `oauth login [--client-id ID] [--email ADDRESS]` | Đăng nhập vào Outlook.com bằng mã thiết bị và lưu nó làm tài khoản gửi và hộp thư đến ([outlook.md](outlook.md)); cần một cấu hình đã có. Dùng ứng dụng Microsoft chung của Delistd trừ khi `--client-id`, một `client_id` trong cấu hình hoặc `DELISTD_OAUTH_CLIENT_ID` quy định khác |
| `mcp [--demo] [--headless] [--chrome-path p]`, `mcp approve <id>`, `mcp pending` | Máy chủ MCP cục bộ qua stdio (thử nghiệm); phê duyệt hoặc liệt kê các lô của tác tử ([mcp.md](mcp.md)) |
| `guides [-o site/data]` | Dành cho người bảo trì: ghi dữ liệu mà trang web dùng để dựng các trang hướng dẫn |

**Danh sách nhà môi giới.** Nó được nhúng trong tệp thực thi. Với `send`, `draft`, `mark-sent`, `fill`, `confirm`, `monitor`, `export`, `complaint` và `serve`, thứ tự là: `--brokers <path>`, rồi `options.broker_file`, rồi `options.broker_list: verified` (danh sách nhỏ hơn có nguồn từ sổ đăng ký, `data/brokers-verified.yaml`), rồi `~/.delistd/brokers.yaml` (từ `update-brokers`), rồi danh sách đầy đủ được nhúng. `send --list full|verified` ghi đè `options.broker_list` cho một lần chạy. Các lệnh khác (`audit-brokers`, `guides`, `list-brokers`) luôn dùng danh sách đầy đủ. `add-broker` và `cleanup-bounces` chỉnh sửa `./data/brokers.yaml` trong một bản checkout mã nguồn (hoặc tệp `--brokers`); một bản đã cài ghi các mục của riêng bạn vào `~/.delistd/brokers.local.yaml`, được gộp lên trên danh sách đang dùng (cùng id: mục của bạn thắng) và không bao giờ bị `update-brokers` động đến. Một lệnh `cleanup-bounces --remove` đã cài (và nút Xóa của giao diện web) chỉ ghi lại địa chỉ bị trả lại, trong `~/.delistd/dead-emails.yaml`: bất kỳ nhà môi giới nào có email hiện tại nằm trong đó sẽ được tải với email bị xóa và một ghi chú có ngày, và phần còn lại của mục vẫn theo các bản cập nhật danh sách; nếu một danh sách sau này cho nhà môi giới đó một địa chỉ mới, địa chỉ mới sẽ được dùng. Các phiên bản cũ hơn sao chép toàn bộ mục đã xóa email vào `brokers.local.yaml`; việc tải danh sách chuyển các bản sao chưa bị chỉnh sửa đó thành các mục `dead-emails.yaml` và để yên mọi thứ bạn đã chỉnh sửa.

**Cờ chọn lọc.** `--region` và `--category` có thể lặp lại hoặc nhận danh sách cách nhau bằng dấu phẩy trên `send`, `draft`, `mark-sent`, `list-brokers` và `audit-brokers` (các giá trị là HOẶC trong một cờ, VÀ giữa các cờ); `send` cũng nhận `--broker` và `--exclude`. `--status eligible` (mặc định) nghĩa là chưa từng gửi, thất bại, hoặc lần thành công gần nhất cách đây ít nhất 25 ngày.

**Tự động hóa.** `auto --once` chạy một chu kỳ; không có nó, `auto` lặp lại mỗi `--every` (tối thiểu 1h) ở chế độ tiền cảnh và từ chối khởi động khi tác vụ của hệ điều hành đã được cài. `schedule install` ghi một agent launchd (`~/Library/LaunchAgents/com.drumandbytes.delistd.auto.plist`, đầu ra trong `auto.log` cạnh tệp cấu hình) hoặc một timer người dùng systemd (`delistd-auto.timer`, đầu ra trong journal) chạy `auto --once --config <abs path>` vào lúc 00:07, 06:07, 12:07 và 18:07; các khung bị lỡ sẽ chạy khi máy thức dậy. Nó chạy mỗi 6 giờ, không phải hằng ngày, vì `daily_send_limit` là một cửa sổ 24 giờ trượt: một lần chạy đúng 24 giờ sau sẽ thấy hạn mức vẫn bị dùng hết. Mọi chế độ dùng chung `auto.lock` trong thư mục cấu hình, nên các chu kỳ không bao giờ chồng lên nhau, và ghi kết quả gần nhất vào `auto-state.json` (hiển thị bởi `schedule status`).

Thẻ Cài đặt → Tự động hóa của giao diện web làm điều tương tự mà không cần terminal: cài hoặc gỡ tác vụ của hệ điều hành, bật bộ lập lịch trong ứng dụng (`schedule.enabled`: khi `serve` đang mở, nó chạy `auto --once` như một tiến trình con mỗi 6 giờ), hoặc chạy một chu kỳ ngay. Nó bao gồm mọi hồ sơ. “Gửi cho tất cả” từ chối khi một chu kỳ đang giữ khóa, và một tác vụ bị tạm dừng bởi hạn mức hằng ngày rồi được tiếp tục lúc khởi động sẽ bỏ qua các nhà môi giới đã được gửi kể từ lúc nó tạm dừng.

**Tương đương trên giao diện web.** `export` là Lịch sử → Xuất bằng chứng; `complaint` là Lịch sử → Thư khiếu nại (một tệp .zip, cùng quy tắc ngôn ngữ); `mark-bounced` là liên kết “bị trả lại?” cạnh trạng thái Đã gửi trên Nhà môi giới; `update-brokers` là Cài đặt → Danh sách nhà môi giới (nó cũng tải lại danh sách của máy chủ đang chạy); `add-broker` là Nhà môi giới → + Thêm nhà môi giới. Việc bảo trì danh sách dùng chung (`audit-brokers`, `validate-brokers`, `cleanup-bounces`, `guides`) và tự động hóa trình duyệt (`fill`, `confirm`) chỉ có trên CLI. Bảng ánh xạ đầy đủ: [ui-cli-parity.md](ui-cli-parity.md).

## Cấu hình

`delistd mcp` dùng chung cấu hình, danh sách nhà môi giới, hồ sơ và lịch sử của giao diện web; các lô chỉ bắt đầu sau khi bạn phê duyệt ([mcp.md](mcp.md)). Nó là thử nghiệm và nằm ngoài cam kết về tính ổn định ([stability.md](stability.md)).

Cấu hình người dùng được lưu tại `~/.delistd/config.yaml` (xem `config.example.yaml` để biết lược đồ đầy đủ). Các phần chính:

- `profiles`: một mục cho mỗi người: `id` (ổn định, được lưu trong lịch sử, `default` cho mục mà `delistd init` tạo ra) + tên/địa chỉ/email + `additional_emails`/`name_variants`/`previous_addresses`/`additional_phones` để bắt các hồ sơ được lập chỉ mục dưới danh tính cũ (có thể chỉnh sửa trong `delistd init` / `delistd profile edit` và trên biểu mẫu hồ sơ web, mỗi dòng một mục). Mỗi mục có thể đặt `mail.email`/`mail.inbox` riêng để gửi/theo dõi qua một tài khoản chuyên dụng thay vì các khối dùng chung bên dưới; xem [multi-profile.md](multi-profile.md). `passphrase_protected` (cấp cao nhất) được đặt bởi `delistd passphrase set` và đánh dấu mật khẩu thư là được bảo vệ bằng cụm mật khẩu. `country` là mã ISO 3166-1 alpha-2 (`init` và biểu mẫu web chấp nhận một tên và lưu mã). Một cấu hình 1.x (khối `profile:` cấp cao nhất, quốc gia dạng văn bản tự do, `email.provider`) được di chuyển ở lần tải đầu tiên và bản gốc được lưu với mật khẩu bị xóa trắng
- `email`: `from` + `smtp` (`host`, `port`, `username`, `password`). TLS được bật theo mặc định: cổng 465 = TLS ngầm định, mọi cổng khác = STARTTLS bắt buộc; `use_tls: false` chỉ được chấp nhận khi không có username (một relay cục bộ). Các host loopback (Proton Mail Bridge) bỏ qua việc xác minh chứng chỉ. `provider:` là tùy chọn (chỉ chấp nhận `smtp`). Các cấu hình sẵn khi thiết lập nằm trong `internal/config/providers.go`
- `options`: `template` (`gdpr`/`ccpa`/`generic`, hoặc `custom` để dùng văn bản `custom_template` của riêng bạn: mẫu Go với các trường tích hợp, dòng đầu tùy chọn `Subject: ...`), `rate_limit_ms`, `daily_send_limit`, `broker_list` (`full`/`verified`), `broker_file` (đường dẫn đến danh sách của riêng bạn), `regions`, `excluded_brokers`, `excluded_categories` (bỏ qua mọi nhà môi giới trong một danh mục, ví dụ `requires-id`), `send_mode` (`manual` = Delistd không bao giờ gửi; dựng bằng `draft` / `send --manual`, ghi nhận bằng `mark-sent`; không cần khối `email:`)
- `email.smtp` / `inbox` cũng nhận `auth: oauth2` và `client_id` cho Outlook.com, do `delistd oauth login` ghi (refresh token được giữ, mã hóa, trong `password`). Xem [outlook.md](outlook.md)
- `inbox`: cài đặt IMAP (`provider` = một id cấu hình sẵn điền `server`/`port`, hoặc đặt trực tiếp; 993 = TLS, các cổng khác = STARTTLS), cho `monitor`/`pipeline`/việc quét hộp thư đến của giao diện web. Mặc định dùng chung cho mọi hồ sơ không đặt phần ghi đè `mail.inbox` riêng (xem [multi-profile.md](multi-profile.md#shared-inbox)); `monitor` quét mọi hộp thư đến khác nhau trong một lần chạy, còn thao tác quét/quét lại của giao diện web chỉ quét hộp thư của hồ sơ đang dùng
- `pipeline`: cài đặt tự động hóa trình duyệt cho `fill`
- `schedule`: `enabled: true` làm cho một `delistd serve` đang chạy thực hiện một chu kỳ tự động mỗi 6 giờ (phương án dự phòng trong ứng dụng khi tác vụ hệ điều hành từ `schedule install` chưa được thiết lập; bị bỏ qua khi đã có). Cũng có thể đặt từ thẻ Cài đặt → Tự động hóa của giao diện web

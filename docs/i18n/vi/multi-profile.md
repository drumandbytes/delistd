<!-- description: Gửi và theo dõi yêu cầu xóa cho nhiều hơn một người từ một bản cài Delistd duy nhất, với lịch sử hoàn toàn tách biệt cho từng hồ sơ. -->

# Nhiều hồ sơ

Một bản cài có thể gửi và theo dõi yêu cầu xóa cho nhiều hơn một danh tính (vợ/chồng, một thành viên gia đình) từ cùng một cấu hình, danh sách nhà môi giới và hộp thư đến, với lịch sử, trạng thái quy trình và các tác vụ gửi của từng hồ sơ được giữ riêng. Hầu hết các bản cài chỉ cần hồ sơ mà `delistd init` tạo ra; mọi thứ bên dưới chỉ có ý nghĩa khi bạn chạy `delistd profile add`.

Một bản cài chỉ có một hồ sơ không cần thay đổi gì. `config.Load` chuyển khối `profile:` cấp cao nhất cũ (trước 0.11) vào `profiles:` dưới dạng `id: default` và giữ bản gốc là `config.yaml.1x.bak`. Trong lịch sử, một cột `profile_id TEXT NOT NULL DEFAULT 'default'` đã được thêm vào `removal_requests`, `broker_responses` và `pending_tasks`, điền bù cho mọi dòng cũ; `TestMigrationBackfillsExistingRowsToDefaultProfile` kiểm tra điều đó.

## Cấu hình

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` là danh sách đã được phân giải (một `default` rỗng trước khi thiết lập); `PrimaryProfile()` là mục `default`, nếu không có thì là mục đầu tiên, và là mục mà `init` chỉnh sửa.
- `GetProfile(id)` phân giải một hồ sơ: một `id` rỗng với một hồ sơ duy nhất chính là hồ sơ đó, một `id` rỗng với nhiều hồ sơ là một lỗi liệt kê các ID (đây là lý do `--profile` là “bắt buộc nếu mơ hồ”), và một `id` không rỗng khớp không phân biệt hoa thường hoặc báo lỗi.
- `Validate()` kiểm tra mọi hồ sơ (ID duy nhất không phân biệt hoa thường, bắt buộc có tên và email).

Mã nằm trong `internal/config/profiles.go` và `mail.go`.

### Tài khoản email theo từng hồ sơ

Theo mặc định, mọi hồ sơ dùng chung các khối `email:` (SMTP) và `inbox:` (IMAP) ở cấp cao nhất. Một hồ sơ có thể đặt khối `mail:` riêng của mình, để yêu cầu của mỗi người không dồn vào một địa chỉ, điều này làm giảm giới hạn gửi theo từng nhà môi giới và giúp dễ quy gán phản hồi hơn ([#75](https://github.com/drumandbytes/delistd/issues/75)):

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

Mỗi trường đều là tùy chọn: một hồ sơ có thể gửi từ tài khoản riêng mà vẫn dùng chung hộp thư đến mặc định, hoặc ngược lại. Các nhà cung cấp chỉ gửi (Amazon SES) chỉ nhận `email`, nên phản hồi của họ quay về hộp thư đến dùng chung.

`EmailForProfile(p)` và `InboxForProfile(p)` trả về tài khoản có hiệu lực (phần ghi đè, nếu không thì khối dùng chung); mọi đường gửi đều đi qua `EmailForProfile`. `ConfiguredInboxes()` liệt kê mọi hộp thư đến được bật và khác nhau trên các hồ sơ, loại trùng theo địa chỉ: `delistd monitor` quét từng hộp (đồng thời chỉ khi dùng `--watch`; mỗi hộp thư bị giới hạn bởi thời gian chờ quét 5 phút), trong khi các thao tác quét, quét lại và phân loại lại của giao diện web chỉ bao gồm hộp thư đến của hồ sơ đang dùng, nên hãy chạy `monitor` cho tất cả. `delistd profile add|edit` và các biểu mẫu hồ sơ trên web (`partials/mail-account.html`, `mailform.go`) đặt phần ghi đè với cùng các cấu hình sẵn như khi thiết lập.

## Phạm vi lịch sử

Gần như mọi phương thức của `history.Store` đều nhận một `profileID` và lọc theo nó. Có một phương thức cố ý là toàn cục, `GetAllBrokerResponses`, vì nó tác động lên hộp thư đến dùng chung duy nhất.

**Hộp thư đến dùng chung.** Một hộp thư được nhiều hồ sơ dùng chung chứa phản hồi của tất cả chúng lẫn với nhau, nên một phản hồi được quy cho hồ sơ thực sự đã gửi email cho nhà môi giới đó, không phải hồ sơ nào đang hoạt động trong phiên thực hiện việc quét. `Store.ResolveProfileForReply(brokerID, refs)` trước tiên tìm dòng `removal_requests` có `Message-ID` mà phản hồi trích dẫn (`In-Reply-To`, rồi `References`, không phân biệt hoa thường, bỏ qua dấu ngoặc nhọn). Chỉ khi không dòng nào khớp, nó mới quay về `ResolveProfileForBroker`, yêu cầu gần nhất tới nhà môi giới đó trên mọi hồ sơ (rồi `default`). `inbox.RecordReply` gọi nó cho từng email trước khi lưu phản hồi đã phân loại. Vì vậy hai hồ sơ đã viết cho cùng một nhà môi giới mỗi bên nhận phản hồi riêng khi nó trích dẫn thư của mình.

**Giới hạn hằng ngày dùng chung.** Giới hạn gửi của nhà cung cấp thuộc về tài khoản, nên `options.daily_send_limit` được tính theo hộp thư: `Config.MailboxProfileIDs` liệt kê mọi hồ sơ gửi qua cùng máy chủ SMTP và tên người dùng (không phân biệt hoa thường), và `send` đếm các lượt gửi trong 24 giờ qua của tất cả chúng. Hồ sơ có tài khoản `mail.email` riêng chỉ tính chính nó. Email xóa tài khoản cũng được tính vào cùng tổng. Do đó các hồ sơ dùng chung một tài khoản dùng chung một giới hạn, không phải mỗi hồ sơ một giới hạn.

## CLI

Cờ toàn cục `--profile <id>` đi qua `resolveProfile(cfg)` và áp dụng cho `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` và `mark-sent`. `profile list|add|edit|remove` quản lý các mục. Chạy lại `init` trên một cấu hình hiện có sẽ giữ các hồ sơ đã thêm bằng `profile add`, và giữ mục `default` đồng bộ với các trường bạn vừa nhập lại.

## Giao diện web

- Hồ sơ đang dùng là một cookie thông thường, `delistd_profile`, không phải `SessionStore`, vốn chỉ tồn tại cho trình hướng dẫn thiết lập. `Server.activeProfile(r)` xác thực nó với các hồ sơ đã cấu hình và dự phòng về hồ sơ đầu tiên.
- `POST /api/profile` (`handleAPISwitchProfile`) xác thực `profile_id`, đặt cookie và chuyển hướng đến giá trị `redirect` cùng nguồn gốc.
- Dữ liệu mẫu của mọi trang đều mang `Profiles`, `ActiveProfile` và `CurrentPath`, để thanh điều hướng có thể hiển thị bộ chuyển đổi (một `<select>` tự gửi, chỉ hiện khi có nhiều hơn một hồ sơ) mà không cần từng handler phải nối dây.
- Các tác vụ gửi mang `ProfileID`, còn `JobManager.GetActive(profileID)` và `CreateIfNoActive(total, profileID)` có phạm vi theo hồ sơ, nên hai hồ sơ có thể gửi cùng lúc mà không xung đột kiểu “tác vụ đang hoạt động”.

## Thêm một đường dữ liệu theo từng hồ sơ

Một phương thức `history.Store` mới hoặc một đường web hay CLI chạm vào dữ liệu riêng của người dùng nhận một `profileID` và lọc theo nó, giống như các phương thức hiện có. Nếu dữ liệu đến từ hộp thư đến dùng chung, hãy phân giải chủ sở hữu bằng `ResolveProfileForBroker` thay vì dùng hồ sơ đang hoạt động.

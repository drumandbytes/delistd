<!-- description: Thiết lập từng bước cho người dùng lần đầu: tải Delistd, tạo mật khẩu ứng dụng Gmail, chạy trình hướng dẫn thiết lập và gửi những yêu cầu xóa đầu tiên của bạn. -->

# Bắt đầu từng bước

Hướng dẫn này dành cho những người chưa từng dùng dòng lệnh hay một công cụ tự cài trên máy của mình. Mất khoảng 15 phút. Nếu bị kẹt, hãy chuyển đến [Khắc phục sự cố](#khắc-phục-sự-cố).

Delistd chạy trên máy tính của chính bạn và không có máy chủ của chúng tôi. Dữ liệu của bạn đi đâu:

- **Nhà cung cấp email của bạn** (Gmail, v.v.): nhận các email mà Delistd gửi và cho phép nó đọc phản hồi, bằng mật khẩu ứng dụng của bạn.
- **Các nhà môi giới dữ liệu**: nhận các yêu cầu xóa của bạn, trong đó có tên và mọi thông tin bạn đã nhập. Các biểu mẫu từ chối và liên kết xác nhận cũng mở các trang web của nhà môi giới. Mọi nhà môi giới bạn gửi đến đều nhận được, kể cả những bên hóa ra không giữ gì về bạn.
- **GitHub**: chỉ khi bạn nhấp “Cập nhật danh sách nhà môi giới” (hoặc chạy `delistd update-brokers`), và khi đó Delistd tải một tệp công khai. Không có thông tin nào của bạn được gửi đi.
- **Tác nhân AI của bạn**: chỉ khi bạn bật [tính năng MCP](mcp.md) thử nghiệm.

Không có gì được gửi đến dự án Delistd, và không có theo dõi hay telemetry.

## Trước khi bắt đầu

Bạn cần:

- Một máy tính chạy macOS, Windows hoặc Linux. Delistd không phải ứng dụng điện thoại.
- Một địa chỉ email mà bạn sẵn lòng dùng để gửi (Gmail, iCloud, Fastmail và các dịch vụ khác đều dùng được). Delistd gửi từng yêu cầu xóa từ địa chỉ này, nên phản hồi của các nhà môi giới sẽ đến hộp thư của bạn.
- Tên của bạn và, nếu bạn muốn các nhà môi giới tìm đúng hồ sơ của bạn, địa chỉ bưu chính của bạn.

Bạn **không** cần biết lập trình.

## Bước 1: Quyết định cách gửi email

Delistd có thể gửi email thay bạn hoặc đưa chúng cho bạn để tự gửi. Hãy chọn một cách ngay bây giờ, vì nó quyết định những gì bạn nhập về sau.

| | Delistd gửi | Bạn tự gửi |
|---|---|---|
| Thiết lập | Thêm một bước: tạo mật khẩu ứng dụng (bên dưới) | Không cần thiết lập gì |
| Mật khẩu đưa cho Delistd | Một mật khẩu ứng dụng, không phải mật khẩu thật của bạn | Không có |
| Công sức cho mỗi nhà môi giới | Không cần gì để gửi; một số thư trả lời cần bạn hành động | Mở, xem lại và gửi từng email bằng tay |
| Phù hợp với | Hầu hết mọi người | Người không muốn cấp cho bất kỳ công cụ nào quyền truy cập email |

Nếu bạn chọn “tự gửi”, hãy chuyển tiếp đến [Bước 5](#bước-5-chạy-trình-hướng-dẫn-thiết-lập) và chọn tùy chọn **Bỏ qua** ở trang email. Xem [Tự gửi thủ công](#tự-gửi-thủ-công) để biết cách hoạt động.

## Bước 2: Lấy mật khẩu ứng dụng (Gmail)

Delistd không hỏi mật khẩu Google của bạn. Nó yêu cầu một **mật khẩu ứng dụng**, một mật khẩu riêng gồm 16 ký tự do Google tạo cho một ứng dụng. Nó chỉ có thể gửi và đọc thư, bạn có thể xóa nó bất cứ lúc nào, và mật khẩu Google thật của bạn vẫn được giữ kín.

Delistd không dùng “Sign in with Google” (OAuth). Google yêu cầu một cuộc thẩm định ứng dụng cho việc đó, điều mà một công cụ mã nguồn mở tự cài trên máy khó có thể đáp ứng. Mật khẩu ứng dụng là giải pháp thay thế được hỗ trợ.

1. Truy cập [myaccount.google.com/security](https://myaccount.google.com/security) và đăng nhập.
2. Tìm **Xác minh 2 bước**. Nếu nó ghi **Off**, hãy bật lên và làm theo hướng dẫn (số điện thoại hoặc ứng dụng xác thực đều được). Không có nó thì không dùng được mật khẩu ứng dụng.
3. Mở [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Nếu trang báo rằng cài đặt “isn't available for your account”, hãy xem [Khắc phục sự cố](#khắc-phục-sự-cố).
4. Nhập một tên như `Delistd` và nhấp **Create**.
5. Google hiển thị mật khẩu 16 ký tự trong một khung màu vàng, như `abcd efgh ijkl mnop`. Hãy sao chép ngay bây giờ. Google sẽ không hiển thị lại. Khoảng trắng không quan trọng khi bạn dán vào Delistd.

Hãy giữ cửa sổ đó mở hoặc dán mật khẩu vào một nơi tạm thời cho đến Bước 5.

Dùng nhà cung cấp khác? [Bảng nhà cung cấp](email-providers.md) liệt kê những gì mỗi bên cần (iCloud và Fastmail cũng dùng mật khẩu ứng dụng; Proton Mail cần ứng dụng Bridge của nó).

## Bước 3: Tải Delistd

Chọn dòng phù hợp với máy tính của bạn.

**macOS hoặc Linux có Homebrew** (mở ứng dụng Terminal và dán hai dòng này):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, hoặc macOS/Linux không có Homebrew:**

1. Mở [trang Releases](https://github.com/drumandbytes/delistd/releases/latest).
2. Trong mục **Assets**, tải tệp dành cho hệ thống của bạn:
   - Windows: tệp kết thúc bằng `_windows_amd64.exe` (ví dụ `delistd_<version>_windows_amd64.exe`)
   - Mac chip Apple (M1 trở lên): `_darwin_arm64.tar.gz`
   - Mac chip Intel: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (hoặc `_arm64` trên ARM)
3. Đặt nó ở nơi dễ tìm, chẳng hạn thư mục Downloads. Trên Mac hoặc Linux, nhấp đúp vào tệp `.tar.gz` để giải nén.

Không chắc bạn dùng Mac nào? Menu Apple > **About This Mac**: “Chip: Apple M…” nghĩa là chip Apple, “Processor: Intel” nghĩa là Intel.

Windows có thể hiện một màn hình xanh “Windows protected your PC” lần đầu tiên vì tệp không được ký mã. Nhấp **More info**, rồi **Run anyway**. Trên Mac, nếu có thông báo không thể mở ứng dụng, hãy xem [Khắc phục sự cố](#khắc-phục-sự-cố).

## Bước 4: Khởi động Delistd

**Windows:** nhấp đúp vào tệp `.exe` bạn đã tải. Một cửa sổ đen mở ra và trình duyệt của bạn mở Delistd. Hãy để cửa sổ đen mở: đóng nó sẽ dừng Delistd.

**macOS (tệp đã tải):** nhấp đúp vào tệp `delistd` đã giải nén. Terminal mở ra và trình duyệt của bạn mở Delistd. Nếu macOS từ chối, hãy xem [Khắc phục sự cố](#khắc-phục-sự-cố).

**macOS hoặc Linux có Homebrew:** mở ứng dụng **Terminal** (nhấn Cmd+Space, gõ `Terminal`, nhấn Enter), gõ `delistd` và nhấn Enter.

**Linux (tệp đã tải):** mở một terminal trong thư mục chứa tệp và chạy `./delistd`.

Nếu trình duyệt không tự mở, hãy mở **<http://localhost:8080>**. Địa chỉ này chỉ hoạt động trên chính máy tính của bạn. Để dùng một cổng khác, hãy chạy `delistd serve -p 3000`.

## Bước 5: Chạy trình hướng dẫn thiết lập

Trang này dẫn bạn qua ba màn hình.

**1. Chào mừng.** Nhấp **Bắt đầu**. Nếu bạn muốn dùng ngôn ngữ khác, bộ chọn ngôn ngữ ở chân trang sẽ đổi toàn bộ giao diện (35 ngôn ngữ, xem [languages.md](languages.md)); lựa chọn được ghi nhớ trong trình duyệt của bạn.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-vi-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-vi-light.webp" alt="Màn hình Thông tin của bạn" width="420">
</picture>

**2. Thông tin của bạn.** Nhập tên, địa chỉ email và, nếu có thể, địa chỉ và quốc gia của bạn. Các nhà môi giới dùng những thông tin này để đối chiếu yêu cầu với hồ sơ, nên càng chính xác thì càng nhiều hồ sơ được tìm thấy. Thông tin này ở lại trên máy tính của bạn. Các trường tùy chọn (điện thoại, ngày sinh, tên cũ) có ích nhưng không bắt buộc. Mỗi công ty bạn gửi đến đều nhận các trường bạn đã điền, vì vậy hãy cân nhắc các trường không bắt buộc.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-vi-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-vi-light.webp" alt="Màn hình Kết nối email của bạn với Gmail được chọn" width="420">
</picture>

**3. Kết nối email của bạn.**

- **Nhà cung cấp email:** chọn **Gmail** (hoặc nhà cung cấp của bạn). Cài đặt máy chủ tự điền. Hãy bỏ qua danh sách thả xuống **Cài đặt máy chủ**.
- **Địa chỉ email:** địa chỉ Gmail của bạn.
- **Mật khẩu ứng dụng:** dán mã 16 ký tự từ Bước 2.
- Nhấp **Tiếp tục**.

Để tự gửi thủ công, hãy nhấp **Bỏ qua - tôi sẽ tự gửi email** bên dưới nút Tiếp tục và để trống các trường.

Sau đó Delistd đề nghị gửi một **email thử** cho chính bạn. Hãy nhấp vào đó, kiểm tra hộp thư đến (và thư mục thư rác) rồi tiếp tục. Nếu thử nghiệm thất bại, hãy xem [Khắc phục sự cố](#khắc-phục-sự-cố).

## Bước 6: Gửi những yêu cầu đầu tiên

1. Mở **Nhà môi giới** trên menu phía trên. Đọc **Trước lần gửi đầu tiên**: phần này cho biết bao nhiêu công ty sẽ nhận email và mỗi lá thư chứa thông tin nào của bạn. Delistd không biết công ty nào trong số đó giữ dữ liệu của bạn: nhiều công ty sẽ trả lời rằng họ không có gì, và email đã gửi thì không thể thu hồi.
2. Chọn ai sẽ nhận yêu cầu của bạn, tùy chọn đánh dấu “Chỉ gửi những thông tin cần thiết để tìm hồ sơ của tôi”, rồi nhấn **Lưu và cho phép gửi**. Để xem trước, hãy mở **Bộ lọc gửi nâng cao** và nhấn **Xem trước “Gửi cho tất cả”**.
3. Nhấp **Gửi cho tất cả**. Trước tiên, bạn được yêu cầu xác nhận số công ty sẽ nhận email ngay bây giờ. Delistd gửi tối đa 450 email mỗi ngày (ngay dưới giới hạn của Gmail) và tiếp tục ở lần chạy sau cho đến khi mọi nhà môi giới đã được liên hệ.
4. Cứ để yên vài ngày. **Bảng điều khiển** cho thấy ai đã phản hồi và điều gì cần đến bạn.

Gửi cho tất cả sẽ gửi email cho các nhà môi giới nhận yêu cầu qua email (hơn 1.000 trong số hơn 1.400 trong danh sách). Số còn lại chỉ nhận biểu mẫu từ chối trên trang web của họ; trang **Nhà môi giới** đánh dấu chúng và dẫn liên kết tới biểu mẫu, và bạn tự hoàn tất những biểu mẫu đó.

Một số nhà môi giới trả lời bằng một liên kết để nhấp hoặc một biểu mẫu để điền. Delistd liệt kê những mục này trên trang **Quy trình**, để bạn thấy điều gì cần đến mình. [Phản hồi của nhà môi giới](broker-replies.md) giải thích ý nghĩa của từng loại phản hồi.

Quốc gia của bạn quyết định bức thư. Hồ sơ EU và EEA gửi thư GDPR, bằng ngôn ngữ của nhà môi giới nếu có bản dịch. 20 quốc gia có thư theo luật địa phương, từ Vương quốc Anh, Brazil và Mexico đến Thổ Nhĩ Kỳ, Ả Rập Xê Út và Singapore, nhận một bức thư viết theo luật của chính họ (thư UK GDPR bằng tiếng Anh), và cư dân Colorado có thể chọn thư theo Colorado Privacy Act trong **Cài đặt**. [templates.md](templates.md) có danh sách đầy đủ.

Các nhà môi giới đưa người ta trở lại danh sách theo thời gian, vì vậy hãy lặp lại mỗi vài tuần. Để Delistd tự động làm việc đó, hãy mở **Cài đặt → Tự động hóa** và cài đặt lịch.

## Tự gửi thủ công

Khi chọn tùy chọn Bỏ qua, Delistd không bao giờ gửi bất cứ thứ gì. Trên trang **Nhà môi giới**, mỗi nhà môi giới có một liên kết **Email** hiển thị thư sẵn sàng gửi cùng nút **Mở trong ứng dụng thư**. Hãy gửi nó từ ứng dụng thư thông thường của bạn, rồi nhấn **Đánh dấu đã gửi** để Delistd theo dõi. Cách này chậm hơn với hơn 1.400 nhà môi giới, nên nhiều người dùng nó cho một số ít nhà môi giới quan trọng và để Delistd gửi phần còn lại.

## Khắc phục sự cố

**Trang “Mật khẩu ứng dụng” báo không khả dụng.** Google ẩn nó khi Xác minh 2 bước đang tắt, với các tài khoản thuộc Advanced Protection, và với nhiều tài khoản cơ quan hoặc trường học (Google Workspace) mà quản trị viên đã tắt. Cách khắc phục: bật Xác minh 2 bước, hoặc dùng một địa chỉ Gmail cá nhân, hoặc dùng tùy chọn Bỏ qua và tự gửi thủ công.

**Email thử thất bại với “authentication failed” hoặc “username and password not accepted”.** Mật khẩu ứng dụng đã gõ sai hoặc đã bị thu hồi. Hãy tạo một mật khẩu mới ở Bước 2 và dán lại trong **Cài đặt**. Hãy dùng mật khẩu ứng dụng, không phải mật khẩu Google của bạn.

**Việc gửi dừng lại với thông báo “says the sending limit was reached”.** Nhà cung cấp email của bạn đã giới hạn bạn tạm thời (giới hạn hằng ngày, hoặc quá nhiều lần đăng nhập liên tiếp). Cài đặt vẫn ổn: đừng tạo lại mật khẩu ứng dụng. Giới hạn thường được đặt lại trong vòng 24 giờ, và Delistd tiếp tục từ chỗ nó dừng ở lần chạy tiếp theo. Nếu cứ lặp lại, hãy giảm `daily_send_limit` xuống dưới mức giới hạn của nhà cung cấp.

**Email thử không bao giờ đến.** Kiểm tra thư rác. Sau đó kiểm tra thư mục **Sent** trong Gmail của bạn: nếu có ở đó thì việc gửi đã thành công.

**macOS: “can't be opened because Apple cannot check it for malicious software”.** Tệp chưa được ký. Hãy nhấp chuột phải vào nó, chọn **Open**, rồi **Open** lần nữa, hoặc chạy lệnh này một lần trong Terminal từ thư mục chứa tệp:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` không tải được.** Hãy chắc chắn cửa sổ đen hoặc cửa sổ Terminal từ Bước 4 vẫn còn mở. Nếu một chương trình khác đang dùng cổng 8080, hãy chạy `delistd serve -p 3000` và truy cập `http://localhost:3000`.

**Tôi đã đóng cửa sổ và Delistd dừng.** Hãy khởi động lại như ở Bước 4. Cài đặt và lịch sử của bạn đã được lưu và sẽ trở lại.

**Tôi không muốn để một cửa sổ mở.** Hãy dùng **Cài đặt → Tự động hóa** để máy tính chạy Delistd theo lịch ở chế độ nền.

Vẫn bị kẹt? [Mở một issue](https://github.com/drumandbytes/delistd/issues/new) và cho biết bước nào thất bại và màn hình hiển thị gì. Đừng bao giờ dán mật khẩu ứng dụng của bạn vào một issue.

## Tiếp theo

- Tab **Tài khoản** liệt kê nơi xóa tài khoản của bạn trên mạng xã hội, mua sắm, hẹn hò và các dịch vụ khác không nhận email yêu cầu xóa: [account-checklist.md](account-checklist.md)
- [security.md](security.md): dữ liệu và mật khẩu của bạn được lưu ở đâu, và Delistd sẽ và sẽ không làm gì với chúng

- [broker-replies.md](broker-replies.md): việc cần làm với từng loại phản hồi
- [multi-profile.md](multi-profile.md): gửi thay cho cả vợ/chồng hoặc người thân
- [commands.md](commands.md): tham chiếu đầy đủ về lệnh và cài đặt khi bạn muốn kiểm soát nhiều hơn
